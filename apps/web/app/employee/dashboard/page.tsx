"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";

import { StepsChart } from "@/components/charts";
import { Button } from "@/components/ui/button";
import { Card, CardTitle } from "@/components/ui/card";
import { MetricCard } from "@/components/ui/metric-card";
import { PageHeader } from "@/components/ui/page-header";
import { RiskBadge } from "@/components/ui/risk-badge";
import { ErrorState, LoadingState } from "@/components/ui/states";
import { useAuth } from "@/components/auth-provider";
import { ApiError, api } from "@/lib/api";
import { FINDRISC_MAX_SCORE, SURVEY_QUESTIONS } from "@/lib/config";
import { formatDate, formatNumber, formatPercent } from "@/lib/format";

export default function EmployeeDashboardPage() {
  const { me } = useAuth();
  const queryClient = useQueryClient();

  const survey = useQuery({
    queryKey: ["employee", "survey"],
    queryFn: api.survey,
  });
  const profile = useQuery({
    queryKey: ["employee", "profile"],
    queryFn: api.profile,
  });
  const risk = useQuery({
    queryKey: ["employee", "risk", "latest"],
    queryFn: api.latestRisk,
    retry: false,
  });
  const wearables = useQuery({
    queryKey: ["employee", "wearables"],
    queryFn: api.wearables,
  });
  const recommendations = useQuery({
    queryKey: ["employee", "recommendations"],
    queryFn: api.recommendations,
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

  const noRisk = risk.error instanceof ApiError && risk.error.status === 404;
  const latest = risk.data;
  const surveyState = survey.data?.survey;
  const bmi =
    profile.data?.height_cm && profile.data?.weight_kg
      ? profile.data.weight_kg / (profile.data.height_cm / 100) ** 2
      : null;

  return (
    <div>
      <PageHeader
        title="Личный кабинет"
        description={me?.organization.name}
        actions={
          <Link href="/employee/assessment">
            <Button variant="secondary">Заполнить анкету</Button>
          </Link>
        }
      />

      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <MetricCard
          label="Индекс массы тела"
          value={
            bmi
              ? bmi.toLocaleString("ru-RU", { maximumFractionDigits: 1 })
              : "—"
          }
        />
        <MetricCard
          label="Оценка FINDRISC"
          value={latest?.risk_level_text ?? (noRisk ? "Нет оценки" : "…")}
          hint={latest ? `${latest.score ?? "—"} из ${FINDRISC_MAX_SCORE}` : undefined}
        />
        <MetricCard
          label="Анкета"
          value={
            surveyState?.status === "COMPLETED"
              ? "Заполнена"
              : surveyState
                ? "Черновик"
                : "Не заполнена"
          }
          hint={
            surveyState?.completed_at
              ? formatDate(surveyState.completed_at)
              : undefined
          }
        />
        <MetricCard
          label="Средние шаги"
          value={
            wearables.data
              ? formatNumber(wearables.data.summary.average_steps)
              : "…"
          }
          hint={
            wearables.data
              ? `Дней с данными: ${wearables.data.summary.days}`
              : undefined
          }
        />
      </div>

      <div className="mt-4 grid gap-4 lg:grid-cols-3">
        <Card className="lg:col-span-2">
          <div className="flex items-start justify-between gap-4">
            <CardTitle>Оценка риска</CardTitle>
            {latest ? (
              <RiskBadge
                level={latest.risk_level}
                label={latest.risk_level_text}
              />
            ) : null}
          </div>

          {risk.isLoading ? (
            <div className="mt-4">
              <LoadingState label="Загружаем оценку…" />
            </div>
          ) : risk.isError && !noRisk ? (
            <div className="mt-4">
              <ErrorState error={risk.error} />
            </div>
          ) : noRisk || !latest ? (
            <div className="mt-4">
              <p className="text-sm text-slate-500">
                Заполните анкету, чтобы получить оценку.
              </p>
              <div className="mt-3">
                <Link href="/employee/assessment">
                  <Button>Заполнить анкету</Button>
                </Link>
              </div>
            </div>
          ) : (
            <div className="mt-4">
              <dl className="grid gap-x-6 gap-y-3 sm:grid-cols-3">
                <div>
                  <dt className="text-xs font-medium text-slate-500">Баллы</dt>
                  <dd className="mt-0.5 text-2xl font-semibold tabular-nums text-slate-900">
                    {latest.score ?? "—"}
                    <span className="ml-1 text-sm font-normal text-slate-400">
                      из {FINDRISC_MAX_SCORE}
                    </span>
                  </dd>
                </div>
                <div>
                  <dt className="text-xs font-medium text-slate-500">
                    Полнота данных
                  </dt>
                  <dd className="mt-0.5 text-2xl font-semibold tabular-nums text-slate-900">
                    {formatPercent(latest.data_completeness)}
                  </dd>
                </div>
                <div>
                  <dt className="text-xs font-medium text-slate-500">
                    Дата расчёта
                  </dt>
                  <dd className="mt-0.5 text-sm font-medium leading-8 text-slate-900">
                    {formatDate(latest.assessed_at)}
                  </dd>
                </div>
              </dl>
              <div className="mt-4 flex flex-wrap gap-2">
                <Link href="/employee/risks">
                  <Button variant="secondary">Подробнее об оценке</Button>
                </Link>
                <Button
                  variant="ghost"
                  disabled={calculate.isPending}
                  onClick={() => calculate.mutate()}
                >
                  {calculate.isPending ? "Пересчитываем…" : "Пересчитать"}
                </Button>
              </div>
              {calculate.isError ? (
                <p role="alert" className="mt-3 text-sm text-rose-600">
                  {calculate.error.message}
                </p>
              ) : null}
            </div>
          )}
        </Card>

        <Card>
          <div className="flex items-center justify-between gap-2">
            <CardTitle>Анкета здоровья</CardTitle>
            <Link
              href="/employee/assessment"
              className="text-[13px] font-medium text-brand-700 hover:underline"
            >
              Открыть
            </Link>
          </div>
          <dl className="mt-3 divide-y divide-slate-100 text-sm">
            {SURVEY_QUESTIONS.map((question) => {
              const value = surveyState?.[question.key];
              return (
                <div
                  key={question.key}
                  className="flex items-center justify-between gap-3 py-2"
                >
                  <dt className="text-slate-500">{question.label}</dt>
                  <dd className="font-medium text-slate-900">
                    {value === null || value === undefined
                      ? "—"
                      : value
                        ? "Да"
                        : "Нет"}
                  </dd>
                </div>
              );
            })}
          </dl>
        </Card>
      </div>

      <div className="mt-4 grid gap-4 lg:grid-cols-3">
        <Card className="lg:col-span-2">
          <div className="flex items-center justify-between gap-3">
            <CardTitle>Активность: до 90 дней</CardTitle>
            <Link
              href="/employee/health"
              className="text-[13px] font-medium text-brand-700 hover:underline"
            >
              Все данные
            </Link>
          </div>
          {wearables.isLoading ? (
            <div className="mt-4">
              <LoadingState />
            </div>
          ) : wearables.isError ? (
            <div className="mt-4">
              <ErrorState error={wearables.error} />
            </div>
          ) : wearables.data && wearables.data.items.length > 0 ? (
            <>
              <div className="mt-4">
                <StepsChart items={wearables.data.items} />
              </div>
              <dl className="mt-3 grid grid-cols-3 gap-3 border-t border-slate-100 pt-3 text-sm">
                <div>
                  <dt className="text-xs font-medium text-slate-500">Сон</dt>
                  <dd className="mt-0.5 font-medium tabular-nums text-slate-900">
                    {wearables.data.summary.average_sleep_minutes
                      ? `${Math.floor(wearables.data.summary.average_sleep_minutes / 60)} ч ${wearables.data.summary.average_sleep_minutes % 60} мин`
                      : "—"}
                  </dd>
                </div>
                <div>
                  <dt className="text-xs font-medium text-slate-500">
                    Пульс покоя
                  </dt>
                  <dd className="mt-0.5 font-medium tabular-nums text-slate-900">
                    {wearables.data.summary.average_resting_heart_rate ?? "—"}{" "}
                    уд/мин
                  </dd>
                </div>
                <div>
                  <dt className="text-xs font-medium text-slate-500">
                    Дней с данными
                  </dt>
                  <dd className="mt-0.5 font-medium tabular-nums text-slate-900">
                    {wearables.data.summary.days}
                  </dd>
                </div>
              </dl>
            </>
          ) : (
            <p className="mt-4 text-sm text-slate-500">
              Данных носимого устройства пока нет.
            </p>
          )}
        </Card>

        <Card>
          <div className="flex items-center justify-between gap-2">
            <CardTitle>Рекомендации</CardTitle>
            <Link
              href="/employee/recommendations"
              className="text-[13px] font-medium text-brand-700 hover:underline"
            >
              Все
            </Link>
          </div>
          {recommendations.isLoading ? (
            <div className="mt-4">
              <LoadingState />
            </div>
          ) : recommendations.data && recommendations.data.items.length > 0 ? (
            <ul className="mt-3 divide-y divide-slate-100">
              {recommendations.data.items.slice(0, 3).map((item) => (
                <li key={item.id} className="py-3">
                  <p className="text-sm font-medium text-slate-900">
                    {item.title_ru}
                  </p>
                  <p className="mt-1 text-[13px] leading-relaxed text-slate-500">
                    {item.body_ru}
                  </p>
                </li>
              ))}
            </ul>
          ) : (
            <p className="mt-4 text-sm text-slate-500">
              Рекомендации появятся после расчёта оценки.
            </p>
          )}
        </Card>
      </div>
    </div>
  );
}
