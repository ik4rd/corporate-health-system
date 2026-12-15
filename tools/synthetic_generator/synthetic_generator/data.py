from __future__ import annotations

import random
import uuid
from dataclasses import dataclass
from datetime import UTC, date, datetime, time, timedelta
from typing import Any

NAMESPACE = uuid.UUID("6d2f3f2e-5a6c-4d4a-9b1e-8a7f4c2d9e10")
ORGANIZATION_ID = str(uuid.uuid5(NAMESPACE, "organization:severteh"))
MAX_SURVEY_LOOKBACK_DAYS = 300
DEPARTMENTS = [
    ("ИТ", 0.22),
    ("Продажи", 0.22),
    ("Финансы", 0.12),
    ("Маркетинг", 0.12),
    ("Операционный блок", 0.22),
    ("Администрация", 0.10),
]


@dataclass(frozen=True)
class GenerationConfig:
    seed: int = 20260917
    employees: int = 1000
    family_members: int = 620
    days: int = 90
    as_of: str = "2026-09-17"
    organization_name: str = "ООО «Север Тех»"
    organization_slug: str = "sever-teh"


@dataclass
class Dataset:
    organizations: list[dict[str, Any]]
    members: list[dict[str, Any]]
    surveys: list[dict[str, Any]]
    wearable_daily: list[dict[str, Any]]
    medical_observations: list[dict[str, Any]]


def clamp(value: float, low: float, high: float) -> float:
    return max(low, min(high, value))


def uuid_for(*parts: str | int) -> str:
    key = ":".join(str(part) for part in parts)

    return str(uuid.uuid5(NAMESPACE, key))


def timestamp(day: date, hour: int = 12, minute: int = 0) -> str:
    return datetime.combine(day, time(hour, minute), tzinfo=UTC).isoformat()


def age_on(birth_date: date, on_date: date) -> int:
    return (
        on_date.year - birth_date.year - ((on_date.month, on_date.day) < (birth_date.month, birth_date.day))
    )


def birth_for_age(age: int, on_date: date, month: int, day: int) -> date:
    year = on_date.year - age - ((on_date.month, on_date.day) < (month, day))

    return date(year, month, day)


def weighted(rng: random.Random, options: list[tuple[str, float]]) -> str:
    names = [name for name, _ in options]
    weights = [weight for _, weight in options]

    return rng.choices(names, weights=weights, k=1)[0]


def arm_waist(sex: str, bmi: float) -> float:
    if sex == "MALE":
        return 58.0 + bmi * 1.5

    return 53.0 + bmi * 1.42


def anthropometrics(sex: str, age: int, bmi: float, rng: random.Random) -> tuple[str, str, str]:
    if age < 18:
        height = clamp(rng.gauss(100.0 + age * 4.4, 6.0), 65.0, 190.0)
        weight = clamp(rng.gauss(18.0 + age * 3.0, 5.0), 8.0, 90.0)
        return f"{height:.2f}", f"{weight:.2f}", ""
    if sex == "MALE":
        height = clamp(rng.gauss(176.0, 7.0), 155.0, 205.0)
    else:
        height = clamp(rng.gauss(164.0, 6.0), 145.0, 190.0)

    weight = clamp(bmi * (height / 100.0) ** 2, 42.0, 180.0)
    waist = clamp(arm_waist(sex, weight / (height / 100.0) ** 2) + rng.gauss(0, 4), 55.0, 150.0)

    return f"{height:.2f}", f"{weight:.2f}", f"{waist:.2f}"


def member_row(
    *,
    member_id: str,
    external_id: str,
    member_type: str,
    employee_member_id: str | None,
    relation: str,
    department: str | None,
    sex: str,
    birth_date: date,
    height_cm: str,
    weight_kg: str,
    waist_cm: str,
    coverage_started_at: date,
    coverage_ended_at: date | None,
    created_at: str,
) -> dict[str, Any]:
    return {
        "id": member_id,
        "organization_id": ORGANIZATION_ID,
        "external_id": external_id,
        "member_type": member_type,
        "employee_member_id": employee_member_id,
        "relation": relation,
        "department": department,
        "sex": sex,
        "birth_date": birth_date.isoformat(),
        "height_cm": height_cm,
        "weight_kg": weight_kg,
        "waist_cm": waist_cm,
        "coverage_started_at": coverage_started_at.isoformat(),
        "coverage_ended_at": coverage_ended_at.isoformat() if coverage_ended_at else "",
        "created_at": created_at,
    }


