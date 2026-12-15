package importer

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wellora/wellora/services/api/internal/auth"
	"github.com/wellora/wellora/services/api/internal/risks"
	"github.com/wellora/wellora/services/api/internal/store"
)

type FileReport struct {
	Created  int `json:"created"`
	Updated  int `json:"updated"`
	Rejected int `json:"rejected"`
}

type Report struct {
	Organizations   FileReport `json:"organizations"`
	Members         FileReport `json:"members"`
	Surveys         FileReport `json:"surveys"`
	WearableDaily   FileReport `json:"wearable_daily"`
	Observations    FileReport `json:"medical_observations"`
	DemoUsers       string     `json:"demo_users"`
	Programs        string     `json:"programs"`
	RisksCalculated int        `json:"risks_calculated"`
	RisksIncomplete int        `json:"risks_incomplete"`
	RisksSkipped    int        `json:"risks_skipped"`
	RisksFailed     int        `json:"risks_failed"`
	OrganizationID  string     `json:"organization_id"`
	Organization    string     `json:"organization_name"`
}

type Options struct {
	Directory    string
	DatabaseURL  string
	DemoPassword string
	Calculate    bool
}

func Run(ctx context.Context, options Options) (Report, error) {
	pool, err := pgxpool.New(ctx, options.DatabaseURL)
	if err != nil {
		return Report{}, errors.New("invalid database configuration")
	}

	defer pool.Close()

	repo := store.New(pool)
	dir := options.Directory
	report := Report{DemoUsers: "skipped", Programs: "skipped"}

	organizations, rejected, err := readOrganizations(filepath.Join(dir, "organizations.csv"))
	if err != nil {
		return report, err
	}

	report.Organizations.Rejected = rejected
	created, updated, err := repo.UpsertOrganizations(ctx, organizations)
	if err != nil {
		return report, err
	}

	report.Organizations.Created = created
	report.Organizations.Updated = updated
	if len(organizations) == 0 {
		return report, errors.New("organizations.csv is empty")
	}

	organizationID := organizations[0].ID
	report.OrganizationID = organizationID

	report.Organization = organizations[0].Name

	members, rejected, err := readMembers(filepath.Join(dir, "members.csv"))
	if err != nil {
		return report, err
	}

	report.Members.Rejected = rejected
	created, updated, err = repo.UpsertMembers(ctx, members)
	if err != nil {
		return report, fmt.Errorf("import members: %w", err)
	}

	report.Members.Created = created
	report.Members.Updated = updated

	surveys, rejected, err := readSurveys(filepath.Join(dir, "surveys.csv"))
	if err != nil {
		return report, err
	}

	report.Surveys.Rejected = rejected
	created, updated, err = repo.UpsertSurveys(ctx, surveys)
	if err != nil {
		return report, fmt.Errorf("import surveys: %w", err)
	}

	report.Surveys.Created = created
	report.Surveys.Updated = updated

	wearables, rejected, err := readWearables(filepath.Join(dir, "wearable_daily.csv"))
	if err != nil {
		return report, err
	}

	report.WearableDaily.Rejected = rejected
	created, updated, err = repo.UpsertWearables(ctx, wearables)
	if err != nil {
		return report, fmt.Errorf("import wearables: %w", err)
	}

	report.WearableDaily.Created = created
	report.WearableDaily.Updated = updated

	observations, rejected, err := readObservations(filepath.Join(dir, "medical_observations.csv"))
	if err != nil {
		return report, err
	}

	report.Observations.Rejected = rejected
	created, updated, err = repo.UpsertObservations(ctx, observations)
	if err != nil {
		return report, fmt.Errorf("import observations: %w", err)
	}

	report.Observations.Created = created
	report.Observations.Updated = updated

	passwordHash, err := auth.HashPassword(options.DemoPassword)
	if err != nil {
		return report, err
	}

	employee, err := repo.GetMemberByExternalID(ctx, organizationID, "EMP-000001")
	if err != nil {
		return report, fmt.Errorf("locate demo employee: %w", err)
	}
	if err := repo.EnsureDemoUser(ctx, organizationID, &employee.ID, passwordHash, "EMPLOYEE"); err != nil {
		return report, err
	}
	if err := repo.EnsureDemoUser(ctx, organizationID, nil, passwordHash, "EMPLOYER"); err != nil {
		return report, err
	}
	if err := repo.EnsureDemoUser(ctx, organizationID, nil, passwordHash, "INSURER"); err != nil {
		return report, err
	}
	report.DemoUsers = "ready"

	if err := repo.EnsurePrograms(ctx, organizationID); err != nil {
		return report, err
	}
	report.Programs = "ready"

	if !options.Calculate {
		return report, nil
	}

	refs, err := repo.ListCompletedSurveyRefs(ctx, organizationID)
	if err != nil {
		return report, err
	}

	service := risks.New(repo)
	for _, ref := range refs {
		if ref.Assessed {
			report.RisksSkipped++
			continue
		}
		result, err := service.CalculateSurvey(ctx, organizationID, ref.MemberID, ref.SurveyID, ref.CompletedAt)
		if err != nil {
			if ctx.Err() != nil {
				return report, ctx.Err()
			}
			report.RisksFailed++
		} else if result.Assessment.Status == "CALCULATED" {
			report.RisksCalculated++
		} else {
			report.RisksIncomplete++
		}
	}

	if report.RisksFailed > 0 {
		return report, fmt.Errorf("failed to calculate %d assessments", report.RisksFailed)
	}

	return report, nil
}

