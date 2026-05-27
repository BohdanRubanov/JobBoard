package application

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
)

func (s *Service) ScheduleInterview(ctx context.Context, actorUserID uuid.UUID, actorRole string, applicationID uuid.UUID, input InterviewInput) (*domain.Interview, error) {
	companyID, err := s.getRecruiterCompanyID(ctx, actorUserID, actorRole)
	if err != nil {
		return nil, err
	}
	if s.interviews == nil {
		return nil, apperrors.Internal("interview repository is not configured")
	}
	if applicationID == uuid.Nil {
		return nil, apperrors.Validation("invalid request", map[string]string{"id": "application id is required"})
	}

	scheduledAt := input.ScheduledAt.UTC()
	if !scheduledAt.After(time.Now().UTC()) {
		return nil, apperrors.Validation("invalid request", map[string]string{"scheduled_at": "interview must be scheduled in the future"})
	}
	duration := input.DurationMinutes
	if duration <= 0 {
		duration = 30
	}
	if duration > 480 {
		return nil, apperrors.Validation("invalid request", map[string]string{"duration_minutes": "duration must be 480 minutes or less"})
	}

	var result *domain.Interview
	if err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		detail, err := s.getRecruiterApplication(txCtx, applicationID, companyID, true)
		if err != nil {
			return err
		}
		if detail.Application.Status != domain.ApplicationStatusActive || detail.Application.Stage == domain.ApplicationStageRejected || detail.Application.Stage == domain.ApplicationStageHired {
			return apperrors.Conflict("cannot schedule an interview for this application")
		}

		interview := &domain.Interview{
			ApplicationID:   detail.Application.ID,
			VacancyID:       detail.Application.VacancyID,
			CandidateUserID: detail.Application.CandidateUserID,
			RecruiterUserID: actorUserID,
			CompanyID:       companyID,
			ScheduledAt:     scheduledAt,
			DurationMinutes: duration,
			Location:        strings.TrimSpace(input.Location),
			MeetingURL:      strings.TrimSpace(input.MeetingURL),
			Notes:           strings.TrimSpace(input.Notes),
			Status:          domain.InterviewStatusScheduled,
		}
		if err := s.interviews.Create(txCtx, interview); err != nil {
			return err
		}

		if detail.Application.Stage == domain.ApplicationStageSubmitted || detail.Application.Stage == domain.ApplicationStageReviewing {
			now := time.Now().UTC()
			detail.Application.Stage = domain.ApplicationStageInterview
			detail.Application.ReviewedAt = &now
			if err := s.applications.Update(txCtx, &detail.Application); err != nil {
				return err
			}
		}

		if s.notifications != nil {
			if _, err := s.notifications.Create(txCtx, notificationInput(
				detail.Application.CandidateUserID,
				domain.NotificationTypeInterviewScheduled,
				"Interview scheduled",
				fmt.Sprintf("Your interview for %s is scheduled for %s.", detail.Vacancy.Title, scheduledAt.Format(time.RFC1123)),
				detail,
				map[string]any{
					"interview_id": interview.ID.String(),
					"scheduled_at": scheduledAt.Format(time.RFC3339),
				},
			)); err != nil {
				return err
			}
		}

		result = interview
		return nil
	}); err != nil {
		return nil, err
	}

	s.logger.Info("interview scheduled",
		zap.String("user_id", actorUserID.String()),
		zap.String("application_id", applicationID.String()),
		zap.String("interview_id", result.ID.String()),
	)
	return result, nil
}

func (s *Service) ListInterviews(ctx context.Context, actorUserID uuid.UUID, actorRole string, applicationID uuid.UUID) ([]domain.Interview, error) {
	if s.interviews == nil {
		return nil, apperrors.Internal("interview repository is not configured")
	}
	if applicationID == uuid.Nil {
		return nil, apperrors.Validation("invalid request", map[string]string{"id": "application id is required"})
	}

	switch actorRole {
	case domain.UserRoleCandidate:
		if _, err := s.applications.GetByCandidateID(ctx, applicationID, actorUserID); err != nil {
			return nil, err
		}
	case domain.UserRoleRecruiter:
		companyID, err := s.getRecruiterCompanyID(ctx, actorUserID, actorRole)
		if err != nil {
			return nil, err
		}
		if _, err := s.getRecruiterApplication(ctx, applicationID, companyID, false); err != nil {
			return nil, err
		}
	default:
		return nil, apperrors.Forbidden("unsupported role")
	}

	return s.interviews.ListByApplicationID(ctx, applicationID)
}