def health_latents(age: int, bmi: float, rng: random.Random) -> dict[str, float | bool]:
    systolic = 108 + age * 0.42 + max(0.0, bmi - 24) * 0.95 + rng.gauss(0, 7)
    diastolic = 68 + age * 0.22 + max(0.0, bmi - 24) * 0.45 + rng.gauss(0, 5)
    glucose = 4.45 + max(0.0, bmi - 24) * 0.055 + max(0, age - 35) * 0.012 + rng.gauss(0, 0.35)
    cholesterol = 4.15 + age * 0.014 + max(0.0, bmi - 24) * 0.035 + rng.gauss(0, 0.45)
    active = rng.random() < clamp(0.58 - (bmi - 25) * 0.02 - (age - 40) * 0.002, 0.15, 0.85)

    return {
        "systolic": clamp(systolic, 85, 210),
        "diastolic": clamp(diastolic, 50, 130),
        "glucose": clamp(glucose, 3.0, 15.0),
        "cholesterol": clamp(cholesterol, 2.5, 10.0),
        "active": active,
    }


def build_employees(
    count: int, rng: random.Random, as_of: date, dataset_start: date
) -> tuple[list[dict[str, Any]], dict[str, dict[str, Any]]]:
    employees: list[dict[str, Any]] = []
    latents: dict[str, dict[str, Any]] = {}

    for index in range(1, count + 1):
        member_id = uuid_for("member", "employee", index)
        external_id = f"EMP-{index:06d}"
        department = weighted(rng, DEPARTMENTS)
        sex = "MALE" if rng.random() < 0.52 else "FEMALE"
        age = int(clamp(round(rng.gauss(39, 10)), 18, 67))
        bmi = clamp(rng.gauss(26.6, 4.2) + (age - 40) * 0.04 + (0.5 if sex == "MALE" else 0), 17.5, 45.0)
        height, weight, waist = anthropometrics(sex, age, bmi, rng)
        birth = birth_for_age(age, as_of, rng.randint(1, 12), rng.randint(1, 28))
        measured_bmi = float(weight) / (float(height) / 100) ** 2
        latents_for_member = health_latents(age, measured_bmi, rng)
        missing = rng.random() < 0.07

        if index == 1:
            sex = "MALE"
            age = 47
            department = "ИТ"
            birth = birth_for_age(age, as_of, 8, 17)
            height = "178.00"
            weight = "98.86"
            waist = "104.00"
            missing = False
            measured_bmi = float(weight) / (float(height) / 100) ** 2
            latents_for_member = {
                "systolic": 146.0,
                "diastolic": 92.0,
                "glucose": 5.6,
                "cholesterol": 5.4,
                "active": False,
            }
        if missing:
            height = ""
            weight = ""
            waist = ""

        coverage_start = max(dataset_start, birth)
        row = member_row(
            member_id=member_id,
            external_id=external_id,
            member_type="EMPLOYEE",
            employee_member_id=None,
            relation="SELF",
            department=department,
            sex=sex,
            birth_date=birth,
            height_cm=height,
            weight_kg=weight,
            waist_cm=waist,
            coverage_started_at=coverage_start,
            coverage_ended_at=None,
            created_at=timestamp(coverage_start, 9),
        )
        employees.append(row)
        latents[member_id] = {
            "age": age,
            "bmi": None if missing else measured_bmi,
            **latents_for_member,
        }

    return employees, latents


