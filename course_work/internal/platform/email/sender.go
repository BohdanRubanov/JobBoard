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
	subject := "Підтвердіть вашу електронну адресу"
	verificationLink := buildFrontendLink(s.frontendURL, "/auth/verify-email", rawToken)
	safeVerificationLink := html.EscapeString(verificationLink)

	textBody := fmt.Sprintf(`Підтвердіть вашу електронну адресу, перейшовши за посиланням:

%s

Посилання дійсне 24 години. Якщо ви не запитували підтвердження email, проігноруйте цей лист.`, verificationLink)

	htmlBody := fmt.Sprintf(`<!doctype html>
		<html lang="uk">
			<body style="margin:0;background:#fff7ec;color:#251826;font-family:Arial,sans-serif;">
				<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="background:#fff7ec;padding:32px 16px;">
					<tr>
						<td align="center">
							<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="max-width:560px;background:#ffffff;border:1px solid #f0dac7;border-radius:18px;padding:32px;">
								<tr>
									<td>
										<p style="margin:0 0 10px;color:#d94d36;font-size:12px;font-weight:700;letter-spacing:.08em;text-transform:uppercase;">JobBoard</p>
										<h1 style="margin:0 0 12px;color:#251826;font-size:28px;line-height:1.2;">Підтвердіть вашу електронну адресу</h1>
										<p style="margin:0 0 24px;color:#59495b;font-size:16px;line-height:1.6;">Ви запросили підтвердження email для свого акаунту. Використайте безпечне посилання нижче.</p>
										<p style="margin:0 0 24px;">
											<a href="%s" style="display:inline-block;border-radius:12px;background:linear-gradient(135deg,#ff6b57,#f6a524);color:#ffffff;font-weight:700;text-decoration:none;padding:14px 22px;">Підтвердити email</a>
										</p>
										<p style="margin:0 0 8px;color:#59495b;font-size:14px;line-height:1.6;">Посилання дійсне 24 години.</p>
										<p style="margin:0;color:#7a6b7d;font-size:13px;line-height:1.6;">Якщо кнопка не працює, скопіюйте це посилання в браузер:<br><a href="%s" style="color:#d94d36;word-break:break-all;">%s</a></p>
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
	subject := "Заявку надіслано"

	textBody := fmt.Sprintf(
		"Вашу заявку на вакансію «%s» успішно надіслано.",
		application.Vacancy.Title,
	)

	htmlBody := fmt.Sprintf(`
		<html lang="uk">
			<body>
				<h2>Заявку надіслано</h2>
				<p>Вашу заявку на вакансію <strong>%s</strong> успішно надіслано.</p>
				<p><strong>ID заявки:</strong> %s</p>
				<p>Ми розглянемо вашу заявку та повернемося з відповіддю.</p>
			</body>
		</html>
	`, application.Vacancy.Title, application.Application.ID.String())

	return s.send(ctx, user.Email, subject, textBody, htmlBody)
}

func (s *Sender) SendApplicationStageChanged(ctx context.Context, user domain.User, application domain.ApplicationDetail) error {
	subject := fmt.Sprintf("Оновлення статусу заявки: %s", application.Application.Stage)

	textBody := fmt.Sprintf(
		"Статус вашої заявки змінено на: %s",
		application.Application.Stage,
	)

	htmlBody := fmt.Sprintf(`
		<html lang="uk">
			<body>
				<h2>Оновлення статусу заявки</h2>
				<p>Вашу заявку на вакансію <strong>%s</strong> оновлено.</p>
				<p><strong>Новий статус:</strong> %s</p>
				<p><strong>ID заявки:</strong> %s</p>
			</body>
		</html>
	`, application.Vacancy.Title, application.Application.Stage, application.Application.ID.String())

	return s.send(ctx, user.Email, subject, textBody, htmlBody)
}

func (s *Sender) SendApplicationRejected(ctx context.Context, user domain.User, application domain.ApplicationDetail) error {
	subject := fmt.Sprintf("Статус заявки: %s", application.Application.Stage)

	textBody := fmt.Sprintf(
		"Статус вашої заявки: %s",
		application.Application.Stage,
	)

	htmlBody := fmt.Sprintf(`
		<html lang="uk">
			<body>
				<h2>Оновлення заявки</h2>
				<p>Дякуємо за відгук на вакансію <strong>%s</strong>.</p>
				<p>На жаль, статус вашої заявки: <strong>%s</strong>.</p>
				<p><strong>ID заявки:</strong> %s</p>
				<p>Радимо розглянути інші вакансії на платформі.</p>
			</body>
		</html>
	`, application.Vacancy.Title, application.Application.Stage, application.Application.ID.String())

	return s.send(ctx, user.Email, subject, textBody, htmlBody)
}

func (s *Sender) SendApplicationHired(ctx context.Context, user domain.User, application domain.ApplicationDetail) error {
	subject := "Вітаємо! Вас прийнято на посаду"

	textBody := "Вітаємо! Вас обрано на цю посаду."

	htmlBody := fmt.Sprintf(`
		<html lang="uk">
			<body>
				<h2>Вітаємо!</h2>
				<p>Ми раді запропонувати вам посаду <strong>%s</strong>.</p>
				<p>Зв'яжіться з нами, щоб обговорити деталі та наступні кроки.</p>
				<p><strong>ID заявки:</strong> %s</p>
			</body>
		</html>
	`, application.Vacancy.Title, application.Application.ID.String())

	return s.send(ctx, user.Email, subject, textBody, htmlBody)
}

func (s *Sender) SendInterviewScheduled(ctx context.Context, user domain.User, application domain.ApplicationDetail, interview domain.Interview) error {
	subject := "Співбесіду заплановано"

	candidateName := strings.TrimSpace(user.FirstName + " " + user.LastName)
	if candidateName == "" {
		candidateName = user.Email
	}

	dateStr := interview.ScheduledAt.Format("02.01.2006 о 15:04 UTC")

	var textParts []string
	textParts = append(textParts, fmt.Sprintf("Вашу співбесіду за вакансією «%s» заплановано на %s.", application.Vacancy.Title, dateStr))
	if application.Vacancy.Company.Name != "" {
		textParts = append(textParts, fmt.Sprintf("Компанія: %s.", application.Vacancy.Company.Name))
	}
	if interview.DurationMinutes > 0 {
		textParts = append(textParts, fmt.Sprintf("Тривалість: %d хв.", interview.DurationMinutes))
	}
	if interview.Location != "" {
		textParts = append(textParts, fmt.Sprintf("Місце: %s.", interview.Location))
	}
	if interview.MeetingURL != "" {
		textParts = append(textParts, fmt.Sprintf("Посилання на зустріч: %s", interview.MeetingURL))
	}

	textBody := strings.Join(textParts, "\n")

	safeVacancyTitle := html.EscapeString(application.Vacancy.Title)
	safeCompanyName := html.EscapeString(application.Vacancy.Company.Name)
	safeDateStr := html.EscapeString(dateStr)
	safeMeetingURL := html.EscapeString(interview.MeetingURL)
	safeLocation := html.EscapeString(interview.Location)
	safeCandidateName := html.EscapeString(candidateName)

	var detailRows strings.Builder
	if safeCompanyName != "" {
		fmt.Fprintf(&detailRows, "<tr><td style='color:#59495b;padding:4px 0;'>Компанія</td><td style='padding:4px 0;font-weight:600;'>%s</td></tr>", safeCompanyName)
	}
	fmt.Fprintf(&detailRows, "<tr><td style='color:#59495b;padding:4px 0;'>Дата та час</td><td style='padding:4px 0;font-weight:600;'>%s</td></tr>", safeDateStr)
	if interview.DurationMinutes > 0 {
		fmt.Fprintf(&detailRows, "<tr><td style='color:#59495b;padding:4px 0;'>Тривалість</td><td style='padding:4px 0;font-weight:600;'>%d хв.</td></tr>", interview.DurationMinutes)
	}
	if safeLocation != "" {
		fmt.Fprintf(&detailRows, "<tr><td style='color:#59495b;padding:4px 0;'>Місце</td><td style='padding:4px 0;font-weight:600;'>%s</td></tr>", safeLocation)
	}

	var meetingLinkHTML string
	if safeMeetingURL != "" {
		meetingLinkHTML = fmt.Sprintf(`<p style="margin:16px 0 0;"><a href="%s" style="display:inline-block;border-radius:12px;background:linear-gradient(135deg,#ff6b57,#f6a524);color:#ffffff;font-weight:700;text-decoration:none;padding:12px 20px;">Приєднатися до зустрічі</a></p>`, safeMeetingURL)
	}

	var appLinkHTML string
	if s.frontendURL != "" {
		appLink := html.EscapeString(fmt.Sprintf("%s/candidate/applications/%s", s.frontendURL, application.Application.ID.String()))
		appLinkHTML = fmt.Sprintf(`<p style="margin:12px 0 0;font-size:13px;"><a href="%s" style="color:#d94d36;">Переглянути деталі заявки</a></p>`, appLink)
	}

	htmlBody := fmt.Sprintf(`<!doctype html>
<html lang="uk">
<body style="margin:0;background:#fff7ec;color:#251826;font-family:Arial,sans-serif;">
  <table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="background:#fff7ec;padding:32px 16px;">
    <tr><td align="center">
      <table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="max-width:560px;background:#ffffff;border:1px solid #f0dac7;border-radius:18px;padding:32px;">
        <tr><td>
          <p style="margin:0 0 10px;color:#d94d36;font-size:12px;font-weight:700;letter-spacing:.08em;text-transform:uppercase;">JobBoard</p>
          <h1 style="margin:0 0 12px;color:#251826;font-size:26px;line-height:1.2;">Співбесіду заплановано</h1>
          <p style="margin:0 0 20px;color:#59495b;font-size:16px;line-height:1.6;">Вітаємо, %s! Рекрутер запланував співбесіду за вакансією <strong>%s</strong>.</p>
          <table style="width:100%%;border-collapse:collapse;margin:0 0 16px;">
            %s
          </table>
          %s%s
          <p style="margin:24px 0 0;color:#7a6b7d;font-size:13px;">Якщо у вас є питання, зв'яжіться з рекрутером через платформу.</p>
        </td></tr>
      </table>
    </td></tr>
  </table>
</body>
</html>`, safeCandidateName, safeVacancyTitle, detailRows.String(), meetingLinkHTML, appLinkHTML)

	return s.send(ctx, user.Email, subject, textBody, htmlBody)
}