func readCSV(path string, required []string) ([]map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", filepath.Base(path), err)
	}

	defer file.Close()

	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read header %s: %w", filepath.Base(path), err)
	}

	indexes := map[string]int{}
	for index, name := range header {
		name = strings.TrimSpace(name)
		if _, exists := indexes[name]; exists {
			return nil, fmt.Errorf("%s: duplicate column %q", filepath.Base(path), name)
		}
		indexes[name] = index
	}

	for _, name := range required {
		if _, ok := indexes[name]; !ok {
			return nil, fmt.Errorf("%s is missing required column %q", filepath.Base(path), name)
		}
	}

	rows := []map[string]string{}
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", filepath.Base(path), err)
		}
		row := make(map[string]string, len(indexes))
		for name, index := range indexes {
			row[name] = strings.TrimSpace(record[index])
		}
		rows = append(rows, row)
	}

	return rows, nil
}

func stringPtr(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

func floatPtr(value string) (*float64, error) {
	if value == "" {
		return nil, nil
	}

	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return nil, err
	}
	if math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return nil, errors.New("measurement must be finite")
	}

	return &parsed, nil
}

func boolPtr(value string) (*bool, error) {
	if value == "" {
		return nil, nil
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}

func intPtr(value string) (*int, error) {
	if value == "" {
		return nil, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}

func readOrganizations(path string) ([]store.OrganizationUpsert, int, error) {
	rows, err := readCSV(path, []string{"id", "name", "slug", "created_at"})
	if err != nil {
		return nil, 0, err
	}

	items := []store.OrganizationUpsert{}
	rejected := 0
	for _, row := range rows {
		if row["id"] == "" || row["name"] == "" || row["slug"] == "" {
			rejected++
			continue
		}
		items = append(items, store.OrganizationUpsert{ID: row["id"], Name: row["name"], Slug: row["slug"], CreatedAt: row["created_at"]})
	}

	return items, rejected, nil
}

func readMembers(path string) ([]store.MemberUpsert, int, error) {
	rows, err := readCSV(path, []string{"id", "organization_id", "external_id", "member_type", "relation", "sex", "birth_date",
		"height_cm", "weight_kg", "waist_cm", "coverage_started_at", "created_at"})
	if err != nil {
		return nil, 0, err
	}

	items := []store.MemberUpsert{}
	rejected := 0
	for _, row := range rows {
		height, errHeight := floatPtr(row["height_cm"])
		weight, errWeight := floatPtr(row["weight_kg"])
		waist, errWaist := floatPtr(row["waist_cm"])
		if row["id"] == "" || row["organization_id"] == "" || row["external_id"] == "" || row["member_type"] == "" ||
			errHeight != nil || errWeight != nil || errWaist != nil {
			rejected++
			continue
		}
		items = append(items, store.MemberUpsert{
			ID:               row["id"],
			OrganizationID:   row["organization_id"],
			ExternalID:       row["external_id"],
			MemberType:       row["member_type"],
			EmployeeMemberID: stringPtr(row["employee_member_id"]),
			Relation:         row["relation"],
			Department:       stringPtr(row["department"]),
			Sex:              row["sex"],
			BirthDate:        row["birth_date"],
			HeightCm:         height,
			WeightKg:         weight,
			WaistCm:          waist,
			CoverageStart:    row["coverage_started_at"],
			CoverageEnd:      stringPtr(row["coverage_ended_at"]),
			CreatedAt:        row["created_at"],
		})
	}

	return items, rejected, nil
}

func readSurveys(path string) ([]store.SurveyUpsert, int, error) {
	rows, err := readCSV(path, []string{"id", "member_id", "survey_type", "status", "created_at", "updated_at", "completed_at",
		"physical_activity_30_min_daily", "vegetables_fruit_daily", "hypertension_medication", "previous_high_glucose", "family_history_diabetes"})
	if err != nil {
		return nil, 0, err
	}

	items := []store.SurveyUpsert{}
	rejected := 0
	for _, row := range rows {
		activity, errActivity := boolPtr(row["physical_activity_30_min_daily"])
		vegetables, errVegetables := boolPtr(row["vegetables_fruit_daily"])
		hypertension, errHypertension := boolPtr(row["hypertension_medication"])
		glucose, errGlucose := boolPtr(row["previous_high_glucose"])
		smoking, errSmoking := boolPtr(row["smoking"])
		if row["id"] == "" || row["member_id"] == "" || errActivity != nil || errVegetables != nil ||
			errHypertension != nil || errGlucose != nil || errSmoking != nil {
			rejected++
			continue
		}
		items = append(items, store.SurveyUpsert{
			ID:                     row["id"],
			MemberID:               row["member_id"],
			SurveyType:             row["survey_type"],
			Status:                 row["status"],
			PhysicalActivity30Min:  activity,
			VegetablesFruitDaily:   vegetables,
			HypertensionMedication: hypertension,
			PreviousHighGlucose:    glucose,
			FamilyHistoryDiabetes:  stringPtr(row["family_history_diabetes"]),
			Smoking:                smoking,
			CompletedAt:            stringPtr(row["completed_at"]),
			CreatedAt:              row["created_at"],
			UpdatedAt:              row["updated_at"],
		})
	}

	return items, rejected, nil
}

func readWearables(path string) ([]store.WearableUpsert, int, error) {
	rows, err := readCSV(path, []string{"id", "member_id", "date", "steps", "source", "created_at"})
	if err != nil {
		return nil, 0, err
	}

	items := make([]store.WearableUpsert, 0, len(rows))
	rejected := 0
	for _, row := range rows {
		steps, errSteps := intPtr(row["steps"])
		sleep, errSleep := intPtr(row["sleep_minutes"])
		heart, errHeart := intPtr(row["resting_heart_rate"])
		active, errActive := intPtr(row["active_minutes"])
		if row["id"] == "" || row["member_id"] == "" || steps == nil || errSteps != nil || errSleep != nil || errHeart != nil || errActive != nil {
			rejected++
			continue
		}
		items = append(items, store.WearableUpsert{
			ID:               row["id"],
			MemberID:         row["member_id"],
			Date:             row["date"],
			Steps:            *steps,
			SleepMinutes:     sleep,
			RestingHeartRate: heart,
			ActiveMinutes:    active,
			Source:           row["source"],
			CreatedAt:        row["created_at"],
		})
	}

	return items, rejected, nil
}

func readObservations(path string) ([]store.ObservationUpsert, int, error) {
	rows, err := readCSV(path, []string{"id", "member_id", "type", "value_numeric", "unit", "observed_at", "source", "created_at"})
	if err != nil {
		return nil, 0, err
	}

	items := []store.ObservationUpsert{}
	rejected := 0
	for _, row := range rows {
		value, errValue := floatPtr(row["value_numeric"])
		if row["id"] == "" || row["member_id"] == "" || value == nil || errValue != nil {
			rejected++
			continue
		}
		items = append(items, store.ObservationUpsert{
			ID:         row["id"],
			MemberID:   row["member_id"],
			Type:       row["type"],
			Value:      *value,
			Unit:       row["unit"],
			ObservedAt: row["observed_at"],
			Source:     row["source"],
			CreatedAt:  row["created_at"],
		})
	}

	return items, rejected, nil
}
