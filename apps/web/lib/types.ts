import type { components, operations } from "./api-types";

type Schemas = components["schemas"];

export type Meta = Schemas["Meta"];
export type ApiErrorResponse = Schemas["Error"];
export type Role = Schemas["Role"];
export type Me = Schemas["Me"];
export type Member = Schemas["Member"];
export type ProfileUpdate = Schemas["ProfileUpdate"];
export type FamilyResponse = Schemas["FamilyResponse"];
export type FamilyHistory = NonNullable<
  Schemas["Survey"]["family_history_diabetes"]
>;
export type SurveyInput = Schemas["SurveyInput"];
export type SurveyResponse = Schemas["SurveyResponse"];
export type SurveyWriteResponse = Schemas["SurveyWriteResponse"];
export type Risk = Schemas["Risk"];
export type RiskHistoryResponse = Schemas["RiskHistoryResponse"];
export type RecommendationsResponse = Schemas["RecommendationsResponse"];
export type EmployeeSyntheticResponse = Schemas["EmployeeSyntheticResponse"];
export type EmployerSyntheticResponse = Schemas["EmployerSyntheticResponse"];
export type InsurerSyntheticResponse = Schemas["InsurerSyntheticResponse"];
export type WearableDay = Schemas["WearableDay"];
export type WearableResponse = Schemas["WearableResponse"];
export type ObservationsResponse = Schemas["ObservationsResponse"];
export type Overview = Schemas["Overview"];
export type Suppressed = Schemas["Suppression"];
export type RiskLevelItem = Schemas["RiskLevelItem"];
export type Distribution = Schemas["Distribution"];
export type RiskFactors = Schemas["RiskFactors"];
export type Cohorts = Schemas["Cohorts"];
export type TrendItem = Schemas["TrendItem"];
export type Trends = Schemas["Trends"];
export type SimulationInput = Schemas["SimulationInput"];
export type Simulation = Schemas["Simulation"];
export type SimulationPoint = Schemas["SimulationPoint"];
export type SimulationLevel = Schemas["SimulationLevel"];
export type Program = Schemas["Program"];
export type ProgramsResponse = Schemas["ProgramsResponse"];
export type ScenarioInput = Schemas["ScenarioInput"];
export type ScenarioResult = Schemas["ScenarioResult"];
export type SavedScenario = Schemas["SavedScenario"];
export type ScenarioListResponse = Schemas["ScenarioListResponse"];

export type CohortFilters = NonNullable<
  operations["getCohorts"]["parameters"]["query"]
>;
export type TrendFilters = NonNullable<
  operations["getTrends"]["parameters"]["query"]
>;
