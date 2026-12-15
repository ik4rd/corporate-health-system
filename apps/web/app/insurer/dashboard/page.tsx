"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";

import { Button } from "@/components/ui/button";
import { Card, CardTitle } from "@/components/ui/card";
import { MetricCard } from "@/components/ui/metric-card";
import { PageHeader } from "@/components/ui/page-header";
import { EmptyState, ErrorState, LoadingState } from "@/components/ui/states";
import { useAuth } from "@/components/auth-provider";
import { api } from "@/lib/api";
import { formatDate, formatNumber, formatPercent } from "@/lib/format";
import { formatScenarioRub } from "@/app/insurer/scenarios/scenario-result";

export default function InsurerDashboardPage() {
  const { me } = useAuth();
  const overview = useQuery({
    queryKey: ["insurer", "overview"],
    queryFn: api.insurerOverview,
  });
  const programs = useQuery({
    queryKey: ["insurer", "programs"],
    queryFn: api.insurerPrograms,
  });
  const scenarios = useQuery({
    queryKey: ["insurer", "scenarios"],
    queryFn: api.scenarios,
  });
  const summary = overview.data;

  return (
    <div>
      <PageHeader
        title="Кабинет страховщика"
        description={me?.organization.name}
        actions={
          <Link href="/insurer/scenarios">
            <Button>Новый сценарий</Button>
          </Link>
        }
      />

      {overview.isLoading ? (
        <LoadingState />
      ) : overview.isError ? (
        <ErrorState error={overview.error} />
      ) : summary?.suppressed ? (
        <EmptyState title="Данные скрыты" description={summary.message} />
      ) : summary ? (
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
          <MetricCard
            label="Застрахованные сотрудники"
            value={formatNumber(summary.total_employees)}
            hint={
              summary.total_family_members === null
                ? "Число членов семьи скрыто"
                : `Члены семьи: ${formatNumber(summary.total_family_members)}`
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
            label="Программ доступно"
            value={programs.data?.items.length ?? "…"}
          />
          <MetricCard
            label="Сценариев сохранено"
            value={scenarios.data?.items.length ?? "…"}
            hint={`Данные на ${formatDate(summary.data_as_of)}`}
          />
        </div>
      ) : null}

      <div className="mt-4 grid gap-4 lg:grid-cols-2">
        <Card className="min-w-0">
          <div className="flex items-center justify-between gap-2">
            <CardTitle>Программы</CardTitle>
            <Link
              href="/insurer/programs"
              className="text-[13px] font-medium text-brand-700 hover:underline"
            >
              Все
            </Link>
          </div>
          {programs.isLoading ? (
            <div className="mt-4">
              <LoadingState />
            </div>
          ) : programs.data && programs.data.items.length > 0 ? (
            <ul className="mt-3 divide-y divide-slate-100">
              {programs.data.items.slice(0, 4).map((program) => (
                <li key={program.id} className="py-2.5">
                  <p className="text-sm font-medium text-slate-900">
                    {program.name}
                  </p>
                  <p className="mt-0.5 line-clamp-2 text-xs text-slate-500">
                    {program.description}
                  </p>
                </li>
              ))}
            </ul>
          ) : (
            <p className="mt-4 text-sm text-slate-500">
              Нет доступных программ.
            </p>
          )}
        </Card>

        <Card className="min-w-0">
          <div className="flex items-center justify-between gap-2">
            <CardTitle>Последние сценарии</CardTitle>
            <Link
              href="/insurer/scenarios"
              className="text-[13px] font-medium text-brand-700 hover:underline"
            >
              Все
            </Link>
          </div>
          {scenarios.isLoading ? (
            <div className="mt-4">
              <LoadingState />
            </div>
          ) : scenarios.data && scenarios.data.items.length > 0 ? (
            <div className="mt-3 overflow-x-auto">
              <table className="w-full min-w-[480px] text-left text-sm">
                <thead>
                  <tr className="border-b border-slate-200 text-xs font-medium text-slate-500">
                    <th scope="col" className="pb-2 pr-4 font-medium">
                      Дата
                    </th>
                    <th scope="col" className="pb-2 pr-4 font-medium">
                      Популяция
                    </th>
                    <th scope="col" className="pb-2 pr-4 font-medium">
                      Финансовый эффект
                    </th>
                    <th scope="col" className="pb-2 font-medium">
                      ROI
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100">
                  {scenarios.data.items.slice(0, 5).map((item) => {
                    const net = Number(item.net_financial_effect_rub);
                    const roi = item.roi === null ? null : Number(item.roi);
                    return (
                      <tr key={item.id}>
                        <td className="py-2.5 pr-4">
                          <Link
                            href={`/insurer/scenarios/${item.id}`}
                            className="font-medium text-brand-700 hover:underline"
                          >
                            {formatDate(item.created_at)}
                          </Link>
                        </td>
                        <td className="py-2.5 pr-4 tabular-nums text-slate-700">
                          {formatNumber(item.target_population)}
                        </td>
                        <td
                          className={`py-2.5 pr-4 font-medium tabular-nums ${
                            net >= 0 ? "text-emerald-700" : "text-rose-700"
                          }`}
                        >
                          {formatScenarioRub(item.net_financial_effect_rub)}
                        </td>
                        <td
                          className={`py-2.5 tabular-nums ${
                            roi === null
                              ? "text-slate-600"
                              : roi >= 0
                                ? "text-emerald-700"
                                : "text-rose-700"
                          }`}
                        >
                          {roi === null
                            ? "—"
                            : `${Math.round(roi * 100)}%`}
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          ) : (
            <EmptyState
              title="Сценариев пока нет"
              description="Создайте сценарий, чтобы оценить финансовый эффект профилактической программы."
              action={
                <Link href="/insurer/scenarios">
                  <Button>Создать сценарий</Button>
                </Link>
              }
            />
          )}
        </Card>
      </div>
    </div>
  );
}
