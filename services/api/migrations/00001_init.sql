-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE organizations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL,
    slug text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE members (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    external_id text NOT NULL,
    member_type text NOT NULL CHECK (member_type IN ('EMPLOYEE', 'FAMILY')),
    employee_member_id uuid REFERENCES members(id) ON DELETE CASCADE,
    relation text NOT NULL CHECK (relation IN ('SELF', 'SPOUSE', 'CHILD', 'OTHER')),
    department text,
    sex text NOT NULL CHECK (sex IN ('MALE', 'FEMALE')),
    birth_date date NOT NULL,
    height_cm numeric(5, 2),
    weight_kg numeric(5, 2),
    waist_cm numeric(5, 2),
    coverage_started_at date NOT NULL,
    coverage_ended_at date,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT members_external_id_unique UNIQUE (organization_id, external_id),
    CONSTRAINT members_type_shape CHECK (
        (member_type = 'EMPLOYEE' AND employee_member_id IS NULL AND relation = 'SELF' AND department IS NOT NULL)
        OR (member_type = 'FAMILY' AND employee_member_id IS NOT NULL AND relation <> 'SELF')
    )
);

CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    member_id uuid REFERENCES members(id) ON DELETE SET NULL,
    email text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    role text NOT NULL CHECK (role IN ('EMPLOYEE', 'EMPLOYER', 'INSURER')),
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT users_employee_member CHECK (role <> 'EMPLOYEE' OR member_id IS NOT NULL)
);

