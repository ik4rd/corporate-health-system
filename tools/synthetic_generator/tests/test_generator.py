from __future__ import annotations

import csv
import json
import subprocess
import sys
from collections import defaultdict
from datetime import date, datetime, timedelta
from pathlib import Path
from statistics import mean

import pytest

from synthetic_generator.data import Dataset, GenerationConfig, age_on, generate

CONFIG = GenerationConfig()
AS_OF = date(2026, 9, 17)
SURVEY_FIELDS = (
    "physical_activity_30_min_daily",
    "vegetables_fruit_daily",
    "hypertension_medication",
    "previous_high_glucose",
    "family_history_diabetes",
)


@pytest.fixture(scope="module")
def dataset() -> Dataset:
    return generate(CONFIG)


def test_cli_csvs_are_deterministic(tmp_path: Path) -> None:
    first = tmp_path / "first"
    second = tmp_path / "second"
    params = {"employees": 50, "family_members": 30, "days": 8, "as_of": "2026-09-17"}
    cmd = [sys.executable, "-B", "-m", "synthetic_generator", "generate"]
    for output in (first, second):
        subprocess.run(
            [*cmd, "--output", str(output), "--employees", "50", "--family-members", "30", "--days", "8"],
            cwd=Path(__file__).resolve().parents[1],
            check=True,
            capture_output=True,
        )

    csv_names = {"organizations", "members", "surveys", "wearable_daily", "medical_observations"}
    files = {f"{name}.csv" for name in csv_names} | {"manifest.json"}
    assert {path.name for path in first.iterdir()} == {path.name for path in second.iterdir()} == files
    actual_counts = {}
    for name in csv_names:
        first_csv = first / f"{name}.csv"
        assert first_csv.read_bytes() == (second / first_csv.name).read_bytes(), name
        with first_csv.open(encoding="utf-8", newline="") as handle:
            actual_counts[name] = sum(1 for _ in csv.DictReader(handle))

    manifests = [
        json.loads((output / "manifest.json").read_text(encoding="utf-8"))
        for output in (first, second)
    ]
    for manifest in manifests:
        assert datetime.fromisoformat(manifest.pop("generated_at")).utcoffset() == timedelta(0)
        assert manifest["parameters"] == params
        assert manifest["seed"] == CONFIG.seed
        assert manifest["row_counts"] == actual_counts
    assert manifests[0] == manifests[1]


def test_generate_respects_scale_and_identifiers(dataset: Dataset) -> None:
    assert len(dataset.organizations) == 1
    employees = [row for row in dataset.members if row["member_type"] == "EMPLOYEE"]
    family = [row for row in dataset.members if row["member_type"] == "FAMILY"]
    assert (len(employees), len(family)) == (1000, 620)
    assert employees[0]["external_id"] == "EMP-000001"
    assert family[0]["external_id"] == "FAM-000001"
    assert len({row["id"] for row in dataset.members}) == len(dataset.members)

    member_ids = {row["id"] for row in dataset.members}
    assert all(row["member_id"] in member_ids for row in dataset.surveys)
    assert all(row["member_id"] in member_ids for row in dataset.wearable_daily)
    assert all(row["member_id"] in member_ids for row in dataset.medical_observations)


def test_member_ages_and_family_links_at_seed_date(dataset: Dataset) -> None:
    members = {row["id"]: row for row in dataset.members}
    for row in dataset.members:
        birth = date.fromisoformat(row["birth_date"])
        age = age_on(birth, AS_OF)
        if row["member_type"] == "EMPLOYEE":
            assert 18 <= age <= 67, row["external_id"]
            continue
        employee = members[row["employee_member_id"]]
        assert employee["member_type"] == "EMPLOYEE"
        if row["relation"] == "CHILD":
            assert 0 <= age <= 25
            assert age_on(date.fromisoformat(employee["birth_date"]), birth) >= 18, row["external_id"]
        elif row["relation"] == "SPOUSE":
            assert 18 <= age <= 75


