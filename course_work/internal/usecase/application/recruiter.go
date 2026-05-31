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

func (s *Service) ListApplicants(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID, input ApplicantListInput) (*ListResult[domain.ApplicantSummary], error) {
	companyID, err := s.getRecruiterCompanyID(ctx, actorUserID, actorRole)
	if err != nil {
		return nil, err
	}

	if vacancyID == uuid.Nil {
		return nil, apperrors.Validation("некоректний запит", map[string]string{
			"id": "ідентифікатор вакансії є обов'язковим",
		})
	}

	if _, err := s.getOwnedVacancy(ctx, vacancyID, companyID); err != nil {
		return nil, err
	}

	limit := normalizeListLimit(input.Limit)
	offset := normalizeListOffset(input.Offset)

	items, err := s.applications.ListApplicants(ctx, domain.RecruiterApplicantListParams{
		VacancyID: vacancyID,
		CompanyID: companyID,
		Query:     strings.TrimSpace(input.Query),
		Stage:     strings.TrimSpace(input.Stage),
		Status:    strings.TrimSpace(input.Status),
		Sort:      normalizeApplicantSort(input.Sort),
		Limit:     limit + 1,
		Offset:    offset,
	})
	if err != nil {
		return nil, err
	}

	result := &ListResult[domain.ApplicantSummary]{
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

func (s *Service) GetRecruiterApplication(ctx context.Context, actorUserID uuid.UUID, actorRole string, applicationID uuid.UUID) (*domain.ApplicationDetail, error) {
	companyID, err := s.getRecruiterCompanyID(ctx, actorUserID, actorRole)
	if err != nil {
		return nil, err
	}

	if applicationID == uuid.Nil {
		return nil, apperrors.Validation("некоректний запит", map[string]string{
			"id": "ідентифікатор заявки є обов'язковим",
		})
	}

	return s.getRecruiterApplication(ctx, applicationID, companyID, false)
}

func (s *Service) ChangeStage(ctx context.Context, actorUserID uuid.UUID, actorRole string, applicationID uuid.UUID, nextStage string) (*domain.ApplicationDetail, error) {
	return s.transitionApplication(ctx, actorUserID, actorRole, applicationID, strings.TrimSpace(nextStage), "stage")
}

func (s *Service) Reject(ctx context.Context, actorUserID uuid.UUID, actorRole string, applicationID uuid.UUID) (*domain.ApplicationDetail, error) {
	return s.transitionApplication(ctx, actorUserID, actorRole, applicationID, domain.ApplicationStageRejected, "reject")
}

func (s *Service) Hire(ctx context.Context, actorUserID uuid.UUID, actorRole string, applicationID uuid.UUID) (*domain.ApplicationDetail, error) {
	return s.transitionApplication(ctx, actorUserID, actorRole, applicationID, domain.ApplicationStageHired, "hire")
}

func (s *Service) transitionApplication(ctx context.Context, actorUserID uuid.UUID, actorRole string, applicationID uuid.UUID, nextStage string, action string) (*domain.ApplicationDetail, error) {
	companyID, err := s.getRecruiterCompanyID(ctx, actorUserID, actorRole)
	if err != nil {
		return nil, err
	}

	if applicationID == uuid.Nil {
		return nil, apperrors.Validation("некоректний запит", map[string]string{
			"id": "ідентифікатор заявки є обов'язковим",
		})
	}

	now := time.Now().UTC()
	var result *domain.ApplicationDetail
	var candidateUser *domain.User
	if err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.getRecruiterApplication(txCtx, applicationID, companyID, true)
		if err != nil {
			return err
		}

		user, err := s.users.GetByID(txCtx, current.Application.CandidateUserID)
		if err != nil {
			return err
		}
		candidateUser = user

		switch action {
		case "stage":
			if !current.Application.CanMoveToStage(nextStage) {
				return apperrors.Conflict("некоректний перехід етапу заявки")
			}
			current.Application.Stage = nextStage
			current.Application.ReviewedAt = &now
			if nextStage == domain.ApplicationStageHired {
				current.Application.Status = domain.ApplicationStatusHired
			}
		case "reject":
			if !current.Application.CanReject() {
				return apperrors.Conflict("заявку не можна відхилити в поточному стані")
			}
			current.Application.Stage = domain.ApplicationStageRejected
			current.Application.Status = domain.ApplicationStatusRejected
			current.Application.ReviewedAt = &now
		case "hire":
			if !current.Application.CanHire() {
				return apperrors.Conflict("заявку не можна прийняти в поточному стані")
			}
			current.Application.Stage = domain.ApplicationStageHired
			current.Application.Status = domain.ApplicationStatusHired
			current.Application.ReviewedAt = &now
		default:
			return apperrors.Internal("unsupported application transition")
		}

		if err := s.applications.Update(txCtx, &current.Application); err != nil {
			return err
		}

		result, err = s.getRecruiterApplication(txCtx, applicationID, companyID, false)
		if err != nil {
			return err
		}

		if s.notifications != nil {
			input := notificationInput(
				current.Application.CandidateUserID,
				domain.NotificationTypeApplicationStageChanged,
				"Етап заявки оновлено",
				fmt.Sprintf("Вашу заявку на «%s» переведено на етап %s.", result.Vacancy.Title, result.Application.Stage),
				result,
				map[string]any{},
			)
			switch action {
			case "reject":
				input.Type = domain.NotificationTypeApplicationRejected
				input.Title = "Заявку відхилено"
				input.Body = fmt.Sprintf("Вашу заявку на «%s» відхилено.", result.Vacancy.Title)
			case "hire":
				input.Type = domain.NotificationTypeApplicationHired
				input.Title = "Заявку прийнято"
				input.Body = fmt.Sprintf("Вашу заявку на «%s» позначено як прийняту.", result.Vacancy.Title)
			}
			if _, err := s.notifications.Create(txCtx, input); err != nil {
				return err
			}
		}

		return nil
	}); err != nil {
		return nil, err
	}

	s.logger.Info("application status changed",
		zap.String("user_id", actorUserID.String()),
		zap.String("application_id", applicationID.String()),
		zap.String("action", action),
		zap.String("stage", result.Application.Stage),
		zap.String("status", result.Application.Status),
	)
	s.logger.Info("audit application transition",
		zap.String("action", "application_"+action),
		zap.String("result", "success"),
		zap.String("user_id", actorUserID.String()),
		zap.String("application_id", applicationID.String()),
		zap.String("vacancy_id", result.Application.VacancyID.String()),
		zap.String("stage", result.Application.Stage),
		zap.String("status", result.Application.Status),
	)

	if s.emailSender != nil && candidateUser != nil {
		var err error
		switch action {
		case "reject":
			err = s.emailSender.SendApplicationRejected(ctx, *candidateUser, *result)
		case "hire":
			err = s.emailSender.SendApplicationHired(ctx, *candidateUser, *result)
		default:
			err = s.emailSender.SendApplicationStageChanged(ctx, *candidateUser, *result)
		}
		if err != nil {
			s.logger.Warn("application email hook failed",
				zap.String("user_id", candidateUser.ID.String()),
				zap.String("application_id", applicationID.String()),
				zap.String("action", action),
				zap.Error(err),
			)
		}
	}

	return result, nil
}
