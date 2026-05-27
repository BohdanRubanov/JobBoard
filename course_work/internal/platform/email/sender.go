package email

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"html"
	"mime"
	"net"
	"net/smtp"
	"net/url"
	"strconv"
	"strings"
	"time"

	"course_work/internal/config"
	"course_work/internal/domain"

	"go.uber.org/zap"
)

const sendTimeout = 10 * time.Second

type Sender struct {
	logger *zap.Logger

	adapter     string
	from        string
	frontendURL string

	smtpHost     string
	smtpPort     int
	smtpUser     string
	smtpPassword string
	useSMTP      bool
}

func NewSender(logger *zap.Logger, cfg config.EmailConfig) *Sender {
	smtpPort := cfg.SMTPPort
	if smtpPort == 0 {
		smtpPort = 587
	}

	s := &Sender{
		logger: logger,

		adapter:     cfg.Adapter,
		from:        cfg.From,
		frontendURL: strings.TrimRight(cfg.FrontendURL, "/"),

		smtpHost:     cfg.SMTPHost,
		smtpPort:     smtpPort,
		smtpUser:     cfg.SMTPUser,
		smtpPassword: cfg.SMTPPassword,
		useSMTP:      false,
	}

	if strings.EqualFold(cfg.Adapter, "smtp") {
		if cfg.From == "" || cfg.SMTPHost == "" || cfg.SMTPUser == "" || cfg.SMTPPassword == "" {
			logger.Warn("smtp email adapter is configured but required settings are missing",
				zap.Bool("has_from", cfg.From != ""),
				zap.Bool("has_smtp_host", cfg.SMTPHost != ""),
				zap.Bool("has_smtp_user", cfg.SMTPUser != ""),
				zap.Bool("has_smtp_password", cfg.SMTPPassword != ""),
			)
			return s
		}

		s.useSMTP = true
	}

	return s
}

func (s *Sender) send(ctx context.Context, to, subject, textBody, htmlBody string) error {
	if !s.useSMTP {
		s.logger.Info("email sender stub",
			zap.String("email", to),
			zap.String("subject", subject),
			zap.String("delivery", "stub"),
		)
		return nil
	}

	sendCtx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()

	message := buildMessage(s.from, to, subject, textBody, htmlBody)

	if err := s.sendSMTP(sendCtx, to, message); err != nil {
		s.logger.Error("failed to send email",
			zap.Error(err),
			zap.String("email", to),
			zap.String("subject", subject),
			zap.String("delivery", "smtp"),
		)
		return err
	}

	s.logger.Info("email sent",
		zap.String("email", to),
		zap.String("subject", subject),
		zap.String("delivery", "smtp"),
	)

	return nil
}

func (s *Sender) sendSMTP(ctx context.Context, to string, message []byte) error {
	addr := net.JoinHostPort(s.smtpHost, strconv.Itoa(s.smtpPort))

	dialer := &net.Dialer{}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("dial smtp server: %w", err)
	}
	defer conn.Close()

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}

	client, err := smtp.NewClient(conn, s.smtpHost)
	if err != nil {
		return fmt.Errorf("create smtp client: %w", err)
	}
	defer client.Close()

	if ok, _ := client.Extension("STARTTLS"); ok {
		tlsConfig := &tls.Config{
			ServerName: s.smtpHost,
			MinVersion: tls.VersionTLS12,
		}

		if err := client.StartTLS(tlsConfig); err != nil {
			return fmt.Errorf("start tls: %w", err)
		}
	}

	auth := smtp.PlainAuth("", s.smtpUser, s.smtpPassword, s.smtpHost)
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("smtp auth: %w", err)
	}

	if err := client.Mail(s.from); err != nil {
		return fmt.Errorf("set sender: %w", err)
	}

	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("set recipient: %w", err)
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("open data writer: %w", err)
	}

	if _, err := writer.Write(message); err != nil {
		_ = writer.Close()
		return fmt.Errorf("write message: %w", err)
	}

	if err := writer.Close(); err != nil {
		return fmt.Errorf("close data writer: %w", err)
	}

	if err := client.Quit(); err != nil {
		return fmt.Errorf("quit smtp client: %w", err)
	}

	return nil
}

func buildMessage(from, to, subject, textBody, htmlBody string) []byte {
	if strings.TrimSpace(textBody) == "" {
		textBody = " "
	}

	boundary := fmt.Sprintf("boundary-%d", time.Now().UnixNano())

	var b bytes.Buffer

	b.WriteString("From: " + sanitizeHeader(from) + "\r\n")
	b.WriteString("To: " + sanitizeHeader(to) + "\r\n")
	b.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", sanitizeHeader(subject)) + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	fmt.Fprintf(&b, "Content-Type: multipart/alternative; boundary=%q\r\n", boundary)
	b.WriteString("\r\n")

	fmt.Fprintf(&b, "--%s\r\n", boundary)
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	b.WriteString("Content-Transfer-Encoding: 8bit\r\n")
	b.WriteString("\r\n")
	b.WriteString(textBody)
	b.WriteString("\r\n")

	if strings.TrimSpace(htmlBody) != "" {
		fmt.Fprintf(&b, "--%s\r\n", boundary)
		b.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
		b.WriteString("Content-Transfer-Encoding: 8bit\r\n")
		b.WriteString("\r\n")
		b.WriteString(htmlBody)
		b.WriteString("\r\n")
	}

	fmt.Fprintf(&b, "--%s--\r\n", boundary)

	return b.Bytes()
}

func sanitizeHeader(value string) string {
	value = strings.ReplaceAll(value, "\r", "")
	value = strings.ReplaceAll(value, "\n", "")
	return value
}

