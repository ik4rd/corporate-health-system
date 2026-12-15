package risks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/wellora/calccore"

	"github.com/wellora/wellora/services/api/internal/domain"
	"github.com/wellora/wellora/services/api/internal/store"
)

type Service struct {
	store *store.Store
}

type Result struct {
	Assessment    domain.RiskAssessment
	Factors       []domain.RiskFactor
	MissingFields []string
	RiskLevelText string
}

func New(store *store.Store) *Service {
	return &Service{store: store}
}

func (s *Service) CalculateLatest(ctx context.Context, organizationID, memberID string, assessedAt time.Time) (Result, error) {
	member, err := s.store.GetMember(ctx, organizationID, memberID)
	if err != nil {
		return Result{}, err
	}

	survey, err := s.store.LatestCompletedSurvey(ctx, memberID, assessedAt)
	if errors.Is(err, store.ErrNotFound) {
		return s.calculate(ctx, member, nil, assessedAt)
	}
	if err != nil {
		return Result{}, err
	}

	return s.calculate(ctx, member, &survey, assessedAt)
}

func (s *Service) CalculateSurvey(ctx context.Context, organizationID, memberID, surveyID string, assessedAt time.Time) (Result, error) {
	member, err := s.store.GetMember(ctx, organizationID, memberID)
	if err != nil {
		return Result{}, err
	}

	survey, err := s.store.GetSurvey(ctx, surveyID)
	if err != nil {
		return Result{}, err
	}

	return s.calculate(ctx, member, &survey, assessedAt)
}

func (s *Service) calculate(ctx context.Context, member domain.Member, survey *domain.Survey, assessedAt time.Time) (Result, error) {
	age := calccore.AgeAt(member.BirthDate, assessedAt)
	input := calccore.FindriscInput{
		Model:          calccore.ModelFindrisc,
		ModelVersion:   calccore.FindriscModelVersion,
		AssessmentDate: assessedAt.Format("2006-01-02"),
		AgeYears:       &age,
		Sex:            &member.Sex,
		BMI:            calccore.BMI(member.HeightCm, member.WeightKg),
		WaistCm:        member.WaistCm,
	}
	if survey != nil {
		input.PhysicalActivity30MinDaily = survey.PhysicalActivity30Min
		input.VegetablesFruitDaily = survey.VegetablesFruitDaily
		input.HypertensionMedication = survey.HypertensionMedication
		input.PreviousHighGlucose = survey.PreviousHighGlucose
		input.FamilyHistoryDiabetes = survey.FamilyHistoryDiabetes
	}

	result, err := calccore.CalculateFindrisc(input)
	if err != nil {
		return Result{}, fmt.Errorf("calculate FINDRISC: %w", err)
	}

	surveyID := ""
	if survey != nil {
		surveyID = survey.ID
	}

	snapshot, err := json.Marshal(map[string]any{
		"survey_id":      surveyID,
		"missing_fields": result.MissingFields,
		"input":          input,
	})
	if err != nil {
		return Result{}, err
	}

	assessment := domain.RiskAssessment{
		MemberID:         member.ID,
		Model:            result.Model,
		ModelVersion:     result.ModelVersion,
		AssessedAt:       assessedAt.UTC(),
		Status:           result.Status,
		Score:            result.Score,
		RiskLevel:        result.RiskLevel,
		DataCompleteness: result.DataCompleteness,
		InputSnapshot:    snapshot,
	}

	factors := make([]domain.RiskFactor, 0, len(result.Factors))
	for _, factor := range result.Factors {
		factors = append(factors, domain.RiskFactor{
			Code:       factor.Code,
			LabelRU:    factor.LabelRU,
			ValueJSON:  factor.Value,
			Points:     factor.Points,
			Modifiable: factor.Modifiable,
			SortOrder:  factor.SortOrder,
		})
	}

	coreRecommendations := calccore.BuildRecommendations(result)
	recommendations := make([]domain.Recommendation, 0, len(coreRecommendations))
	for _, item := range coreRecommendations {
		recommendations = append(recommendations, domain.Recommendation{
			Code:     item.Code,
			TitleRU:  item.TitleRU,
			BodyRU:   item.BodyRU,
			Priority: item.Priority,
		})
	}

	assessment, err = s.store.InsertAssessment(ctx, assessment, factors, recommendations)
	if err != nil {
		return Result{}, fmt.Errorf("save FINDRISC assessment: %w", err)
	}

	levelText := ""
	if result.RiskLevel != nil {
		levelText = calccore.RiskLevelLabel(*result.RiskLevel)
	}

	return Result{
		Assessment:    assessment,
		Factors:       factors,
		MissingFields: result.MissingFields,
		RiskLevelText: levelText,
	}, nil
}