func (s *Service) UpdateInterview(ctx context.Context, actorUserID uuid.UUID, actorRole string, interviewID uuid.UUID, input UpdateInterviewInput) (*domain.Interview, error) {
	companyID, err := s.getRecruiterCompanyID(ctx, actorUserID, actorRole)
	if err != nil {
		return nil, err
	}
	if s.interviews == nil {
		return nil, apperrors.Internal("interview repository is not configured")
	}
	if interviewID == uuid.Nil {
		return nil, apperrors.Validation("invalid request", map[string]string{"id": "interview id is required"})
	}

	var result *domain.Interview
	if err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.interviews.GetByID(txCtx, interviewID)
		if err != nil {
			return err
		}
		detail, err := s.getRecruiterApplication(txCtx, current.ApplicationID, companyID, false)
		if err != nil {
			return err
		}

		rescheduled := false
		if input.ScheduledAt != nil {
			next := input.ScheduledAt.UTC()
			if !next.After(time.Now().UTC()) {
				return apperrors.Validation("invalid request", map[string]string{"scheduled_at": "interview must be scheduled in the future"})
			}
			if !next.Equal(current.ScheduledAt) {
				current.ScheduledAt = next
				rescheduled = true
			}
		}
		if input.DurationMinutes != nil {
			current.DurationMinutes = *input.DurationMinutes
		}
		if input.Location != nil {
			current.Location = strings.TrimSpace(*input.Location)
		}
		if input.MeetingURL != nil {
			current.MeetingURL = strings.TrimSpace(*input.MeetingURL)
		}
		if input.Notes != nil {
			current.Notes = strings.TrimSpace(*input.Notes)
		}
		if input.Status != nil {
			status := strings.TrimSpace(*input.Status)
			if !isInterviewStatus(status) {
				return apperrors.Validation("invalid request", map[string]string{"status": "invalid interview status"})
			}
			current.Status = status
			if status == domain.InterviewStatusCancelled && current.CancelledAt == nil {
				now := time.Now().UTC()
				current.CancelledAt = &now
			}
		} else if rescheduled && current.Status != domain.InterviewStatusCancelled {
			current.Status = domain.InterviewStatusRescheduled
		}

		if err := s.interviews.Update(txCtx, current); err != nil {
			return err
		}
		if s.notifications != nil && rescheduled {
			if _, err := s.notifications.Create(txCtx, notificationInput(
				current.CandidateUserID,
				domain.NotificationTypeInterviewRescheduled,
				"Interview rescheduled",
				fmt.Sprintf("Your interview for %s was rescheduled to %s.", detail.Vacancy.Title, current.ScheduledAt.Format(time.RFC1123)),
				detail,
				map[string]any{
					"interview_id": current.ID.String(),
					"scheduled_at": current.ScheduledAt.Format(time.RFC3339),
				},
			)); err != nil {
				return err
			}
		}
		result = current
		return nil
	}); err != nil {
		return nil, err
	}
	return result, nil
}

func (s *Service) CancelInterview(ctx context.Context, actorUserID uuid.UUID, actorRole string, interviewID uuid.UUID) (*domain.Interview, error) {
	companyID, err := s.getRecruiterCompanyID(ctx, actorUserID, actorRole)
	if err != nil {
		return nil, err
	}
	if s.interviews == nil {
		return nil, apperrors.Internal("interview repository is not configured")
	}
	if interviewID == uuid.Nil {
		return nil, apperrors.Validation("invalid request", map[string]string{"id": "interview id is required"})
	}

	var result *domain.Interview
	if err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.interviews.GetByID(txCtx, interviewID)
		if err != nil {
			return err
		}
		detail, err := s.getRecruiterApplication(txCtx, current.ApplicationID, companyID, false)
		if err != nil {
			return err
		}
		if current.Status == domain.InterviewStatusCancelled {
			result = current
			return nil
		}

		now := time.Now().UTC()
		current.Status = domain.InterviewStatusCancelled
		current.CancelledAt = &now
		if err := s.interviews.Update(txCtx, current); err != nil {
			return err
		}

		if s.notifications != nil {
			if _, err := s.notifications.Create(txCtx, notificationInput(
				current.CandidateUserID,
				domain.NotificationTypeInterviewCancelled,
				"Interview cancelled",
				fmt.Sprintf("Your interview for %s was cancelled.", detail.Vacancy.Title),
				detail,
				map[string]any{"interview_id": current.ID.String()},
			)); err != nil {
				return err
			}
		}

		result = current
		return nil
	}); err != nil {
		return nil, err
	}
	return result, nil
}

func isInterviewStatus(status string) bool {
	switch status {
	case domain.InterviewStatusScheduled, domain.InterviewStatusRescheduled, domain.InterviewStatusCancelled, domain.InterviewStatusCompleted:
		return true
	default:
		return false
	}
}
