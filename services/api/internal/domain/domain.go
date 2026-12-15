package domain

import (
	"encoding/json"
	"time"
)

type Role string

const (
	RoleEmployee Role = "EMPLOYEE"
	RoleEmployer Role = "EMPLOYER"
	RoleInsurer  Role = "INSURER"
)

type User struct {
	ID             string
	OrganizationID string
	MemberID       *string
	Email          string
	PasswordHash   string
	Role           Role
	IsActive       bool
}

type Organization struct {
	ID   string
	Name string
	Slug string
}

type Member struct {
	ID               string
	OrganizationID   string
	ExternalID       string
	MemberType       string
	EmployeeMemberID *string
	Relation         string
	Department       *string
	Sex              string
	BirthDate        time.Time
	HeightCm         *float64
	WeightKg         *float64
	WaistCm          *float64
	CoverageStart    time.Time
	CoverageEnd      *time.Time
	CreatedAt        time.Time
}

type Survey struct {
	ID                     string
	MemberID               string
	SurveyType             string
	Status                 string
	PhysicalActivity30Min  *bool
	VegetablesFruitDaily   *bool
	HypertensionMedication *bool
	PreviousHighGlucose    *bool
	FamilyHistoryDiabetes  *string
	Smoking                *bool
	CompletedAt            *time.Time
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

type RiskAssessment struct {
	ID               string
	MemberID         string
	Model            string
	ModelVersion     string
	AssessedAt       time.Time
	Status           string
	Score            *int
	RiskLevel        *string
	DataCompleteness float64
	InputSnapshot    json.RawMessage
	CreatedAt        time.Time
}

type RiskFactor struct {
	Code       string
	LabelRU    string
	ValueJSON  json.RawMessage
	Points     int
	Modifiable bool
	SortOrder  int
}

type Recommendation struct {
	ID               string
	MemberID         string
	RiskAssessmentID *string
	Code             string
	TitleRU          string
	BodyRU           string
	Priority         string
	CreatedAt        time.Time
}

type PreventionProgram struct {
	ID                          string
	Name                        string
	Description                 string
	TargetRiskModel             string
	TargetMinLevel              string
	DefaultCostPerParticipant   float64
	DefaultCostPerParticipantSt string
	IsActive                    bool
}

type CostScenario struct {
	ID                    string
	ProgramID             *string
	TargetPopulation      int
	ParticipationRate     float64
	EventProbability      float64
	RelativeRiskReduction float64
	AverageClaimCost      float64
	CostPerParticipant    float64
	ResultJSON            json.RawMessage
	CreatedAt             time.Time
}
