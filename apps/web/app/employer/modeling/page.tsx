"use client";

import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { ScenarioChart } from "@/components/charts";
import { Button } from "@/components/ui/button";
import { Card, CardTitle } from "@/components/ui/card";
import { FieldError, Label, Select } from "@/components/ui/fields";
import { MetricCard } from "@/components/ui/metric-card";
import { PageHeader } from "@/components/ui/page-header";
import { EmptyState, ErrorState, LoadingState } from "@/components/ui/states";
import { api } from "@/lib/api";
import { cn } from "@/lib/cn";
import { MODELING_CONFIG } from "@/lib/config";
import { formatMonth, formatNumber, formatPercent } from "@/lib/format";

interface ScenarioParams {
  coverage: number;
  reduction: number;
  horizon: number;
}

function formatCount(value: number): string {
  return formatNumber(value, Number.isInteger(value) ? 0 : 1);
}

export default function EmployerModelingPage() {
  const [draft, setDraft] = useState<ScenarioParams>(MODELING_CONFIG.defaults);
  const [applied, setApplied] = useState<ScenarioParams>(MODELING_CONFIG.defaults);

  const simulation = useQuery({
    queryKey: [
      "employer",
      "simulation",
      applied.coverage,
      applied.reduction,
      applied.horizon,
    ],
    queryFn: () =>
      api.simulateEmployerScenario({
        coverage_rate: applied.coverage / 100,
        relative_risk_reduction: applied.reduction / 100,
        horizon_months: applied.horizon,
      }),
    placeholderData: (previous) => previous,
  });

  const result =
    simulation.data && !simulation.data.suppressed ? simulation.data : null;
  const suppressed = Boolean(simulation.data?.suppressed);

  const applyPreset = (preset: (typeof MODELING_CONFIG.presets)[number]) => {
    const next = {
      coverage: preset.coverage,
      reduction: preset.reduction,
      horizon: preset.horizon,
    };
    setDraft(next);
    setApplied(next);
  };

  const firstLevels = result?.items[0]?.levels ?? [];
  const lastPoint = result?.items[result.items.length - 1];
  const lastLevels = lastPoint?.levels ?? [];
  const minCohortSize = useQuery({
    queryKey: ["meta"],
    queryFn: api.meta,
  }).data?.min_cohort_size;

  return (
    <div>
      <PageHeader
        title="Моделирование"
        description="Прогноз распределения рисков по текущим оценкам FINDRISC"
      />

      <div className="grid gap-4 lg:grid-cols-5">
        <Card className="lg:col-span-2" aria-busy={simulation.isFetching}>
          <CardTitle>Параметры сценария</CardTitle>

          <div className="mt-4">
            <p className="text-xs font-medium text-slate-500">Сценарии</p>
            <div
              role="group"
              aria-label="Сценарии"
              className="mt-2 flex flex-wrap gap-2"
            >
              {MODELING_CONFIG.presets.map((preset) => {
                const active =
                  applied.coverage === preset.coverage &&
                  applied.reduction === preset.reduction &&
                  applied.horizon === preset.horizon;
                return (
                  <button
                    key={preset.label}
                    type="button"
                    aria-pressed={active}
                    onClick={() => applyPreset(preset)}
                    className={cn(
                      "rounded-lg border px-3 py-1.5 text-xs font-medium transition-colors",
                      active
                        ? "border-brand-700 bg-brand-700 text-white"
                        : "border-slate-200 bg-white text-slate-600 hover:border-slate-300 hover:bg-slate-50",
                    )}
                  >
                    {preset.label}
                  </button>
                );
              })}
            </div>
          </div>

          <div className="mt-5 space-y-5">
            <div>
              <div className="flex items-baseline justify-between gap-2">
                <Label htmlFor="model-coverage">Охват программы</Label>
                <span className="text-sm font-semibold tabular-nums text-slate-900">
                  {draft.coverage}%
                </span>
              </div>
              <input
                id="model-coverage"
                type="range"
                min={MODELING_CONFIG.limits.coverage.min}
                max={MODELING_CONFIG.limits.coverage.max}
                step={MODELING_CONFIG.limits.coverage.step}
                value={draft.coverage}
                onChange={(event) =>
                  setDraft((current) => ({
                    ...current,
                    coverage: Number(event.target.value),
                  }))
                }
                className="mt-2 w-full accent-brand-700"
              />
              <p className="mt-1 text-xs text-slate-500">
                Доля сотрудников с высоким риском, участвующих в программе
              </p>
            </div>

            <div>
              <div className="flex items-baseline justify-between gap-2">
                <Label htmlFor="model-reduction">Снижение риска</Label>
                <span className="text-sm font-semibold tabular-nums text-slate-900">
                  {draft.reduction}%
                </span>
              </div>
              <input
                id="model-reduction"
                type="range"
                min={MODELING_CONFIG.limits.reduction.min}
                max={MODELING_CONFIG.limits.reduction.max}
                step={MODELING_CONFIG.limits.reduction.step}
                value={draft.reduction}
                onChange={(event) =>
                  setDraft((current) => ({
                    ...current,
                    reduction: Number(event.target.value),
                  }))
                }
                className="mt-2 w-full accent-brand-700"
              />
              <p className="mt-1 text-xs text-slate-500">
                Ожидаемое относительное снижение риска у участников
              </p>
            </div>

            <div>
              <Label htmlFor="model-horizon">Горизонт прогноза</Label>
              <Select
                id="model-horizon"
                value={draft.horizon}
                onChange={(event) =>
                  setDraft((current) => ({
                    ...current,
                    horizon: Number(event.target.value),
                  }))
                }
              >
                {MODELING_CONFIG.horizons.map((months) => (
                  <option key={months} value={months}>
                    {months} мес.
                  </option>
                ))}
              </Select>
            </div>
          </div>

          {simulation.error ? (
            <FieldError>{simulation.error.message}</FieldError>
          ) : null}

          <div className="mt-5">
            <Button
              className="w-full"
              disabled={simulation.isFetching}
              onClick={() => setApplied(draft)}
            >
              {simulation.isFetching ? "Считаем…" : "Запустить сценарий"}
            </Button>
          </div>
        </Card>

        <Card className="min-w-0 lg:col-span-3">
          <div className="flex items-start justify-between gap-3">
            <div>
              <CardTitle>Прогноз распределения</CardTitle>
              {result ? (
                <p className="mt-0.5 text-xs text-slate-400">
                  {formatMonth(result.items[0].month)} –{" "}
                  {formatMonth(lastPoint!.month)}
                </p>
              ) : null}
            </div>
          </div>
          <div className="mt-4">
            {simulation.isLoading ? (
              <LoadingState />
            ) : simulation.isError ? (
              <ErrorState error={simulation.error} />
            ) : suppressed ? (
              <EmptyState
                title="Недостаточно данных"
                description="Расчёт сценария доступен при наличии оценок FINDRISC по организации."
              />
            ) : result ? (
              <>
                <ScenarioChart
                  items={result.items}
                  detailAvailable={result.detail_available}
                />
                {!result.detail_available ? (
                  <p className="mt-3 text-xs text-slate-500">
                    Детализация по уровням скрыта: в одной из групп меньше{" "}
                    {minCohortSize ?? 10} человек.
                  </p>
                ) : null}
              </>
            ) : null}
          </div>
        </Card>
      </div>

      {result ? (
        <>
          <div className="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
            <MetricCard
              label="Высокий риск сейчас"
              value={`${formatCount(result.baseline_high_risk)} чел.`}
              hint={formatPercent(result.baseline_high_risk_rate)}
            />
            <MetricCard
              label={`Прогноз через ${result.assumptions.horizon_months} мес.`}
              value={`${formatCount(result.projected_high_risk)} чел.`}
              hint={formatPercent(result.projected_high_risk_rate)}
            />
            <MetricCard
              label="Снижение доли"
              value={`${formatNumber(result.absolute_reduction_rate * 100, 1)} п.п.`}
            />
            <MetricCard
              label="Затронуто программой"
              value={`${formatCount(result.affected)} чел.`}
              hint={`Охват ${Math.round(result.assumptions.coverage_rate * 100)}%`}
            />
          </div>

          {result.detail_available ? (
            <Card className="mt-4">
              <CardTitle>Сравнение по уровням риска</CardTitle>
              <div className="mt-4 overflow-x-auto">
                <table className="w-full min-w-[520px] text-left text-sm">
                  <thead>
                    <tr className="border-b border-slate-200 text-xs font-medium text-slate-500">
                      <th scope="col" className="pb-2 pr-3 font-medium">
                        Уровень риска
                      </th>
                      <th scope="col" className="pb-2 pr-3 font-medium">
                        Сейчас
                      </th>
                      <th scope="col" className="pb-2 pr-3 font-medium">
                        Прогноз
                      </th>
                      <th scope="col" className="pb-2 font-medium">
                        Изменение
                      </th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-100">
                    {firstLevels.map((level, index) => {
                      const projected = lastLevels[index];
                      if (!projected) {
                        return null;
                      }
                      const delta = projected.count - level.count;
                      return (
                        <tr key={level.risk_level}>
                          <th
                            scope="row"
                            className="py-2.5 pr-3 font-medium text-slate-800"
                          >
                            {level.risk_level_text}
                          </th>
                          <td className="py-2.5 pr-3 tabular-nums text-slate-600">
                            {formatCount(level.count)} ·{" "}
                            {formatPercent(level.rate)}
                          </td>
                          <td className="py-2.5 pr-3 tabular-nums text-slate-900">
                            {formatCount(projected.count)} ·{" "}
                            {formatPercent(projected.rate)}
                          </td>
                          <td className="py-2.5 tabular-nums text-slate-700">
                            {delta === 0
                              ? "—"
                              : `${delta > 0 ? "+" : ""}${formatCount(delta)}`}
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            </Card>
          ) : null}
        </>
      ) : null}
    </div>
  );
}
