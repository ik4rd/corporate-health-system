package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/wellora/calccore"
)

type CostScenarioSummary struct {
	ID                string
	ProgramID         *string
	CreatedAt         time.Time
	TargetPopulation  int
	ParticipationRate float64
	ResultJSON        json.RawMessage
}

func (s *Store) HasActiveProgram(ctx context.Context, organizationID, programID string) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (
		   SELECT 1 FROM prevention_programs
		   WHERE organization_id = $1 AND id::text = $2 AND is_active = true
		 )`, organizationID, programID,
	).Scan(&exists)

	return exists, err
}

func (s *Store) CreateCostScenario(
	ctx context.Context,
	organizationID string,
	userID string,
	programID *string,
	input calccore.ScenarioInput,
	resultJSON []byte,
) (string, time.Time, error) {
	var id string
	var createdAt time.Time
	err := s.pool.QueryRow(ctx,
		`INSERT INTO cost_scenarios (
		   organization_id, created_by_user_id, program_id, target_population,
		   participation_rate, event_probability, relative_risk_reduction,
		   average_claim_cost_rub, cost_per_participant_rub, result_json
		 ) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10::jsonb)
		 RETURNING id::text, created_at`,
		organizationID, userID, programID, input.TargetPopulation,
		input.ParticipationRate.String(), input.EventProbability.String(),
		input.RelativeRiskReduction.String(), input.AverageClaimCost.String(),
		input.CostPerParticipant.String(), string(resultJSON),
	).Scan(&id, &createdAt)

	return id, createdAt, err
}

const scenarioColumns = `id::text, program_id::text, created_at, target_population,
	participation_rate::float8, result_json`

func scanScenario(row interface{ Scan(...any) error }) (CostScenarioSummary, error) {
	var item CostScenarioSummary
	err := row.Scan(
		&item.ID, &item.ProgramID, &item.CreatedAt, &item.TargetPopulation,
		&item.ParticipationRate, &item.ResultJSON,
	)

	return item, err
}

func (s *Store) ListCostScenarios(ctx context.Context, organizationID string) ([]CostScenarioSummary, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+scenarioColumns+` FROM cost_scenarios
		 WHERE organization_id = $1 ORDER BY created_at DESC LIMIT 100`,
		organizationID,
	)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	items := []CostScenarioSummary{}
	for rows.Next() {
		item, err := scanScenario(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (s *Store) GetCostScenario(ctx context.Context, organizationID, id string) (CostScenarioSummary, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT `+scenarioColumns+` FROM cost_scenarios WHERE organization_id = $1 AND id = $2`,
		organizationID, id,
	)
	item, err := scanScenario(row)
	if err != nil {
		return CostScenarioSummary{}, mapNotFound(err)
	}

	return item, nil
}
