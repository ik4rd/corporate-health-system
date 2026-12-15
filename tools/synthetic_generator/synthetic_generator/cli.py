from __future__ import annotations

import argparse
import json
from datetime import UTC, datetime
from pathlib import Path

from synthetic_generator.data import GenerationConfig, generate
from synthetic_generator.writers import write_dataset


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="synthetic_generator")
    subparsers = parser.add_subparsers(dest="command", required=True)

    defaults = GenerationConfig()
    generate_parser = subparsers.add_parser("generate", help="Generate deterministic demo CSVs")
    generate_parser.add_argument("--seed", type=int, default=defaults.seed)
    generate_parser.add_argument("--employees", type=int, default=defaults.employees)
    generate_parser.add_argument("--family-members", type=int, default=defaults.family_members)
    generate_parser.add_argument("--days", type=int, default=defaults.days)
    generate_parser.add_argument("--as-of", default=defaults.as_of)
    generate_parser.add_argument("--output", default="./seed/generated")

    return parser


def main() -> None:
    args = build_parser().parse_args()
    output = Path(args.output)
    config = GenerationConfig(
        seed=args.seed,
        employees=args.employees,
        family_members=args.family_members,
        days=args.days,
        as_of=args.as_of,
    )
    dataset = generate(config)
    counts = write_dataset(dataset, output)

    manifest = {
        "seed": config.seed,
        "parameters": {
            "employees": config.employees,
            "family_members": config.family_members,
            "days": config.days,
            "as_of": config.as_of,
        },
        "row_counts": counts,
        "generated_at": datetime.now(UTC).isoformat(),
        "notes": "Синтетические данные. Не являются реальными персональными данными.",
    }

    (output / "manifest.json").write_text(
        json.dumps(manifest, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )

    print(json.dumps({"output": str(output), "row_counts": counts}, ensure_ascii=False))