def build_family(
    count: int,
    rng: random.Random,
    employees: list[dict[str, Any]],
    as_of: date,
    dataset_start: date,
) -> tuple[list[dict[str, Any]], dict[str, dict[str, Any]]]:
    family: list[dict[str, Any]] = []
    latents: dict[str, dict[str, Any]] = {}

    for index in range(1, count + 1):
        employee = employees[rng.randrange(len(employees))]
        employee_birth = date.fromisoformat(employee["birth_date"])

        relation = weighted(rng, [("SPOUSE", 0.46), ("CHILD", 0.44), ("OTHER", 0.10)])
        if relation == "CHILD":
            age = int(clamp(round(rng.gauss(12, 6)), 0, 25))
        elif relation == "SPOUSE":
            employee_age = age_on(employee_birth, as_of)
            age = int(clamp(round(employee_age + rng.gauss(0, 5)), 18, 75))
        else:
            age = int(clamp(round(rng.gauss(45, 15)), 18, 75))

        birth = birth_for_age(age, as_of, rng.randint(1, 12), rng.randint(1, 28))
        if relation == "CHILD":
            birth = max(birth, employee_birth.replace(year=employee_birth.year + 18))
            age = age_on(birth, as_of)

        sex = "MALE" if rng.random() < 0.5 else "FEMALE"
        bmi = clamp(rng.gauss(24.8 if age < 18 else 26.2, 4.0) + (age - 40) * 0.03, 16.0, 42.0)
        height, weight, waist = anthropometrics(sex, age, bmi, rng)

        missing = rng.random() < 0.10
        if missing:
            height = ""
            weight = ""
            waist = ""

        coverage_start = max(dataset_start, birth)
        member_id = uuid_for("member", "family", index)
        row = member_row(
            member_id=member_id,
            external_id=f"FAM-{index:06d}",
            member_type="FAMILY",
            employee_member_id=employee["id"],
            relation=relation,
            department=None,
            sex=sex,
            birth_date=birth,
            height_cm=height,
            weight_kg=weight,
            waist_cm=waist,
            coverage_started_at=coverage_start,
            coverage_ended_at=None,
            created_at=timestamp(coverage_start, 9, 5),
        )
        family.append(row)
        latents[member_id] = {
            "age": age,
            "bmi": float(weight) / (float(height) / 100) ** 2 if weight and height else None,
            **health_latents(age, bmi, rng),
        }

    return family, latents


def survey_habits(age: int, latent: dict[str, Any], rng: random.Random) -> dict[str, bool]:
    bmi = latent["bmi"] or 26.0
    p_active = clamp(0.60 - max(0.0, bmi - 25) * 0.02 - max(0, age - 40) * 0.002, 0.18, 0.85)
    p_vegetables = clamp(0.55 - max(0.0, bmi - 25) * 0.012 - max(0, age - 45) * 0.0015, 0.25, 0.85)

    return {
        "physical_activity_30_min_daily": rng.random() < p_active,
        "vegetables_fruit_daily": rng.random() < p_vegetables,
    }


def survey_values(age: int, latent: dict[str, Any], rng: random.Random) -> dict[str, Any]:
    family_roll = rng.random()
    if family_roll < 0.18:
        family_history = "FIRST_DEGREE"
    elif family_roll < 0.30:
        family_history = "SECOND_DEGREE"
    else:
        family_history = "NONE"

    hypertension = latent["systolic"] >= 140 and rng.random() < 0.65
    previous_high = latent["glucose"] >= 6.1 and rng.random() < 0.65

    return {
        **survey_habits(age, latent, rng),
        "hypertension_medication": hypertension,
        "previous_high_glucose": previous_high,
        "family_history_diabetes": family_history,
        "smoking": rng.random() < 0.18,
    }


