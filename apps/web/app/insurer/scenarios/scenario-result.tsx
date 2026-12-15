import { Card, CardTitle } from "@/components/ui/card";
import { EmptyState } from "@/components/ui/states";
import {
  formatNumber,
  formatPercent,
  formatRoi,
  formatRub,
} from "@/lib/format";
import type { ScenarioResult } from "@/lib/types";

export function formatScenarioRub(value: string): string {
  return formatRub(value, 2);
}

function ScenarioValues({ items }: { items: [string, string][] }) {
  return (
    <dl className="grid grid-cols-2 gap-x-4 gap-y-3 text-sm sm:grid-cols-3">
      {items.map(([label, value]) => (
        <div key={label} className="min-w-0">
          <dt className="text-xs font-medium text-slate-500">{label}</dt>
          <dd className="mt-0.5 break-words font-medium tabular-nums text-slate-900">
            {value}
          </dd>
        </div>
      ))}
    </dl>
  );
}

export function ScenarioResultCard({
  result,
  className,
}: {
  result: ScenarioResult | null;
  className?: string;
}) {
  const positive = !result?.net_financial_effect_rub.startsWith("-");

  return (
    <Card className={className}>
      <CardTitle>Результат</CardTitle>
      {result ? (
        <>
          <dl className="mt-4 grid grid-cols-2 gap-4">
            <div className="min-w-0">
              <dt className="text-xs font-medium text-slate-500">Экономия</dt>
              <dd className="mt-0.5 break-words text-2xl font-semibold tabular-nums text-slate-900">
                {formatScenarioRub(result.estimated_cost_avoided_rub)}
              </dd>
            </div>
            <div className="min-w-0">
              <dt className="text-xs font-medium text-slate-500">
                Чистый эффект
              </dt>
              <dd
                className={`mt-0.5 break-words text-2xl font-semibold tabular-nums ${positive ? "text-emerald-700" : "text-rose-700"}`}
              >
                {formatScenarioRub(result.net_financial_effect_rub)}
              </dd>
            </div>
          </dl>
          <div className="mt-4 border-t border-slate-100 pt-4">
            <ScenarioValues
              items={[
                ["Участники", formatNumber(result.participants)],
                ["Предотвращено событий", formatNumber(result.avoided_events, 1)],
                ["Затраты программы", formatScenarioRub(result.program_cost_rub)],
                [
                  "Базовые события",
                  formatNumber(result.baseline_expected_events, 1),
                ],
                [
                  "Базовые затраты",
                  formatScenarioRub(result.baseline_expected_cost_rub),
                ],
                ["ROI", formatRoi(result.roi)],
              ]}
            />
          </div>

          <h3 className="mt-5 text-sm font-semibold text-slate-900">
            Параметры расчёта
          </h3>
          <div className="mt-3">
            <ScenarioValues
              items={[
                ["Программа", result.assumptions.program_id ?? "Без программы"],
                ["Популяция", formatNumber(result.assumptions.target_population)],
                [
                  "Участие",
                  formatPercent(Number(result.assumptions.participation_rate), 2),
                ],
                [
                  "Вероятность события",
                  formatPercent(Number(result.assumptions.event_probability), 2),
                ],
                [
                  "Снижение риска",
                  formatPercent(
                    Number(result.assumptions.relative_risk_reduction),
                    2,
                  ),
                ],
                [
                  "Стоимость события",
                  formatScenarioRub(result.assumptions.average_claim_cost_rub),
                ],
                [
                  "Стоимость участника",
                  formatScenarioRub(result.assumptions.cost_per_participant_rub),
                ],
              ]}
            />
          </div>
        </>
      ) : (
        <div className="mt-6">
          <EmptyState
            title="Сценарий не рассчитан"
            description="Задайте параметры и нажмите «Рассчитать»."
          />
        </div>
      )}
    </Card>
  );
}