def test_records_follow_birth_and_coverage(dataset: Dataset) -> None:
    members = {row["id"]: row for row in dataset.members}
    for row in members.values():
        assert row["birth_date"] <= row["coverage_started_at"] <= row["created_at"][:10] <= CONFIG.as_of

    for rows, field in ((dataset.surveys, "completed_at"), (dataset.medical_observations, "observed_at")):
        for row in rows:
            member = members[row["member_id"]]
            assert member["created_at"] <= row[field] <= row["created_at"], row["id"]
            assert row[field][:10] < CONFIG.as_of
            if field == "completed_at":
                birth = date.fromisoformat(member["birth_date"])
                assert age_on(birth, date.fromisoformat(row[field][:10])) >= 18

    wearable_dates = defaultdict(list)
    for row in dataset.wearable_daily:
        assert row["date"] >= members[row["member_id"]]["coverage_started_at"], row["id"]
        wearable_dates[row["member_id"]].append(row["date"])
    expected_dates = [(AS_OF - timedelta(days=offset)).isoformat() for offset in range(90, 0, -1)]
    assert wearable_dates
    assert all(sorted(dates) == expected_dates for dates in wearable_dates.values())


def test_demo_employee_at_reference_date(dataset: Dataset) -> None:
    demo = next(row for row in dataset.members if row["external_id"] == "EMP-000001")
    assert age_on(date.fromisoformat(demo["birth_date"]), AS_OF) == 47
    assert (demo["sex"], demo["height_cm"], demo["weight_kg"], demo["waist_cm"]) == (
        "MALE", "178.00", "98.86", "104.00",
    )
    (survey,) = [row for row in dataset.surveys if row["member_id"] == demo["id"]]
    assert survey["status"] == "COMPLETED"
    assert survey["completed_at"][:10] <= CONFIG.as_of
    assert tuple(survey[field] for field in SURVEY_FIELDS) == (False, False, True, False, "FIRST_DEGREE")


def test_demo_employee_age_before_its_birthday() -> None:
    earlier = generate(GenerationConfig(employees=1, family_members=0, days=8, as_of="2024-02-01"))
    demo = earlier.members[0]
    assert age_on(date.fromisoformat(demo["birth_date"]), date(2024, 2, 1)) == 47
    assert demo["birth_date"] <= demo["coverage_started_at"] <= "2024-02-01"
    assert len(earlier.wearable_daily) == 8


def test_default_employee_data_coverage(dataset: Dataset) -> None:
    employees = {row["id"]: row for row in dataset.members if row["member_type"] == "EMPLOYEE"}
    latest = {
        row["member_id"]: row
        for row in sorted(dataset.surveys, key=lambda row: row["completed_at"])
        if row["status"] == "COMPLETED" and row["member_id"] in employees
    }
    wearable = {row["member_id"] for row in dataset.wearable_daily if row["member_id"] in employees}
    observations = defaultdict(set)
    recent_from = (AS_OF - timedelta(days=180)).isoformat()
    for row in dataset.medical_observations:
        if row["member_id"] in employees and row["observed_at"][:10] >= recent_from:
            observations[row["type"]].add(row["member_id"])
    scorable = sum(
        all(survey[field] != "" for field in SURVEY_FIELDS)
        and all(employees[member_id][field] != "" for field in ("height_cm", "weight_kg", "waist_cm"))
        for member_id, survey in latest.items()
    )
    assert len(latest) / len(employees) == pytest.approx(0.74, abs=0.05)
    assert len(wearable) / len(employees) == pytest.approx(0.60, abs=0.05)
    assert len(observations["SYSTOLIC_BP"]) / len(employees) == pytest.approx(0.50, abs=0.05)
    assert 0.20 <= len(observations["FASTING_GLUCOSE"]) / len(employees) <= 0.25
    assert 0.65 <= scorable / len(employees) <= 0.75


def test_survey_history_retains_background_and_varies_habits(dataset: Dataset) -> None:
    employee_ids = {row["id"] for row in dataset.members if row["member_type"] == "EMPLOYEE"}
    by_employee = defaultdict(list)
    for row in dataset.surveys:
        if row["member_id"] in employee_ids:
            by_employee[row["member_id"]].append(row)

    habit_changes = []
    for rows in by_employee.values():
        if len(rows) < 2:
            continue
        history = sorted(rows, key=lambda row: row["completed_at"])
        old, new = history[0], history[-1]
        for field in SURVEY_FIELDS[2:]:
            if old[field] != "" and new[field] != "":
                assert old[field] == new[field], (field, old["id"], new["id"])
        activity, diet = SURVEY_FIELDS[:2]
        if all(row[field] != "" for row in (old, new) for field in (activity, diet)):
            habit_changes.append(2 * (old[activity] - new[activity]) + old[diet] - new[diet])
    assert len(habit_changes) >= 0.05 * len(employee_ids)
    assert min(habit_changes) < 0 < max(habit_changes)
    assert abs(mean(habit_changes)) < 0.5
