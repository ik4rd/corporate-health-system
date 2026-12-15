"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";

import { RiskDistributionChart } from "@/components/charts";
import { RiskLevelTable } from "@/components/risk-level-table";
import { Button } from "@/components/ui/button";
import { Card, CardTitle } from "@/components/ui/card";
import { MetricCard } from "@/components/ui/metric-card";
import { PageHeader } from "@/components/ui/page-header";
import { EmptyState, ErrorState, LoadingState } from "@/components/ui/states";
import { useAuth } from "@/components/auth-provider";
import { api } from "@/lib/api";
import { QUALITY_SOURCES } from "@/lib/config";
import { formatDate, formatNumber, formatPercent } from "@/lib/format";

export default function EmployerDashboardPage() {
  const { me } = useAuth();
  const overview = useQuery({
    queryKey: ["employer", "overview"],
    queryFn: api.overview,
  });
  const distribution = useQuery({
    queryKey: ["employer", "distribution", {}],
    queryFn: () => api.distribution(),
  });
  const factors = useQuery({
    queryKey: ["employer", "factors", {}],
    queryFn: () => api.riskFactors(),
  });

  const summary = overview.data;
  const levels = distribution.data;
  const factorStats = factors.data;

  return (
    <div>
      <PageHeader
        title="Аналитика здоровья"
        description={me?.organization.name}
        actions={
          <Link href="/employer/risks">
            <Button variant="secondary">Подробная аналитика</Button>
          </Link>
        }
      />

      {overview.isLoading ? (
        <LoadingState label="Загружаем показатели…" />
      ) : overview.isError ? (
        <ErrorState error={overview.error} />
      ) : summary?.suppressed ? (
        <EmptyState title="Данные скрыты" description={summary.message} />
      ) : summary ? (
        <>
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
            <MetricCard
              label="Сотрудники"
              value={formatNumber(summary.total_employees)}
              hint={
                summary.total_family_members === null
                  ? "Число членов семьи скрыто"
                  : `Членов семьи: ${formatNumber(summary.total_family_members)}`
              }
            />
            <MetricCard
              label="Заполненные анкеты"
              value={
                summary.completed_surveys
                  ? formatPercent(summary.completed_surveys.rate)
                  : "Скрыто"
              }
              hint={
                summary.completed_surveys
                  ? `${formatNumber(summary.completed_surveys.numerator)} из ${formatNumber(summary.completed_surveys.denominator)}`
                  : undefined
              }
            />
            <MetricCard
              label="FINDRISC рассчитан"
              value={
                summary.calculated_findrisc
                  ? formatPercent(summary.calculated_findrisc.rate)
                  : "Скрыто"
              }
              hint={
                summary.calculated_findrisc
                  ? `${formatNumber(summary.calculated_findrisc.numerator)} оценок`
                  : undefined
              }
            />
            <MetricCard
              label="Носимые устройства"
              value={
                summary.wearable_30d
                  ? formatPercent(summary.wearable_30d.rate)
                  : "Скрыто"
              }
              hint={
                summary.wearable_30d
                  ? `Данные за 30 дней`
                  : undefined
              }
            />
          </div>

          <div className="mt-4 grid gap-4 lg:grid-cols-3">
            <Card className="lg:col-span-2">
              <div className="flex items-start justify-between gap-3">
                <div>
                  <CardTitle>Распределение по уровню риска</CardTitle>
                  <p className="mt-0.5 text-xs text-slate-400">
                    на {formatDate(summary.data_as_of)}
                  </p>
                </div>
              </div>
              <div className="mt-4">
                {distribution.isLoading ? (
                  <LoadingState />
                ) : distribution.isError ? (
                  <ErrorState error={distribution.error} />
                ) : levels?.suppressed ? (
                  <EmptyState
                    title="Данные скрыты"
                    description={levels.message}
                  />
                ) : levels ? (
                  levels.items ? (
                    <>
                      <RiskDistributionChart items={levels.items} />
                      <div className="mt-3">
                        <RiskLevelTable items={levels.items} />
                      </div>
                      <p className="mt-3 text-sm text-slate-500">
                        Высокий и очень высокий риск:{" "}
                        <span className="font-medium tabular-nums text-slate-900">
                          {levels.high_risk
                            ? `${formatPercent(levels.high_risk.rate)} (${formatNumber(levels.high_risk.numerator)} чел.)`
                            : "скрыто"}
                        </span>
                      </p>
                    </>
                  ) : (
                    <RiskLevelTable
                      items={null}
                      highRisk={levels.high_risk}
                      denominator={levels.denominator}
                    />
                  )
                ) : null}
              </div>
            </Card>

            <div className="space-y-4">
              <Card>
                <div className="flex items-center justify-between gap-2">
                  <CardTitle>Качество данных</CardTitle>
                  <Link
                    href="/employer/quality"
                    className="text-[13px] font-medium text-brand-700 hover:underline"
                  >
                    Подробнее
                  </Link>
                </div>
                <div className="mt-4 space-y-3.5">
                  {QUALITY_SOURCES.map((source) => {
                    const metric = summary[source.key];
                    return (
                      <div key={source.key}>
                        <div className="flex justify-between text-sm">
                          <span className="text-slate-500">
                            {source.shortLabel}
                          </span>
                          <span className="font-medium tabular-nums text-slate-900">
                            {metric ? formatPercent(metric.rate) : "Скрыто"}
                          </span>
                        </div>
                        {metric && (
                          <div className="mt-1.5 h-1.5 overflow-hidden rounded-full bg-slate-100">
                            <div
                              className="h-full rounded-full bg-brand-600"
                              style={{
                                width: `${Math.min(100, metric.rate * 100)}%`,
                              }}
                            />
                          </div>
                        )}
                      </div>
                    );
                  })}
                </div>
              </Card>

              <Card>
                <div className="flex items-center justify-between gap-2">
                  <CardTitle>Факторы риска</CardTitle>
                  <Link
                    href="/employer/risks"
                    className="text-[13px] font-medium text-brand-700 hover:underline"
                  >
                    Все
                  </Link>
                </div>
                {factors.isLoading ? (
                  <div className="mt-3">
                    <LoadingState />
                  </div>
                ) : factorStats?.suppressed ? (
                  <p className="mt-3 text-sm text-slate-500">
                    Недостаточно данных для отображения.
                  </p>
                ) : factorStats ? (
                  <ul className="mt-3 divide-y divide-slate-100">
                    {factorStats.items.slice(0, 3).map((item) => (
                      <li
                        key={item.code}
                        className="flex items-center justify-between gap-3 py-2 text-sm"
                      >
                        <span className="truncate text-slate-500">
                          {item.label_ru}
                        </span>
                        <span className="shrink-0 font-medium tabular-nums text-slate-900">
                          {item.suppressed
                            ? "Скрыто"
                            : formatPercent(item.rate)}
                        </span>
                      </li>
                    ))}
                  </ul>
                ) : null}
              </Card>
            </div>
          </div>
        </>
      ) : null}
    </div>
  );
}
