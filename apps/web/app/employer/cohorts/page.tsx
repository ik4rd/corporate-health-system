"use client";

import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { CohortFiltersBar } from "@/components/cohort-filters";
import { Card, CardTitle } from "@/components/ui/card";
import { PageHeader } from "@/components/ui/page-header";
import { EmptyState, ErrorState, LoadingState } from "@/components/ui/states";
import { api } from "@/lib/api";
import { formatNumber, formatPercent } from "@/lib/format";
import type { CohortFilters } from "@/lib/types";

export default function EmployerCohortsPage() {
  const [filters, setFilters] = useState<CohortFilters>({});
  const cohorts = useQuery({
    queryKey: ["employer", "cohorts", filters],
    queryFn: () => api.cohorts(filters),
  });
  const breakdown = cohorts.data;

  return (
    <div>
      <PageHeader title="Когорты по подразделениям" />
      <CohortFiltersBar value={filters} onChange={setFilters} />

      <Card className="mt-4">
        <CardTitle>Подразделения</CardTitle>
        <div className="mt-4">
          {cohorts.isLoading ? (
            <LoadingState />
          ) : cohorts.isError ? (
            <ErrorState error={cohorts.error} />
          ) : breakdown?.suppressed ? (
            <EmptyState title="Данные скрыты" description={breakdown.message} />
          ) : breakdown?.items === null ? (
            <EmptyState
              title="Разбивка недоступна"
              description="Показатели по подразделениям недоступны для выбранной группы."
            />
          ) : breakdown?.items.length ? (
            <div className="overflow-x-auto">
              <table className="w-full min-w-[520px] text-left text-sm">
                <thead>
                  <tr className="border-b border-slate-200 text-xs font-medium text-slate-500">
                    <th scope="col" className="pb-2 pr-4 font-medium">
                      Подразделение
                    </th>
                    <th scope="col" className="pb-2 pr-4 font-medium">
                      Сотрудников с оценкой риска
                    </th>
                    <th scope="col" className="pb-2 pr-4 font-medium">
                      Высокий риск
                    </th>
                    <th scope="col" className="pb-2 font-medium">
                      Доля
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100">
                  {breakdown.items.map((item) => (
                    <tr key={item.department}>
                      <td className="py-2.5 pr-4 font-medium text-slate-800">
                        {item.department}
                      </td>
                      <td className="py-2.5 pr-4 tabular-nums text-slate-600">
                        {formatNumber(item.denominator)}
                      </td>
                      <td className="py-2.5 pr-4 tabular-nums text-slate-600">
                        {item.suppressed ? "—" : formatNumber(item.high_risk)}
                      </td>
                      <td className="py-2.5">
                        {item.suppressed || item.high_risk_rate === null ? (
                          <span className="text-xs text-slate-400">Скрыто</span>
                        ) : (
                          <div className="flex items-center gap-2">
                            <div className="h-1.5 w-20 overflow-hidden rounded-full bg-slate-100">
                              <div
                                className="h-full rounded-full bg-rose-500"
                                style={{
                                  width: `${Math.min(100, item.high_risk_rate * 100)}%`,
                                }}
                              />
                            </div>
                            <span className="text-xs font-medium tabular-nums text-slate-700">
                              {formatPercent(item.high_risk_rate)}
                            </span>
                          </div>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : (
            <p className="text-sm text-slate-500">
              Нет данных по выбранному срезу.
            </p>
          )}
        </div>
      </Card>
    </div>
  );
}
