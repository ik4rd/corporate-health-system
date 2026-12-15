"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";

import { Button } from "@/components/ui/button";
import { Card, CardTitle } from "@/components/ui/card";
import { PageHeader } from "@/components/ui/page-header";
import { RiskBadge } from "@/components/ui/risk-badge";
import { EmptyState, ErrorState, LoadingState } from "@/components/ui/states";
import { ApiError, api } from "@/lib/api";
import { FINDRISC_MAX_SCORE } from "@/lib/config";
import { formatDate, formatDateTime, formatPercent } from "@/lib/format";

export default function EmployeeRiskPage() {
  const queryClient = useQueryClient();
  const latest = useQuery({
    queryKey: ["employee", "risk", "latest"],
    queryFn: api.latestRisk,
    retry: false,
  });
  const history = useQuery({
    queryKey: ["employee", "risk", "history"],
    queryFn: api.riskHistory,
  });
  const calculate = useMutation({
    mutationFn: api.calculateRisk,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["employee", "risk"] });
      void queryClient.invalidateQueries({
        queryKey: ["employee", "recommendations"],
      });
    },
  });

  const noRisk =
    latest.error instanceof ApiError && latest.error.status === 404;
  const risk = latest.data;

  return (
    <div>
      <PageHeader
        title="Оценка риска"
        actions={
          <Button
            disabled={calculate.isPending}
            onClick={() => calculate.mutate()}
          >
            {calculate.isPending ? "Считаем…" : "Пересчитать"}
          </Button>
        }
      />

      {latest.isLoading ? (
        <LoadingState />
      ) : latest.isError && !noRisk ? (
        <ErrorState error={latest.error} />
      ) : noRisk || !risk ? (
        <EmptyState
          title="Оценки пока нет"
          description="Заполните анкету, чтобы рассчитать оценку."
          action={
            <Link href="/employee/assessment">
              <Button>Заполнить анкету</Button>
            </Link>
          }
        />
      ) : (
        <div className="grid gap-4 lg:grid-cols-3">
          <Card className="min-w-0">
            <div className="flex items-start justify-between gap-2">
              <CardTitle>Результат</CardTitle>
              <RiskBadge level={risk.risk_level} label={risk.risk_level_text} />
            </div>
            <p className="mt-4 text-4xl font-semibold tabular-nums text-slate-900">
              {risk.score ?? "—"}
              <span className="ml-1.5 text-sm font-normal text-slate-400">
                из {FINDRISC_MAX_SCORE} баллов
              </span>
            </p>
            <dl className="mt-5 divide-y divide-slate-100 text-sm">
              <div className="flex justify-between gap-2 py-2">
                <dt className="text-slate-500">Полнота данных</dt>
                <dd className="font-medium tabular-nums text-slate-900">
                  {formatPercent(risk.data_completeness)}
                </dd>
              </div>
              <div className="flex justify-between gap-2 py-2">
                <dt className="text-slate-500">Дата расчёта</dt>
                <dd className="font-medium text-slate-900">
                  {formatDateTime(risk.assessed_at)}
                </dd>
              </div>
              <div className="flex justify-between gap-2 py-2">
                <dt className="text-slate-500">Модель</dt>
                <dd className="font-medium text-slate-900">
                  {risk.model_version}
                </dd>
              </div>
            </dl>
            {risk.missing_fields.length > 0 ? (
              <p className="mt-4 text-[13px] text-amber-700">
                Не хватает данных: {risk.missing_fields.join(", ")}.
              </p>
            ) : null}
            {calculate.isError ? (
              <p role="alert" className="mt-3 text-sm text-rose-600">
                {calculate.error.message}
              </p>
            ) : null}
          </Card>

          <Card className="min-w-0 lg:col-span-2">
            <CardTitle>Факторы риска</CardTitle>
            <div className="mt-3 overflow-x-auto">
              <table className="w-full min-w-[420px] text-left text-sm">
                <thead>
                  <tr className="border-b border-slate-200 text-xs font-medium text-slate-500">
                    <th scope="col" className="pb-2 pr-4 font-medium">
                      Фактор
                    </th>
                    <th scope="col" className="pb-2 pr-4 font-medium">
                      Баллы
                    </th>
                    <th scope="col" className="pb-2 font-medium">
                      Изменяемый
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100">
                  {risk.factors.map((factor) => (
                    <tr key={factor.code}>
                      <td className="py-2.5 pr-4 text-slate-700">
                        {factor.label_ru}
                      </td>
                      <td className="py-2.5 pr-4 font-medium tabular-nums text-slate-900">
                        {factor.points}
                      </td>
                      <td className="py-2.5 text-slate-500">
                        {factor.modifiable ? "Да" : "Нет"}
                      </td>
                    </tr>
                  ))}
                  {risk.factors.length === 0 ? (
                    <tr>
                      <td colSpan={3} className="py-4 text-slate-500">
                        Факторы не сохранены для этой оценки.
                      </td>
                    </tr>
                  ) : null}
                </tbody>
              </table>
            </div>
          </Card>
        </div>
      )}

      <Card className="mt-4">
        <CardTitle>История оценок</CardTitle>
        {history.isLoading ? (
          <div className="mt-3">
            <LoadingState />
          </div>
        ) : history.isError ? (
          <div className="mt-3">
            <ErrorState error={history.error} />
          </div>
        ) : history.data && history.data.items.length > 0 ? (
          <div className="mt-3 overflow-x-auto">
            <table className="w-full min-w-[560px] text-left text-sm">
              <thead>
                <tr className="border-b border-slate-200 text-xs font-medium text-slate-500">
                  <th scope="col" className="pb-2 pr-4 font-medium">
                    Дата
                  </th>
                  <th scope="col" className="pb-2 pr-4 font-medium">
                    Баллы
                  </th>
                  <th scope="col" className="pb-2 pr-4 font-medium">
                    Уровень
                  </th>
                  <th scope="col" className="pb-2 pr-4 font-medium">
                    Полнота
                  </th>
                  <th scope="col" className="pb-2 font-medium">
                    Статус
                  </th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {history.data.items.map((item) => (
                  <tr key={item.id}>
                    <td className="py-2.5 pr-4 text-slate-600">
                      {formatDate(item.assessed_at)}
                    </td>
                    <td className="py-2.5 pr-4 font-medium tabular-nums text-slate-900">
                      {item.score ?? "—"}
                    </td>
                    <td className="py-2.5 pr-4">
                      <RiskBadge
                        level={item.risk_level}
                        label={item.risk_level_text}
                      />
                    </td>
                    <td className="py-2.5 pr-4 tabular-nums text-slate-600">
                      {formatPercent(item.data_completeness)}
                    </td>
                    <td className="py-2.5 text-slate-500">{item.status}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <p className="mt-3 text-sm text-slate-500">История пуста.</p>
        )}
      </Card>
    </div>
  );
}