def build_surveys(
    as_of: date,
    rng: random.Random,
    members: list[dict[str, Any]],
    latents: dict[str, dict[str, Any]],
) -> list[dict[str, Any]]:
    surveys: list[dict[str, Any]] = []

    for member in members:
        latent = latents[member["id"]]

        age = latent["age"]
        if age < 18:
            continue

        birth = date.fromisoformat(member["birth_date"])
        adult_since = birth.replace(year=birth.year + 18)
        eligible_from = max(date.fromisoformat(member["coverage_started_at"]), adult_since)

        eligible_days = (as_of - eligible_from).days
        if eligible_days < 1:
            continue

        member_type = member["member_type"]
        completion_probability = 0.76 if member_type == "EMPLOYEE" else 0.55

        is_demo_employee = member["external_id"] == "EMP-000001"
        if not is_demo_employee and rng.random() >= completion_probability:
            continue

        slots = 1
        if not is_demo_employee and eligible_days >= 140 and rng.random() < 0.15:
            slots = 2

        values = survey_values(age, latent, rng)
        if is_demo_employee:
            values = {
                "physical_activity_30_min_daily": False,
                "vegetables_fruit_daily": False,
                "hypertension_medication": True,
                "previous_high_glucose": False,
                "family_history_diabetes": "FIRST_DEGREE",
                "smoking": False,
            }

        for slot in range(slots):
            min_days, max_days = (1, 100) if slot == 0 else (140, MAX_SURVEY_LOOKBACK_DAYS)
            completed_day = as_of - timedelta(days=rng.randint(min_days, min(max_days, eligible_days)))

            row_values = dict(values)
            if slot == 1 and rng.random() < 0.5:
                row_values.update(survey_habits(age, latent, rng))

            if not is_demo_employee:
                for field in (
                    "physical_activity_30_min_daily",
                    "vegetables_fruit_daily",
                    "hypertension_medication",
                    "previous_high_glucose",
                    "family_history_diabetes",
                ):
                    if rng.random() < 0.01:
                        row_values[field] = ""

            completed_at = timestamp(completed_day, rng.randint(10, 20), rng.randint(0, 59))
            surveys.append(
                {
                    "id": uuid_for("survey", member["id"], slot),
                    "member_id": member["id"],
                    "survey_type": "FINDRISC",
                    "status": "COMPLETED",
                    **row_values,
                    "completed_at": completed_at,
                    "created_at": completed_at,
                    "updated_at": completed_at,
                }
            )

    return surveys


def build_wearables(
    as_of: date,
    days: int,
    rng: random.Random,
    members: list[dict[str, Any]],
    latents: dict[str, dict[str, Any]],
) -> list[dict[str, Any]]:
    first_day = as_of - timedelta(days=days)
    rows: list[dict[str, Any]] = []

    for member in members:
        if date.fromisoformat(member["coverage_started_at"]) > first_day:
            continue

        latent = latents[member["id"]]

        connected = member["external_id"] == "EMP-000001" or rng.random() < 0.60
        if not connected:
            continue

        age = latent["age"]
        bmi = latent["bmi"] or 26.0
        active = latent["active"]

        for offset in range(days):
            day = first_day + timedelta(days=offset)
            weekend = day.weekday() >= 5

            base_steps = 7800 - max(0.0, bmi - 24) * 140 - max(0, age - 35) * 25
            if active:
                base_steps += 2400
            if weekend:
                base_steps *= 0.72

            steps = int(clamp(round(base_steps + rng.gauss(0, 1700)), 500, 30000))
            sleep = int(
                clamp(
                    round(430 - max(0.0, bmi - 25) * 6 - max(0, age - 40) * 2 + rng.gauss(0, 32)),
                    180,
                    720,
                )
            )
            heart_rate = int(
                clamp(
                    round(58 + max(0.0, bmi - 25) * 0.8 + max(0, age - 40) * 0.25 + rng.gauss(0, 4)),
                    40,
                    120,
                )
            )
            active_minutes = int(clamp(round(steps / 180 + rng.gauss(0, 9)), 0, 1440))
            rows.append(
                {
                    "id": uuid_for("wearable", member["id"], day.isoformat()),
                    "member_id": member["id"],
                    "date": day.isoformat(),
                    "steps": steps,
                    "sleep_minutes": sleep,
                    "resting_heart_rate": heart_rate,
                    "active_minutes": active_minutes,
                    "source": "SYNTHETIC_WEARABLE",
                    "created_at": timestamp(day, 23, 55),
                }
            )

    return rows


