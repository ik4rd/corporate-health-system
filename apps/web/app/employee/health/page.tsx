"use client";

import { useQuery } from "@tanstack/react-query";

import { StepsChart } from "@/components/charts";
import { Card, CardTitle } from "@/components/ui/card";
import { MetricCard } from "@/components/ui/metric-card";
import { PageHeader } from "@/components/ui/page-header";
import { ErrorState, LoadingState } from "@/components/ui/states";
import { api } from "@/lib/api";
import { OBSERVATION_LABELS } from "@/lib/config";
import { formatDate, formatNumber } from "@/lib/format";

export default function EmployeeActivityPage() {
  const wearables = useQuery({
    queryKey: ["employee", "wearables"],
    queryFn: api.wearables,
  });
  const observations = useQuery({
    queryKey: ["employee", "observations"],
    queryFn: () => api.observations(),
  });

  const latestByType = new Map<
    string,
    NonNullable<typeof observations.data>["items"][number]
  >();
  for (const item of observations.data?.items ?? []) {
    if (!latestByType.has(item.type)) {
      latestByType.set(item.type, item);
    }
  }

  return (
    <div>
      <PageHeader title="Активность и наблюдения" />

      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <MetricCard
          label="Средние шаги"
          value={
            wearables.data
              ? formatNumber(wearables.data.summary.average_steps)
              : "…"
          }
        />
        <MetricCard
          label="Средний сон"
          value={
            wearables.data?.summary.average_sleep_minutes
              ? `${Math.floor(wearables.data.summary.average_sleep_minutes / 60)} ч ${wearables.data.summary.average_sleep_minutes % 60} мин`
              : "—"
          }
        />
        <MetricCard
          label="Пульс покоя"
          value={
            wearables.data?.summary.average_resting_heart_rate
              ? `${wearables.data.summary.average_resting_heart_rate} уд/мин`
              : "—"
          }
        />
        <MetricCard
          label="Дней с данными"
          value={wearables.data?.summary.days ?? "…"}
        />
      </div>

      <div className="mt-4 grid gap-4 lg:grid-cols-3">
        <Card className="lg:col-span-2">
          <CardTitle>Шаги по дням</CardTitle>
          <div className="mt-4">
            {wearables.isLoading ? (
              <LoadingState />
            ) : wearables.isError ? (
              <ErrorState error={wearables.error} />
            ) : wearables.data && wearables.data.items.length > 0 ? (
              <StepsChart items={wearables.data.items} />
            ) : (
              <p className="text-sm text-slate-500">
                Нет данных об активности.
              </p>
            )}
          </div>
        </Card>

        <Card>
          <CardTitle>Последние показатели</CardTitle>
          {observations.isLoading ? (
            <div className="mt-4">
              <LoadingState />
            </div>
          ) : observations.isError ? (
            <div className="mt-4">
              <ErrorState error={observations.error} />
            </div>
          ) : (
            <ul className="mt-3 divide-y divide-slate-100">
              {Array.from(latestByType.entries()).map(([type, item]) => {
                const meta = OBSERVATION_LABELS[type] ?? {
                  label: type,
                  unit: item.unit,
                };
                return (
                  <li key={type} className="py-2.5">
                    <p className="text-xs font-medium text-slate-500">
                      {meta.label}
                    </p>
                    <p className="mt-0.5 text-lg font-semibold tabular-nums text-slate-900">
                      {item.value_numeric.toLocaleString("ru-RU")}{" "}
                      <span className="text-xs font-normal text-slate-500">
                        {meta.unit}
                      </span>
                    </p>
                    <p className="mt-0.5 text-xs text-slate-400">
                      {formatDate(item.observed_at)}
                    </p>
                  </li>
                );
              })}
              {latestByType.size === 0 ? (
                <li className="py-2.5 text-sm text-slate-500">
                  Наблюдений пока нет.
                </li>
              ) : null}
            </ul>
          )}
        </Card>
      </div>

      <Card className="mt-4">
        <CardTitle>Все наблюдения</CardTitle>
        <div className="mt-4 overflow-x-auto">
          <table className="w-full min-w-[520px] text-left text-sm">
            <thead>
              <tr className="border-b border-slate-200 text-xs font-medium text-slate-500">
                <th scope="col" className="pb-2 pr-4 font-medium">
                  Показатель
                </th>
                <th scope="col" className="pb-2 pr-4 font-medium">
                  Значение
                </th>
                <th scope="col" className="pb-2 pr-4 font-medium">
                  Дата
                </th>
                <th scope="col" className="pb-2 font-medium">
                  Источник
                </th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {(observations.data?.items ?? []).map((item, index) => {
                const meta = OBSERVATION_LABELS[item.type] ?? {
                  label: item.type,
                  unit: item.unit,
                };
                return (
                  <tr key={`${item.type}-${item.observed_at}-${index}`}>
                    <td className="py-2.5 pr-4 text-slate-700">{meta.label}</td>
                    <td className="py-2.5 pr-4 font-medium tabular-nums text-slate-900">
                      {item.value_numeric.toLocaleString("ru-RU")} {meta.unit}
                    </td>
                    <td className="py-2.5 pr-4 text-slate-600">
                      {formatDate(item.observed_at)}
                    </td>
                    <td className="py-2.5 text-slate-500">{item.source}</td>
                  </tr>
                );
              })}
              {(observations.data?.items.length ?? 0) === 0 ? (
                <tr>
                  <td colSpan={4} className="py-4 text-slate-500">
                    Наблюдений пока нет.
                  </td>
                </tr>
              ) : null}
            </tbody>
          </table>
        </div>
      </Card>
    </div>
  );
}