CREATE TABLE surveys (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    member_id uuid NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    survey_type text NOT NULL CHECK (survey_type = 'FINDRISC'),
    status text NOT NULL CHECK (status IN ('DRAFT', 'COMPLETED')),
    physical_activity_30_min_daily boolean,
    vegetables_fruit_daily boolean,
    hypertension_medication boolean,
    previous_high_glucose boolean,
    family_history_diabetes text CHECK (family_history_diabetes IN ('NONE', 'SECOND_DEGREE', 'FIRST_DEGREE')),
    smoking boolean,
    completed_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE wearable_daily (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    member_id uuid NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    date date NOT NULL,
    steps integer NOT NULL CHECK (steps BETWEEN 0 AND 100000),
    sleep_minutes integer CHECK (sleep_minutes BETWEEN 0 AND 1440),
    resting_heart_rate integer CHECK (resting_heart_rate BETWEEN 25 AND 240),
    active_minutes integer CHECK (active_minutes BETWEEN 0 AND 1440),
    source text NOT NULL DEFAULT 'SYNTHETIC_WEARABLE',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT wearable_member_date_source_unique UNIQUE (member_id, date, source)
);

CREATE TABLE medical_observations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    member_id uuid NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    type text NOT NULL CHECK (type IN ('SYSTOLIC_BP', 'DIASTOLIC_BP', 'FASTING_GLUCOSE', 'TOTAL_CHOLESTEROL', 'WEIGHT', 'WAIST')),
    value_numeric numeric(12, 4) NOT NULL,
    unit text NOT NULL,
    observed_at timestamptz NOT NULL,
    source text NOT NULL CHECK (source IN ('SYNTHETIC_MEDICAL_RECORD', 'SYNTHETIC_LAB', 'SURVEY')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE risk_assessments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    member_id uuid NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    model text NOT NULL CHECK (model = 'FINDRISC'),
    model_version text NOT NULL,
    assessed_at timestamptz NOT NULL,
    status text NOT NULL CHECK (status IN ('CALCULATED', 'INSUFFICIENT_DATA', 'FAILED')),
    score integer,
    risk_level text CHECK (risk_level IN ('LOW', 'SLIGHTLY_ELEVATED', 'MODERATE', 'HIGH', 'VERY_HIGH')),
    data_completeness numeric(5, 4) NOT NULL CHECK (data_completeness BETWEEN 0 AND 1),
    input_snapshot jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT risk_assessments_calculated_shape CHECK (
        status <> 'CALCULATED' OR (score IS NOT NULL AND risk_level IS NOT NULL)
    )
);

CREATE TABLE risk_factors (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    risk_assessment_id uuid NOT NULL REFERENCES risk_assessments(id) ON DELETE CASCADE,
    factor_code text NOT NULL,
    label_ru text NOT NULL,
    value_json jsonb,
    points integer NOT NULL,
    modifiable boolean NOT NULL,
    sort_order integer NOT NULL,
    UNIQUE (risk_assessment_id, factor_code)
);

CREATE TABLE recommendations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    member_id uuid NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    risk_assessment_id uuid REFERENCES risk_assessments(id) ON DELETE CASCADE,
    code text NOT NULL,
    title_ru text NOT NULL,
    body_ru text NOT NULL,
    priority text NOT NULL CHECK (priority IN ('LOW', 'MEDIUM', 'HIGH')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE prevention_programs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name text NOT NULL,
    description text NOT NULL,
    target_risk_model text NOT NULL CHECK (target_risk_model = 'FINDRISC'),
    target_min_level text NOT NULL,
    default_cost_per_participant_rub numeric(14, 2) NOT NULL CHECK (default_cost_per_participant_rub >= 0),
    is_active boolean NOT NULL DEFAULT true
);

CREATE TABLE cost_scenarios (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    created_by_user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    program_id uuid REFERENCES prevention_programs(id) ON DELETE SET NULL,
    target_population integer NOT NULL CHECK (target_population > 0),
    participation_rate numeric(5, 4) NOT NULL CHECK (participation_rate BETWEEN 0 AND 1),
    event_probability numeric(5, 4) NOT NULL CHECK (event_probability BETWEEN 0 AND 1),
    relative_risk_reduction numeric(5, 4) NOT NULL CHECK (relative_risk_reduction BETWEEN 0 AND 1),
    average_claim_cost_rub numeric(14, 2) NOT NULL CHECK (average_claim_cost_rub >= 0),
    cost_per_participant_rub numeric(14, 2) NOT NULL CHECK (cost_per_participant_rub >= 0),
    result_json jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE audit_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid REFERENCES organizations(id) ON DELETE CASCADE,
    user_id uuid REFERENCES users(id) ON DELETE SET NULL,
    event_type text NOT NULL,
    metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX members_org_type_idx ON members (organization_id, member_type);
CREATE INDEX members_org_department_idx ON members (organization_id, department);
CREATE INDEX members_family_employee_idx ON members (employee_member_id);
CREATE INDEX surveys_member_completed_idx ON surveys (member_id, completed_at DESC);
CREATE INDEX wearable_member_date_idx ON wearable_daily (member_id, date DESC);
CREATE INDEX observations_member_type_date_idx ON medical_observations (member_id, type, observed_at DESC);
CREATE INDEX risk_assessments_member_model_date_idx ON risk_assessments (member_id, model, assessed_at DESC);
CREATE INDEX risk_assessments_model_level_date_idx ON risk_assessments (model, risk_level, assessed_at);
CREATE INDEX risk_factors_assessment_idx ON risk_factors (risk_assessment_id);
CREATE INDEX recommendations_member_created_idx ON recommendations (member_id, created_at DESC);
CREATE INDEX cost_scenarios_org_created_idx ON cost_scenarios (organization_id, created_at DESC);
CREATE INDEX audit_events_org_created_idx ON audit_events (organization_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS audit_events;
DROP TABLE IF EXISTS cost_scenarios;
DROP TABLE IF EXISTS prevention_programs;
DROP TABLE IF EXISTS recommendations;
DROP TABLE IF EXISTS risk_factors;
DROP TABLE IF EXISTS risk_assessments;
DROP TABLE IF EXISTS medical_observations;
DROP TABLE IF EXISTS wearable_daily;
DROP TABLE IF EXISTS surveys;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS members;
DROP TABLE IF EXISTS organizations;
