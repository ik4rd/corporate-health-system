"use client";

import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { RiskDistributionChart } from "@/components/charts";
import { CohortFiltersBar } from "@/components/cohort-filters";
import { RiskLevelTable } from "@/components/risk-level-table";
import { Card, CardTitle } from "@/components/ui/card";
import { PageHeader } from "@/components/ui/page-header";
import { EmptyState, ErrorState, LoadingState } from "@/components/ui/states";
import { api } from "@/lib/api";
import { formatNumber, formatPercent } from "@/lib/format";
import type { CohortFilters } from "@/lib/types";

export default function EmployerAnalyticsPage() {
  const [filters, setFilters] = useState<CohortFilters>({});
  const distribution = useQuery({
    queryKey: ["employer", "distribution", filters],
    queryFn: () => api.distribution(filters),
  });
  const factors = useQuery({
    queryKey: ["employer", "factors", filters],
    queryFn: () => api.riskFactors(filters),
  });
  const levels = distribution.data;
  const factorStats = factors.data;

  return (
    <div>
      <PageHeader title="Аналитика рисков" />
      <CohortFiltersBar value={filters} onChange={setFilters} />

      <div className="mt-4 grid gap-4 lg:grid-cols-2">
        <Card>
          <CardTitle>Распределение по уровню риска</CardTitle>
          <div className="mt-4">
            {distribution.isLoading ? (
              <LoadingState />
            ) : distribution.isError ? (
              <ErrorState error={distribution.error} />
            ) : levels?.suppressed ? (
              <EmptyState title="Данные скрыты" description={levels.message} />
            ) : levels ? (
              levels.items ? (
                <>
                  <RiskDistributionChart items={levels.items} />
                  <div className="mt-3">
                    <RiskLevelTable items={levels.items} />
                  </div>
                  <p className="mt-3 border-t border-slate-100 pt-3 text-sm text-slate-500">
                    База: {formatNumber(levels.denominator)} чел. · Высокий и
                    очень высокий риск:{" "}
                    <span className="font-medium tabular-nums text-slate-900">
                      {levels.high_risk
                        ? formatPercent(levels.high_risk.rate)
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

        <Card>
          <CardTitle>Факторы риска</CardTitle>
          <div className="mt-4">
            {factors.isLoading ? (
              <LoadingState />
            ) : factors.isError ? (
              <ErrorState error={factors.error} />
            ) : factorStats?.suppressed ? (
              <EmptyState
                title="Данные скрыты"
                description={factorStats.message}
              />
            ) : factorStats ? (
              <>
                <div className="overflow-x-auto">
                  <table className="w-full text-left text-sm">
                    <thead>
                      <tr className="border-b border-slate-200 text-xs font-medium text-slate-500">
                        <th scope="col" className="pb-2 pr-3 font-medium">
                          Фактор
                        </th>
                        <th scope="col" className="pb-2 pr-3 font-medium">
                          Чел.
                        </th>
                        <th scope="col" className="pb-2 font-medium">
                          Доля
                        </th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100">
                      {factorStats.items.map((item) => (
                        <tr key={item.code}>
                          <td className="py-2.5 pr-3 text-slate-700">
                            {item.label_ru}
                          </td>
                          <td className="py-2.5 pr-3 tabular-nums text-slate-600">
                            {item.suppressed
                              ? "—"
                              : formatNumber(item.numerator)}
                          </td>
                          <td className="py-2.5 tabular-nums text-slate-900">
                            {item.suppressed ? (
                              <span className="text-xs text-slate-400">
                                Скрыто
                              </span>
                            ) : (
                              formatPercent(item.rate)
                            )}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
                <p className="mt-3 border-t border-slate-100 pt-3 text-sm text-slate-500">
                  Курение:{" "}
                  <span className="font-medium tabular-nums text-slate-900">
                    {factorStats.smoking
                      ? `${formatPercent(factorStats.smoking.rate)} · база ${formatNumber(factorStats.smoking.denominator)} чел.`
                      : "скрыто"}
                  </span>
                </p>
              </>
            ) : null}
          </div>
        </Card>
      </div>
    </div>
  );
}
