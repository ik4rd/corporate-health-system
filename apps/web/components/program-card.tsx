import { Card, CardTitle } from "@/components/ui/card";
import { riskLevelLabel } from "@/lib/config";
import { formatRub } from "@/lib/format";
import type { Program } from "@/lib/types";

export function ProgramCard({
  program,
  role,
}: {
  program: Program;
  role: "EMPLOYER" | "INSURER";
}) {
  const isInsurer = role === "INSURER";

  return (
    <Card>
      <div className="flex items-start justify-between gap-3">
        <CardTitle>{program.name}</CardTitle>
        <span
          className={`shrink-0 rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset ${
            program.is_active
              ? "bg-emerald-50 text-emerald-700 ring-emerald-200"
              : "bg-slate-100 text-slate-500 ring-slate-200"
          }`}
        >
          {program.is_active ? "Активна" : "Неактивна"}
        </span>
      </div>
      <p className="mt-2 text-sm leading-relaxed text-slate-500">
        {program.description}
      </p>
      <dl className="mt-4 grid grid-cols-2 gap-3 border-t border-slate-100 pt-3 text-sm">
        <div>
          <dt className="text-xs font-medium text-slate-500">
            {isInsurer ? "Целевой риск" : "Целевой уровень риска"}
          </dt>
          <dd className="mt-0.5 font-medium text-slate-800">
            {riskLevelLabel(program.target_min_level)} и выше
          </dd>
        </div>
        <div>
          <dt className="text-xs font-medium text-slate-500">
            {isInsurer ? "Стоимость участника" : "Стоимость на участника"}
          </dt>
          <dd className="mt-0.5 font-medium tabular-nums text-slate-800">
            {formatRub(program.default_cost_per_participant_rub)}
          </dd>
        </div>
        {isInsurer ? (
          <div>
            <dt className="text-xs font-medium text-slate-500">Модель</dt>
            <dd className="mt-0.5 font-medium text-slate-800">
              {program.target_risk_model}
            </dd>
          </div>
        ) : null}
      </dl>
    </Card>
  );
}
