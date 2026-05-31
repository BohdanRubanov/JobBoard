package candidate

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"course_work/internal/apperrors"
	"course_work/internal/domain"
)

type UseCase interface {
	GetMe(ctx context.Context, userID uuid.UUID) (*domain.CandidateProfile, error)
	UpdateMe(ctx context.Context, userID uuid.UUID, input UpdateInput) (*domain.CandidateProfile, error)
	ListSkills(ctx context.Context, userID uuid.UUID) ([]domain.CandidateSkill, error)
	CreateSkill(ctx context.Context, userID uuid.UUID, input SkillInput) (*domain.CandidateSkill, error)
	DeleteSkill(ctx context.Context, userID uuid.UUID, skillID uuid.UUID) error
	ListExperience(ctx context.Context, userID uuid.UUID) ([]domain.CandidateExperience, error)
	CreateExperience(ctx context.Context, userID uuid.UUID, input ExperienceInput) (*domain.CandidateExperience, error)
	UpdateExperience(ctx context.Context, userID uuid.UUID, experienceID uuid.UUID, input ExperienceInput) (*domain.CandidateExperience, error)
	DeleteExperience(ctx context.Context, userID uuid.UUID, experienceID uuid.UUID) error
	ListEducation(ctx context.Context, userID uuid.UUID) ([]domain.CandidateEducation, error)
	CreateEducation(ctx context.Context, userID uuid.UUID, input EducationInput) (*domain.CandidateEducation, error)
	UpdateEducation(ctx context.Context, userID uuid.UUID, educationID uuid.UUID, input EducationInput) (*domain.CandidateEducation, error)
	DeleteEducation(ctx context.Context, userID uuid.UUID, educationID uuid.UUID) error
}

type Service struct {
	repo   domain.CandidateProfileRepository
	logger *zap.Logger
}

type UpdateInput struct {
	FirstName         string
	LastName          string
	Headline          string
	Bio               string
	Phone             string
	City              string
	Country           string
	CurrentTitle      string
	YearsExperience   *int
	ExpectedSalaryMin *int
	ExpectedSalaryMax *int
	SalaryCurrency    string
	LinkedInURL       string
	PortfolioURL      string
}

type SkillInput struct {
	Name string
}

type ExperienceInput struct {
	Title       string
	Company     string
	StartDate   string
	EndDate     string
	Description string
}

type EducationInput struct {
	Institution  string
	Degree       string
	FieldOfStudy string
	StartYear    *int
	EndYear      *int
}

func NewService(repo domain.CandidateProfileRepository, logger *zap.Logger) *Service {
	return &Service{repo: repo, logger: logger}
}

func (s *Service) GetMe(ctx context.Context, userID uuid.UUID) (*domain.CandidateProfile, error) {
	if userID == uuid.Nil {
		return nil, apperrors.Unauthorized("потрібна автентифікація")
	}

	return s.repo.GetByUserID(ctx, userID)
}

