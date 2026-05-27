package email

import (
	"context"

	"course_work/internal/domain"
	"go.uber.org/zap"
)

type Sender struct {
	logger *zap.Logger
}

func NewSender(logger *zap.Logger) *Sender {
	return &Sender{logger: logger}
}

func (s *Sender) SendPasswordReset(ctx context.Context, user domain.User, rawToken string) error {
	s.logger.Info("email sender stub: password reset",
		zap.String("user_id", user.ID.String()),
		zap.String("email", user.Email),
		zap.String("delivery", "stub"),
	)
	return nil
}

func (s *Sender) SendEmailVerification(ctx context.Context, user domain.User, rawToken string) error {
	s.logger.Info("email sender stub: email verification",
		zap.String("user_id", user.ID.String()),
		zap.String("email", user.Email),
		zap.String("delivery", "stub"),
	)
	return nil
}

func (s *Sender) SendApplicationSubmitted(ctx context.Context, user domain.User, application domain.ApplicationDetail) error {
	s.logger.Info("email sender stub: application submitted",
		zap.String("user_id", user.ID.String()),
		zap.String("email", user.Email),
		zap.String("application_id", application.Application.ID.String()),
		zap.String("vacancy_id", application.Application.VacancyID.String()),
	)
	return nil
}

func (s *Sender) SendApplicationStageChanged(ctx context.Context, user domain.User, application domain.ApplicationDetail) error {
	s.logger.Info("email sender stub: application stage changed",
		zap.String("user_id", user.ID.String()),
		zap.String("email", user.Email),
		zap.String("application_id", application.Application.ID.String()),
		zap.String("vacancy_id", application.Application.VacancyID.String()),
		zap.String("stage", application.Application.Stage),
	)
	return nil
}

func (s *Sender) SendApplicationRejected(ctx context.Context, user domain.User, application domain.ApplicationDetail) error {
	s.logger.Info("email sender stub: application rejected",
		zap.String("user_id", user.ID.String()),
		zap.String("email", user.Email),
		zap.String("application_id", application.Application.ID.String()),
		zap.String("vacancy_id", application.Application.VacancyID.String()),
	)
	return nil
}

func (s *Sender) SendApplicationHired(ctx context.Context, user domain.User, application domain.ApplicationDetail) error {
	s.logger.Info("email sender stub: application hired",
		zap.String("user_id", user.ID.String()),
		zap.String("email", user.Email),
		zap.String("application_id", application.Application.ID.String()),
		zap.String("vacancy_id", application.Application.VacancyID.String()),
	)
	return nil
}
