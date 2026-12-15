"use client";

import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { TrendChart } from "@/components/charts";
import { Card, CardTitle } from "@/components/ui/card";
import { MetricCard } from "@/components/ui/metric-card";
import { PageHeader } from "@/components/ui/page-header";
import { EmptyState, ErrorState, LoadingState } from "@/components/ui/states";
import { api } from "@/lib/api";
import { TRENDS_CONFIG } from "@/lib/config";
import { cn } from "@/lib/cn";
import { formatDate, formatMonth, formatNumber, formatPercent } from "@/lib/format";

export default function EmployerTrendsPage() {
  const [period, setPeriod] = useState(TRENDS_CONFIG.defaultPeriod);
  const trends = useQuery({
    queryKey: ["employer", "trends", { months: period }],
    queryFn: () => api.trends({ months: period }),
    placeholderData: (previous) => previous,
  });
  const data = trends.data;

  const visible =
    data?.items.filter(
      (item) => !item.suppressed && item.high_risk_rate !== null,
    ) ?? [];
  const first = visible[0];
  const last = visible[visible.length - 1];
  const delta =
    first && last && visible.length > 1
      ? last.high_risk_rate! - first.high_risk_rate!
      : null;

  return (
    <div>
      <PageHeader title="Динамика" />

      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <MetricCard
          label="Высокий риск сейчас"
          value={last ? formatPercent(last.high_risk_rate) : "—"}
          hint={last ? formatMonth(last.month) : undefined}
        />
        <MetricCard
          label="Изменение за период"
          value={
            delta === null
              ? "—"
              : `${delta > 0 ? "+" : ""}${formatNumber(delta * 100, 1)} п.п.`
          }
          hint={`${period} мес.`}
        />
        <MetricCard
          label="Полнота данных"
          value={last ? formatPercent(last.completeness) : "—"}
          hint={last ? formatMonth(last.month) : undefined}
        />
        <MetricCard
          label="Оценок в последнем месяце"
          value={last?.denominator != null ? formatNumber(last.denominator) : "—"}
        />
      </div>

      <Card className="mt-4">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div>
            <CardTitle>Показатели по месяцам</CardTitle>
            {data ? (
              <p className="mt-0.5 text-xs text-slate-400">
                {formatDate(data.from)} – {formatDate(data.to)}
              </p>
            ) : null}
          </div>
          <div
            role="group"
            aria-label="Период"
            className="inline-flex rounded-lg border border-slate-200 bg-slate-50 p-0.5"
          >
            {TRENDS_CONFIG.periods.map((item) => {
              const active = item.months === period;
              return (
                <button
                  key={item.months}
                  type="button"
                  aria-pressed={active}
                  onClick={() => setPeriod(item.months)}
                  className={cn(
                    "rounded-md px-2.5 py-1 text-xs font-medium transition-colors",
                    active
                      ? "bg-white text-slate-900 ring-1 ring-slate-200"
                      : "text-slate-500 hover:text-slate-800",
                  )}
                >
                  {item.label}
                </button>
              );
            })}
          </div>
        </div>

        <div className="mt-4">
          {trends.isLoading ? (
            <LoadingState />
          ) : trends.isError ? (
            <ErrorState error={trends.error} />
          ) : data?.items.length ? (
            data.items.every((item) => item.suppressed) ? (
              <EmptyState
                title="Динамика недоступна"
                description="Показатели за этот период недоступны для выбранной группы."
              />
            ) : (
              <>
                <TrendChart items={data.items} />
                <div className="mt-4 overflow-x-auto border-t border-slate-100 pt-3">
                  <table className="w-full min-w-[560px] text-left text-sm">
                    <caption className="sr-only">
                      Показатели по месяцам
                    </caption>
                    <thead>
                      <tr className="border-b border-slate-200 text-xs font-medium text-slate-500">
                        <th scope="col" className="pb-2 pr-3 font-medium">
                          Месяц
                        </th>
                        <th scope="col" className="pb-2 pr-3 font-medium">
                          Доля высокого риска
                        </th>
                        <th scope="col" className="pb-2 pr-3 font-medium">
                          Высокий риск, чел.
                        </th>
                        <th scope="col" className="pb-2 pr-3 font-medium">
                          Всего оценок
                        </th>
                        <th scope="col" className="pb-2 font-medium">
                          Полнота данных
                        </th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100 text-slate-700">
                      {data.items.map((item) => (
                        <tr key={item.month}>
                          <th scope="row" className="py-2.5 pr-3 font-medium">
                            {formatMonth(item.month)}
                          </th>
                          <td className="py-2.5 pr-3 tabular-nums">
                            {item.suppressed
                              ? "Скрыто"
                              : formatPercent(item.high_risk_rate)}
                          </td>
                          <td className="py-2.5 pr-3 tabular-nums">
                            {item.suppressed
                              ? "Скрыто"
                              : formatNumber(item.high_risk_numerator)}
                          </td>
                          <td className="py-2.5 pr-3 tabular-nums">
                            {item.suppressed
                              ? "Скрыто"
                              : formatNumber(item.denominator)}
                          </td>
                          <td className="py-2.5 tabular-nums">
                            {item.suppressed
                              ? "Скрыто"
                              : formatPercent(item.completeness)}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </>
            )
          ) : (
            <p className="text-sm text-slate-500">
              Недостаточно данных для динамики.
            </p>
          )}
        </div>
      </Card>
    </div>
  );
}
