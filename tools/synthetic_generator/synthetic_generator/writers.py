from __future__ import annotations

import csv
from pathlib import Path
from typing import Any

from synthetic_generator.data import Dataset

FIELDS: dict[str, list[str]] = {
    "organizations": ["id", "name", "slug", "created_at"],
    "members": [
        "id",
        "organization_id",
        "external_id",
        "member_type",
        "employee_member_id",
        "relation",
        "department",
        "sex",
        "birth_date",
        "height_cm",
        "weight_kg",
        "waist_cm",
        "coverage_started_at",
        "coverage_ended_at",
        "created_at",
    ],
    "surveys": [
        "id",
        "member_id",
        "survey_type",
        "status",
        "physical_activity_30_min_daily",
        "vegetables_fruit_daily",
        "hypertension_medication",
        "previous_high_glucose",
        "family_history_diabetes",
        "smoking",
        "completed_at",
        "created_at",
        "updated_at",
    ],
    "wearable_daily": [
        "id",
        "member_id",
        "date",
        "steps",
        "sleep_minutes",
        "resting_heart_rate",
        "active_minutes",
        "source",
        "created_at",
    ],
    "medical_observations": [
        "id",
        "member_id",
        "type",
        "value_numeric",
        "unit",
        "observed_at",
        "source",
        "created_at",
    ],
}


def serialize(value: Any) -> str:
    if value is None:
        return ""
    if isinstance(value, bool):
        return "true" if value else "false"

    return str(value)


def write_csv(path: Path, fields: list[str], rows: list[dict[str, Any]]) -> None:
    with path.open("w", encoding="utf-8", newline="") as handle:
        writer = csv.DictWriter(handle, fieldnames=fields, extrasaction="ignore")
        writer.writeheader()
        for row in rows:
            writer.writerow({field: serialize(row.get(field)) for field in fields})


def write_dataset(dataset: Dataset, output: Path) -> dict[str, int]:
    output.mkdir(parents=True, exist_ok=True)
    collections = {
        "organizations": dataset.organizations,
        "members": dataset.members,
        "surveys": dataset.surveys,
        "wearable_daily": dataset.wearable_daily,
        "medical_observations": dataset.medical_observations,
    }

    counts: dict[str, int] = {}
    for name, rows in collections.items():
        write_csv(output / f"{name}.csv", FIELDS[name], rows)
        counts[name] = len(rows)

    return counts