func (s *Service) UpdateMe(ctx context.Context, userID uuid.UUID, input UpdateInput) (*domain.CandidateProfile, error) {
	if userID == uuid.Nil {
		return nil, apperrors.Unauthorized("потрібна автентифікація")
	}

	firstName := strings.TrimSpace(input.FirstName)
	lastName := strings.TrimSpace(input.LastName)
	if firstName == "" || lastName == "" {
		return nil, apperrors.Validation("некоректний запит", map[string]string{
			"first_name": "ім'я є обов'язковим",
			"last_name":  "прізвище є обов'язковим",
		})
	}

	if input.YearsExperience != nil && *input.YearsExperience < 0 {
		return nil, apperrors.Validation("некоректний запит", map[string]string{
			"years_experience": "years experience must be non-negative",
		})
	}

	if input.ExpectedSalaryMin != nil && input.ExpectedSalaryMax != nil && *input.ExpectedSalaryMin > *input.ExpectedSalaryMax {
		return nil, apperrors.Validation("некоректний запит", map[string]string{
			"expected_salary_max": "expected salary max must be greater than or equal to min",
		})
	}

	profile := &domain.CandidateProfile{
		UserID:            userID,
		FirstName:         firstName,
		LastName:          lastName,
		Headline:          strings.TrimSpace(input.Headline),
		Bio:               strings.TrimSpace(input.Bio),
		Phone:             strings.TrimSpace(input.Phone),
		City:              strings.TrimSpace(input.City),
		Country:           strings.TrimSpace(input.Country),
		CurrentTitle:      strings.TrimSpace(input.CurrentTitle),
		YearsExperience:   input.YearsExperience,
		ExpectedSalaryMin: input.ExpectedSalaryMin,
		ExpectedSalaryMax: input.ExpectedSalaryMax,
		SalaryCurrency:    strings.ToUpper(strings.TrimSpace(input.SalaryCurrency)),
		LinkedInURL:       strings.TrimSpace(input.LinkedInURL),
		PortfolioURL:      strings.TrimSpace(input.PortfolioURL),
	}

	if err := s.repo.Update(ctx, profile); err != nil {
		return nil, err
	}

	updated, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	s.logger.Info("candidate profile updated", zap.String("user_id", userID.String()))
	return updated, nil
}

func (s *Service) ListSkills(ctx context.Context, userID uuid.UUID) ([]domain.CandidateSkill, error) {
	if err := ensureUserID(userID); err != nil {
		return nil, err
	}
	return s.repo.ListSkills(ctx, userID)
}

func (s *Service) CreateSkill(ctx context.Context, userID uuid.UUID, input SkillInput) (*domain.CandidateSkill, error) {
	if err := ensureUserID(userID); err != nil {
		return nil, err
	}

	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, apperrors.Validation("некоректний запит", map[string]string{"name": "назва навички є обов'язковою"})
	}

	skill := &domain.CandidateSkill{CandidateUserID: userID, Name: name}
	if err := s.repo.CreateSkill(ctx, skill); err != nil {
		return nil, err
	}
	return skill, nil
}

func (s *Service) DeleteSkill(ctx context.Context, userID uuid.UUID, skillID uuid.UUID) error {
	if err := ensureUserID(userID); err != nil {
		return err
	}
	if skillID == uuid.Nil {
		return apperrors.Validation("некоректний запит", map[string]string{"id": "ідентифікатор навички є обов'язковим"})
	}
	return s.repo.DeleteSkill(ctx, userID, skillID)
}

func (s *Service) ListExperience(ctx context.Context, userID uuid.UUID) ([]domain.CandidateExperience, error) {
	if err := ensureUserID(userID); err != nil {
		return nil, err
	}
	return s.repo.ListExperience(ctx, userID)
}

func (s *Service) CreateExperience(ctx context.Context, userID uuid.UUID, input ExperienceInput) (*domain.CandidateExperience, error) {
	if err := ensureUserID(userID); err != nil {
		return nil, err
	}
	experience, err := buildExperience(userID, uuid.Nil, input)
	if err != nil {
		return nil, err
	}
	if err := s.repo.CreateExperience(ctx, experience); err != nil {
		return nil, err
	}
	return experience, nil
}

func (s *Service) UpdateExperience(ctx context.Context, userID uuid.UUID, experienceID uuid.UUID, input ExperienceInput) (*domain.CandidateExperience, error) {
	if err := ensureUserID(userID); err != nil {
		return nil, err
	}
	if experienceID == uuid.Nil {
		return nil, apperrors.Validation("некоректний запит", map[string]string{"id": "ідентифікатор досвіду є обов'язковим"})
	}
	experience, err := buildExperience(userID, experienceID, input)
	if err != nil {
		return nil, err
	}
	if err := s.repo.UpdateExperience(ctx, experience); err != nil {
		return nil, err
	}
	return experience, nil
}

