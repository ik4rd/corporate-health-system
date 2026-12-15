"use client";

import { useQuery } from "@tanstack/react-query";

import { Card, CardTitle } from "@/components/ui/card";
import { MetricCard } from "@/components/ui/metric-card";
import { PageHeader } from "@/components/ui/page-header";
import { EmptyState, ErrorState, LoadingState } from "@/components/ui/states";
import { api } from "@/lib/api";
import { QUALITY_SOURCES } from "@/lib/config";
import { formatDate, formatNumber, formatPercent } from "@/lib/format";

export default function EmployerQualityPage() {
  const quality = useQuery({
    queryKey: ["employer", "quality"],
    queryFn: api.dataQuality,
  });
  const summary = quality.data;

  return (
    <div>
      <PageHeader title="Качество данных" />

      {quality.isLoading ? (
        <LoadingState />
      ) : quality.isError ? (
        <ErrorState error={quality.error} />
      ) : summary?.suppressed ? (
        <EmptyState title="Данные скрыты" description={summary.message} />
      ) : summary ? (
        <>
          <div className="grid gap-3 sm:grid-cols-2">
            <MetricCard
              label="Сотрудники"
              value={formatNumber(summary.total_employees)}
              hint={`Обновлено ${formatDate(summary.data_as_of)}`}
            />
            <MetricCard
              label="Члены семьи"
              value={
                summary.total_family_members === null
                  ? "Скрыто"
                  : formatNumber(summary.total_family_members)
              }
            />
          </div>

          <Card className="mt-4">
            <CardTitle>Заполненность источников</CardTitle>
            <div className="mt-4 space-y-4">
              {QUALITY_SOURCES.map((source) => {
                const metric = summary[source.key];
                return (
                  <div key={source.key}>
                    <div className="flex flex-wrap items-baseline justify-between gap-2">
                      <div>
                        <p className="text-sm font-medium text-slate-800">
                          {source.label}
                        </p>
                        <p className="mt-0.5 text-xs text-slate-500">
                          {source.hint}
                        </p>
                      </div>
                      <p className="text-sm font-medium tabular-nums text-slate-900">
                        {metric ? (
                          <>
                            {formatPercent(metric.rate)}{" "}
                            <span className="text-xs font-normal text-slate-500">
                              ({formatNumber(metric.numerator)} /{" "}
                              {formatNumber(metric.denominator)})
                            </span>
                          </>
                        ) : (
                          "Скрыто"
                        )}
                      </p>
                    </div>
                    {metric && (
                      <div className="mt-1.5 h-1.5 overflow-hidden rounded-full bg-slate-100">
                        <div
                          className={`h-full rounded-full ${metric.rate >= 0.6 ? "bg-brand-600" : metric.rate >= 0.35 ? "bg-amber-400" : "bg-rose-400"}`}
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
        </>
      ) : null}
    </div>
  );
}
