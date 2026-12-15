import type { IconName } from "@/components/icons";
import type { Role } from "@/lib/types";

import chartsConfig from "@/config/charts.json";
import cohortFiltersConfig from "@/config/cohort-filters.json";
import demoLoginConfig from "@/config/demo-login.json";
import modelingConfig from "@/config/employer-modeling.json";
import qualityConfig from "@/config/employer-quality.json";
import trendsConfig from "@/config/employer-trends.json";
import navigationConfig from "@/config/navigation.json";
import observationsConfig from "@/config/observations.json";
import prioritiesConfig from "@/config/priorities.json";
import riskLevelsConfig from "@/config/risk-levels.json";
import rolesConfig from "@/config/roles.json";
import scenarioFormConfig from "@/config/scenario-form.json";
import surveyConfig from "@/config/survey.json";
import syntheticDataConfig from "@/config/synthetic-data.json";

export interface RiskLevel {
  code: string;
  label: string;
  color: string;
  tone: string;
}

export interface NavItem {
  href: string;
  label: string;
  icon: IconName;
}

export interface Option {
  value: string;
  label: string;
}

export type SurveyQuestionKey =
  | "physical_activity_30_min_daily"
  | "vegetables_fruit_daily"
  | "hypertension_medication"
  | "previous_high_glucose"
  | "smoking";

export interface SurveyQuestion {
  key: SurveyQuestionKey;
  label: string;
  text: string;
}

export type QualitySourceKey =
  | "completed_surveys"
  | "calculated_findrisc"
  | "wearable_30d"
  | "recent_bp"
  | "recent_glucose";

export interface QualitySource {
  key: QualitySourceKey;
  label: string;
  shortLabel: string;
  hint: string;
}

export type ScenarioFieldKey =
  | "population"
  | "participation"
  | "eventProbability"
  | "relativeReduction"
  | "averageClaim"
  | "costPerParticipant";

export interface ScenarioField {
  key: ScenarioFieldKey;
  id: string;
  label: string;
  inputMode: "numeric" | "decimal";
  default: string;
}

export const RISK_LEVELS = riskLevelsConfig.levels as RiskLevel[];
export const FINDRISC_MAX_SCORE: number = riskLevelsConfig.maxScore;
export const NAV_BY_ROLE = navigationConfig as Record<Role, NavItem[]>;
export const ROLES = rolesConfig as Record<Role, { label: string; home: string }>;
export const SURVEY_QUESTIONS = surveyConfig.questions as SurveyQuestion[];
export const FAMILY_HISTORY_LABEL: string = surveyConfig.familyHistory.label;
export const FAMILY_HISTORY_OPTIONS = surveyConfig.familyHistory.options as Option[];
export const OBSERVATION_LABELS = observationsConfig as Record<
  string,
  { label: string; unit: string }
>;
export const QUALITY_SOURCES = qualityConfig.sources as QualitySource[];
export const AGE_GROUPS = cohortFiltersConfig.ageGroups as Option[];
export const SEX_OPTIONS = cohortFiltersConfig.sexes as Option[];
export const PRIORITIES = prioritiesConfig as Record<
  string,
  { label: string }
>;
export const SCENARIO_FIELDS = scenarioFormConfig.fields as ScenarioField[];
export const DEMO_ROLES = demoLoginConfig.roles as Array<{
  role: Role;
  email: string;
}>;

export interface TrendPeriod {
  months: number;
  label: string;
}

export interface ModelingPreset {
  label: string;
  coverage: number;
  reduction: number;
  horizon: number;
}

export interface ModelingConfig {
  defaults: { coverage: number; reduction: number; horizon: number };
  horizons: number[];
  limits: {
    coverage: { min: number; max: number; step: number };
    reduction: { min: number; max: number; step: number };
  };
  presets: ModelingPreset[];
}

export const CHARTS = chartsConfig as {
  height: number;
  margin: { top: number; right: number; bottom: number; left: number };
  grid: { strokeDasharray: string; stroke: string };
  tick: { fontSize: number; fill: string };
  tooltip: {
    borderRadius: number;
    border: string;
    fontSize: number;
    labelStyle: { color: string; fontWeight: number };
    itemStyle: { paddingBottom: number };
  };
  legend: { fontSize: number; iconSize: number };
  riskBar: {
    radius: [number, number, number, number];
    fallbackColor: string;
    barSize: number;
  };
  distribution: {
    height: number;
    labelWidth: number;
    margin: { top: number; right: number; bottom: number; left: number };
    tickCount: number;
  };
  highRiskLine: {
    name: string;
    stroke: string;
    strokeWidth: number;
    dotRadius: number;
  };
  completenessLine: {
    name: string;
    stroke: string;
    strokeWidth: number;
    strokeDasharray: string;
  };
  trend: {
    riskTickCount: number;
    completenessDomain: [number, number];
    completenessTicks: number[];
  };
  scenario: {
    moderateName: string;
    moderateStroke: string;
    tickCount: number;
    dotRadius: number;
  };
  stepsArea: {
    stroke: string;
    strokeWidth: number;
    fillColor: string;
    fillTopOpacity: number;
    fillBottomOpacity: number;
    averageStroke: string;
    averageStrokeDasharray: string;
  };
  stepsMinTickGap: number;
};

export const TRENDS_CONFIG = trendsConfig as {
  defaultPeriod: number;
  periods: TrendPeriod[];
};

export const MODELING_CONFIG = modelingConfig as ModelingConfig;

export interface SyntheticRoleConfig {
  description: string;
  action: string;
  pending: string;
  fieldLabel?: string;
  options?: number[];
  default?: number;
}

export const SYNTHETIC_DATA_CONFIG = syntheticDataConfig as {
  title: string;
  roles: Record<Role, SyntheticRoleConfig>;
};

const DEFAULT_RISK_TONE = "bg-slate-100 text-slate-700 ring-slate-200";

export function riskLevelLabel(level: string): string {
  return RISK_LEVELS.find((item) => item.code === level)?.label ?? level;
}

export function riskLevelTone(level: string | null | undefined): string {
  return (
    RISK_LEVELS.find((item) => item.code === level)?.tone ?? DEFAULT_RISK_TONE
  );
}

export function roleLabel(role: Role): string {
  return ROLES[role].label;
}

export function roleHome(role: Role): string {
  return ROLES[role].home;
}

export function priorityLabel(priority: string): string {
  return PRIORITIES[priority]?.label ?? PRIORITIES.LOW.label;
}