def observation_row(
    *,
    member_id: str,
    observation_type: str,
    value: float,
    unit: str,
    observed_day: date,
    source: str,
) -> dict[str, Any]:
    return {
        "id": uuid_for("observation", member_id, observation_type, observed_day.isoformat()),
        "member_id": member_id,
        "type": observation_type,
        "value_numeric": f"{value:.4f}",
        "unit": unit,
        "observed_at": timestamp(observed_day, 10, 30),
        "source": source,
        "created_at": timestamp(observed_day, 10, 35),
    }


def build_observations(
    as_of: date,
    rng: random.Random,
    members: list[dict[str, Any]],
    latents: dict[str, dict[str, Any]],
) -> list[dict[str, Any]]:
    rows: list[dict[str, Any]] = []

    for member in members:
        eligible_days = (as_of - date.fromisoformat(member["coverage_started_at"])).days
        if eligible_days < 1:
            continue

        latent = latents[member["id"]]
        employee = member["member_type"] == "EMPLOYEE"

        if rng.random() < (0.50 if employee else 0.30):
            day = as_of - timedelta(days=rng.randint(1, min(180, eligible_days)))
            rows.append(
                observation_row(
                    member_id=member["id"],
                    observation_type="SYSTOLIC_BP",
                    value=latent["systolic"],
                    unit="mmHg",
                    observed_day=day,
                    source="SYNTHETIC_MEDICAL_RECORD",
                )
            )
            rows.append(
                observation_row(
                    member_id=member["id"],
                    observation_type="DIASTOLIC_BP",
                    value=latent["diastolic"],
                    unit="mmHg",
                    observed_day=day,
                    source="SYNTHETIC_MEDICAL_RECORD",
                )
            )

        if rng.random() < (0.23 if employee else 0.14):
            day = as_of - timedelta(days=rng.randint(1, min(180, eligible_days)))
            rows.append(
                observation_row(
                    member_id=member["id"],
                    observation_type="FASTING_GLUCOSE",
                    value=latent["glucose"],
                    unit="mmol/L",
                    observed_day=day,
                    source="SYNTHETIC_LAB",
                )
            )

        if employee and rng.random() < 0.30:
            day = as_of - timedelta(days=rng.randint(1, min(240, eligible_days)))
            rows.append(
                observation_row(
                    member_id=member["id"],
                    observation_type="TOTAL_CHOLESTEROL",
                    value=latent["cholesterol"],
                    unit="mmol/L",
                    observed_day=day,
                    source="SYNTHETIC_LAB",
                )
            )

        if employee and rng.random() < 0.25 and latent["bmi"] and member["height_cm"]:
            day = as_of - timedelta(days=rng.randint(1, min(240, eligible_days)))
            rows.append(
                observation_row(
                    member_id=member["id"],
                    observation_type="WEIGHT",
                    value=float(member["weight_kg"]),
                    unit="kg",
                    observed_day=day,
                    source="SURVEY",
                )
            )
            if member["waist_cm"]:
                rows.append(
                    observation_row(
                        member_id=member["id"],
                        observation_type="WAIST",
                        value=float(member["waist_cm"]),
                        unit="cm",
                        observed_day=day,
                        source="SURVEY",
                    )
                )

    return rows


def generate(config: GenerationConfig) -> Dataset:
    rng = random.Random(config.seed)
    as_of = date.fromisoformat(config.as_of)
    history_start = as_of - timedelta(days=max(config.days, MAX_SURVEY_LOOKBACK_DAYS))
    dataset_start = min(date(2025, 1, 1), history_start)
    organizations = [
        {
            "id": ORGANIZATION_ID,
            "name": config.organization_name,
            "slug": config.organization_slug,
            "created_at": timestamp(dataset_start, 8),
        }
    ]
    employees, employee_latents_map = build_employees(config.employees, rng, as_of, dataset_start)
    family, family_latents_map = build_family(config.family_members, rng, employees, as_of, dataset_start)
    members = employees + family
    latents = {**employee_latents_map, **family_latents_map}
    surveys = build_surveys(as_of, rng, members, latents)
    wearables = build_wearables(as_of, config.days, rng, members, latents)
    observations = build_observations(as_of, rng, members, latents)

    return Dataset(
        organizations=organizations,
        members=members,
        surveys=surveys,
        wearable_daily=wearables,
        medical_observations=observations,
    )