func (s *Service) DeleteExperience(ctx context.Context, userID uuid.UUID, experienceID uuid.UUID) error {
	if err := ensureUserID(userID); err != nil {
		return err
	}
	if experienceID == uuid.Nil {
		return apperrors.Validation("некоректний запит", map[string]string{"id": "ідентифікатор досвіду є обов'язковим"})
	}
	return s.repo.DeleteExperience(ctx, userID, experienceID)
}

func (s *Service) ListEducation(ctx context.Context, userID uuid.UUID) ([]domain.CandidateEducation, error) {
	if err := ensureUserID(userID); err != nil {
		return nil, err
	}
	return s.repo.ListEducation(ctx, userID)
}

func (s *Service) CreateEducation(ctx context.Context, userID uuid.UUID, input EducationInput) (*domain.CandidateEducation, error) {
	if err := ensureUserID(userID); err != nil {
		return nil, err
	}
	education, err := buildEducation(userID, uuid.Nil, input)
	if err != nil {
		return nil, err
	}
	if err := s.repo.CreateEducation(ctx, education); err != nil {
		return nil, err
	}
	return education, nil
}

func (s *Service) UpdateEducation(ctx context.Context, userID uuid.UUID, educationID uuid.UUID, input EducationInput) (*domain.CandidateEducation, error) {
	if err := ensureUserID(userID); err != nil {
		return nil, err
	}
	if educationID == uuid.Nil {
		return nil, apperrors.Validation("некоректний запит", map[string]string{"id": "ідентифікатор освіти є обов'язковим"})
	}
	education, err := buildEducation(userID, educationID, input)
	if err != nil {
		return nil, err
	}
	if err := s.repo.UpdateEducation(ctx, education); err != nil {
		return nil, err
	}
	return education, nil
}

func (s *Service) DeleteEducation(ctx context.Context, userID uuid.UUID, educationID uuid.UUID) error {
	if err := ensureUserID(userID); err != nil {
		return err
	}
	if educationID == uuid.Nil {
		return apperrors.Validation("некоректний запит", map[string]string{"id": "ідентифікатор освіти є обов'язковим"})
	}
	return s.repo.DeleteEducation(ctx, userID, educationID)
}

func ensureUserID(userID uuid.UUID) error {
	if userID == uuid.Nil {
		return apperrors.Unauthorized("потрібна автентифікація")
	}
	return nil
}

func buildExperience(userID uuid.UUID, id uuid.UUID, input ExperienceInput) (*domain.CandidateExperience, error) {
	title := strings.TrimSpace(input.Title)
	company := strings.TrimSpace(input.Company)
	if title == "" || company == "" {
		return nil, apperrors.Validation("некоректний запит", map[string]string{
			"title":   "назва є обов'язковою",
			"company": "компанія є обов'язковою",
		})
	}
	return &domain.CandidateExperience{
		ID:              id,
		CandidateUserID: userID,
		Title:           title,
		Company:         company,
		StartDate:       strings.TrimSpace(input.StartDate),
		EndDate:         strings.TrimSpace(input.EndDate),
		Description:     strings.TrimSpace(input.Description),
	}, nil
}

func buildEducation(userID uuid.UUID, id uuid.UUID, input EducationInput) (*domain.CandidateEducation, error) {
	institution := strings.TrimSpace(input.Institution)
	degree := strings.TrimSpace(input.Degree)
	if institution == "" || degree == "" {
		return nil, apperrors.Validation("некоректний запит", map[string]string{
			"institution": "навчальний заклад є обов'язковим",
			"degree":      "ступінь є обов'язковою",
		})
	}
	if input.StartYear != nil && input.EndYear != nil && *input.StartYear > *input.EndYear {
		return nil, apperrors.Validation("некоректний запит", map[string]string{"end_year": "рік закінчення має бути не меншим за рік початку"})
	}
	return &domain.CandidateEducation{
		ID:              id,
		CandidateUserID: userID,
		Institution:     institution,
		Degree:          degree,
		FieldOfStudy:    strings.TrimSpace(input.FieldOfStudy),
		StartYear:       input.StartYear,
		EndYear:         input.EndYear,
	}, nil
}
