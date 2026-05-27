package application

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
)

func (s *Service) Apply(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID, input ApplyInput) (*domain.ApplicationDetail, error) {
	if err := ensureCandidateActor(actorUserID, actorRole); err != nil {
		return nil, err
	}

	if vacancyID == uuid.Nil {
		return nil, apperrors.Validation("некоректний запит", map[string]string{
			"id": "ідентифікатор вакансії є обов'язковим",
		})
	}

	var result *domain.ApplicationDetail
	var recruiterUser *domain.User
	if err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		profile, err := s.candidateProfiles.GetByUserID(txCtx, actorUserID)
		if err != nil {
			return err
		}
		if input.ResumeFileID != nil && (profile.ResumeFileID == nil || *profile.ResumeFileID != *input.ResumeFileID) {
			return apperrors.Forbidden("файл резюме не належить профілю кандидата")
		}

		vacancy, err := s.vacancies.GetPublishedByID(txCtx, vacancyID)
		if err != nil {
			return err
		}

		recruiter, err := s.users.GetByID(txCtx, vacancy.Vacancy.CreatedByUserID)
		if err != nil {
			return err
		}
		recruiterUser = recruiter

		application := &domain.Application{
			VacancyID:       vacancyID,
			CandidateUserID: actorUserID,
			ResumeFileID:    input.ResumeFileID,
			CoverLetter:     strings.TrimSpace(input.CoverLetter),
			Stage:           domain.ApplicationStageSubmitted,
			Status:          domain.ApplicationStatusActive,
		}

		if err := s.applications.Create(txCtx, application); err != nil {
			return err
		}

		detail, err := s.applications.GetByCandidateID(txCtx, application.ID, actorUserID)
		if err != nil {
			return err
		}

		detail, err = s.enrichApplicationDetail(txCtx, detail)
		if err != nil {
			return err
		}
		result = detail
		if s.notifications != nil {
			if _, err := s.notifications.Create(txCtx, notificationInput(
				vacancy.Vacancy.CreatedByUserID,
				domain.NotificationTypeApplicationSubmitted,
				"Новий відгук",
				fmt.Sprintf("Кандидат відгукнувся на вакансію «%s».", detail.Vacancy.Title),
				detail,
				map[string]any{},
			)); err != nil {
				return err
			}
		}

		return nil
	}); err != nil {
		return nil, err
	}

	s.logger.Info("application created",
		zap.String("user_id", actorUserID.String()),
		zap.String("vacancy_id", vacancyID.String()),
		zap.String("application_id", result.Application.ID.String()),
	)

	if s.emailSender != nil && recruiterUser != nil {
		if err := s.emailSender.SendApplicationSubmitted(ctx, *recruiterUser, *result); err != nil {
			s.logger.Warn("application submitted email hook failed",
				zap.String("user_id", recruiterUser.ID.String()),
				zap.String("application_id", result.Application.ID.String()),
				zap.Error(err),
			)
		}
	}

	return result, nil
}

func (s *Service) ListMyApplications(ctx context.Context, actorUserID uuid.UUID, actorRole string, input CandidateListInput) (*ListResult[domain.CandidateApplicationSummary], error) {
	if err := ensureCandidateActor(actorUserID, actorRole); err != nil {
		return nil, err
	}

	limit := normalizeListLimit(input.Limit)
	offset := normalizeListOffset(input.Offset)

	items, err := s.applications.ListByCandidateID(ctx, domain.CandidateApplicationListParams{
		CandidateUserID: actorUserID,
		Status:          strings.TrimSpace(input.Status),
		Stage:           strings.TrimSpace(input.Stage),
		Limit:           limit + 1,
		Offset:          offset,
	})
	if err != nil {
		return nil, err
	}

	result := &ListResult[domain.CandidateApplicationSummary]{
		Items:  items,
		Limit:  limit,
		Offset: offset,
	}
	if len(items) > limit {
		result.Items = items[:limit]
		result.NextOffset = computeNextOffset(offset, limit, len(items))
	}

	return result, nil
}

func (s *Service) GetMyApplication(ctx context.Context, actorUserID uuid.UUID, actorRole string, applicationID uuid.UUID) (*domain.ApplicationDetail, error) {
	if err := ensureCandidateActor(actorUserID, actorRole); err != nil {
		return nil, err
	}

	if applicationID == uuid.Nil {
		return nil, apperrors.Validation("некоректний запит", map[string]string{
			"id": "ідентифікатор заявки є обов'язковим",
		})
	}

	detail, err := s.applications.GetByCandidateID(ctx, applicationID, actorUserID)
	if err != nil {
		return nil, err
	}
	return s.enrichApplicationDetail(ctx, detail)
}

func (s *Service) Withdraw(ctx context.Context, actorUserID uuid.UUID, actorRole string, applicationID uuid.UUID) (*domain.ApplicationDetail, error) {
	if err := ensureCandidateActor(actorUserID, actorRole); err != nil {
		return nil, err
	}

	if applicationID == uuid.Nil {
		return nil, apperrors.Validation("некоректний запит", map[string]string{
			"id": "ідентифікатор заявки є обов'язковим",
		})
	}

	var result *domain.ApplicationDetail
	if err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.applications.GetByCandidateIDForUpdate(txCtx, applicationID, actorUserID)
		if err != nil {
			return err
		}

		if !current.Application.CanWithdraw() {
			return apperrors.Conflict("заявку не можна відкликати в поточному стані")
		}

		current.Application.Status = domain.ApplicationStatusWithdrawn
		if err := s.applications.Update(txCtx, &current.Application); err != nil {
			return err
		}

		result, err = s.applications.GetByCandidateID(txCtx, applicationID, actorUserID)
		if err != nil {
			return err
		}
		result, err = s.enrichApplicationDetail(txCtx, result)
		return err
	}); err != nil {
		return nil, err
	}

	s.logger.Info("application withdrawn",
		zap.String("user_id", actorUserID.String()),
		zap.String("application_id", applicationID.String()),
	)

	return result, nil
}
