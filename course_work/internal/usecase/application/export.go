package application

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
)

func (s *Service) ExportApplicantsCSV(ctx context.Context, actorUserID uuid.UUID, actorRole string, vacancyID uuid.UUID) ([]byte, string, error) {
	companyID, err := s.getRecruiterCompanyID(ctx, actorUserID, actorRole)
	if err != nil {
		return nil, "", err
	}
	if vacancyID == uuid.Nil {
		return nil, "", apperrors.Validation("некоректний запит", map[string]string{"id": "ідентифікатор вакансії є обов'язковим"})
	}
	if _, err := s.getOwnedVacancy(ctx, vacancyID, companyID); err != nil {
		return nil, "", err
	}

	rows, err := s.applications.ListApplicantExportRows(ctx, domain.RecruiterApplicantListParams{
		VacancyID: vacancyID,
		CompanyID: companyID,
	})
	if err != nil {
		return nil, "", err
	}

	var buffer bytes.Buffer
	buffer.WriteString("\ufeff")
	writer := csv.NewWriter(&buffer)
	if err := writer.Write([]string{
		"application_id",
		"candidate_name",
		"candidate_email",
		"candidate_phone",
		"candidate_title",
		"stage",
		"status",
		"match_score",
		"applied_at",
		"resume_filename",
		"skills",
		"vacancy_title",
	}); err != nil {
		return nil, "", fmt.Errorf("write csv header: %w", err)
	}

	for _, row := range rows {
		matchScore := ""
		if row.MatchScore != nil {
			matchScore = fmt.Sprint(*row.MatchScore)
		}
		if err := writer.Write([]string{
			row.ApplicationID.String(),
			row.CandidateName,
			row.CandidateEmail,
			row.CandidatePhone,
			row.CandidateTitle,
			row.Stage,
			row.Status,
			matchScore,
			row.AppliedAt.Format("2006-01-02 15:04:05 MST"),
			row.ResumeFilename,
			strings.Join(row.Skills, ", "),
			row.VacancyTitle,
		}); err != nil {
			return nil, "", fmt.Errorf("write csv row: %w", err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, "", fmt.Errorf("flush csv: %w", err)
	}

	return buffer.Bytes(), fmt.Sprintf("applicants-%s.csv", vacancyID.String()), nil
}