func (s *Sender) SendEmailVerification(ctx context.Context, user domain.User, rawToken string) error {
	subject := "Confirm your email address"
	verificationLink := buildFrontendLink(s.frontendURL, "/auth/verify-email", rawToken)
	safeVerificationLink := html.EscapeString(verificationLink)

	textBody := fmt.Sprintf(`Confirm your email address by opening this link:

%s

This link expires in 24 hours. If you did not request email verification, you can ignore this email.`, verificationLink)

	htmlBody := fmt.Sprintf(`<!doctype html>
		<html lang="en">
			<body style="margin:0;background:#fff7ec;color:#251826;font-family:Arial,sans-serif;">
				<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="background:#fff7ec;padding:32px 16px;">
					<tr>
						<td align="center">
							<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="max-width:560px;background:#ffffff;border:1px solid #f0dac7;border-radius:18px;padding:32px;">
								<tr>
									<td>
										<p style="margin:0 0 10px;color:#d94d36;font-size:12px;font-weight:700;letter-spacing:.08em;text-transform:uppercase;">JobBoard</p>
										<h1 style="margin:0 0 12px;color:#251826;font-size:28px;line-height:1.2;">Confirm your email address</h1>
										<p style="margin:0 0 24px;color:#59495b;font-size:16px;line-height:1.6;">You requested email verification for your account. Use the secure link below to confirm this email address.</p>
										<p style="margin:0 0 24px;">
											<a href="%s" style="display:inline-block;border-radius:12px;background:linear-gradient(135deg,#ff6b57,#f6a524);color:#ffffff;font-weight:700;text-decoration:none;padding:14px 22px;">Confirm email address</a>
										</p>
										<p style="margin:0 0 8px;color:#59495b;font-size:14px;line-height:1.6;">This link expires in 24 hours.</p>
										<p style="margin:0;color:#7a6b7d;font-size:13px;line-height:1.6;">If the button does not work, copy and paste this link into your browser:<br><a href="%s" style="color:#d94d36;word-break:break-all;">%s</a></p>
									</td>
								</tr>
							</table>
						</td>
					</tr>
				</table>
			</body>
		</html>`, safeVerificationLink, safeVerificationLink, safeVerificationLink)

	return s.send(ctx, user.Email, subject, textBody, htmlBody)
}

func buildFrontendLink(frontendURL, path, rawToken string) string {
	base := strings.TrimRight(strings.TrimSpace(frontendURL), "/")
	return fmt.Sprintf("%s%s?token=%s", base, path, url.QueryEscape(rawToken))
}

func (s *Sender) SendApplicationSubmitted(ctx context.Context, user domain.User, application domain.ApplicationDetail) error {
	subject := "Application Submitted"

	textBody := fmt.Sprintf(
		"Your application to %s has been submitted successfully.",
		application.Vacancy.Title,
	)

	htmlBody := fmt.Sprintf(`
		<html>
			<body>
				<h2>Application Submitted</h2>
				<p>Your application to <strong>%s</strong> has been submitted successfully.</p>
				<p><strong>Application ID:</strong> %s</p>
				<p>We'll review your application and get back to you soon.</p>
			</body>
		</html>
	`, application.Vacancy.Title, application.Application.ID.String())

	return s.send(ctx, user.Email, subject, textBody, htmlBody)
}

func (s *Sender) SendApplicationStageChanged(ctx context.Context, user domain.User, application domain.ApplicationDetail) error {
	subject := fmt.Sprintf("Application Status Updated: %s", application.Application.Stage)

	textBody := fmt.Sprintf(
		"Your application status has changed to: %s",
		application.Application.Stage,
	)

	htmlBody := fmt.Sprintf(`
		<html>
			<body>
				<h2>Application Status Updated</h2>
				<p>Your application for <strong>%s</strong> has been updated.</p>
				<p><strong>New Status:</strong> %s</p>
				<p><strong>Application ID:</strong> %s</p>
			</body>
		</html>
	`, application.Vacancy.Title, application.Application.Stage, application.Application.ID.String())

	return s.send(ctx, user.Email, subject, textBody, htmlBody)
}

func (s *Sender) SendApplicationRejected(ctx context.Context, user domain.User, application domain.ApplicationDetail) error {
	subject := fmt.Sprintf("Application Status: %s", application.Application.Stage)

	textBody := fmt.Sprintf(
		"Your application has been %s",
		application.Application.Stage,
	)

	htmlBody := fmt.Sprintf(`
		<html>
			<body>
				<h2>Application Update</h2>
				<p>Thank you for applying to <strong>%s</strong>.</p>
				<p>Unfortunately, your application has been <strong>%s</strong>.</p>
				<p><strong>Application ID:</strong> %s</p>
				<p>We encourage you to apply for other positions in the future.</p>
			</body>
		</html>
	`, application.Vacancy.Title, application.Application.Stage, application.Application.ID.String())

	return s.send(ctx, user.Email, subject, textBody, htmlBody)
}

func (s *Sender) SendApplicationHired(ctx context.Context, user domain.User, application domain.ApplicationDetail) error {
	subject := "Congratulations! You've Been Hired"

	textBody := "Congratulations! You've been selected for the position."

	htmlBody := fmt.Sprintf(`
		<html>
			<body>
				<h2>Congratulations!</h2>
				<p>We're excited to offer you the position of <strong>%s</strong>.</p>
				<p>Please contact us to discuss the details and next steps.</p>
				<p><strong>Application ID:</strong> %s</p>
			</body>
		</html>
	`, application.Vacancy.Title, application.Application.ID.String())

	return s.send(ctx, user.Email, subject, textBody, htmlBody)
}
