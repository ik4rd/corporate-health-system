"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";

import { Button } from "@/components/ui/button";
import { Card, CardDescription, CardTitle } from "@/components/ui/card";
import { FieldError, Label, Select } from "@/components/ui/fields";
import { PageHeader } from "@/components/ui/page-header";
import { ErrorState, LoadingState } from "@/components/ui/states";
import { api } from "@/lib/api";
import {
  FAMILY_HISTORY_LABEL,
  FAMILY_HISTORY_OPTIONS,
  SURVEY_QUESTIONS,
  type SurveyQuestionKey,
} from "@/lib/config";
import { formatDateTime } from "@/lib/format";
import type { FamilyHistory } from "@/lib/types";

type Tri = "yes" | "no" | "";

interface FormState {
  physical_activity_30_min_daily: Tri;
  vegetables_fruit_daily: Tri;
  hypertension_medication: Tri;
  previous_high_glucose: Tri;
  smoking: Tri;
  family_history_diabetes: FamilyHistory | "";
}

const emptyForm: FormState = {
  physical_activity_30_min_daily: "",
  vegetables_fruit_daily: "",
  hypertension_medication: "",
  previous_high_glucose: "",
  smoking: "",
  family_history_diabetes: "",
};

const TOTAL_STEPS = SURVEY_QUESTIONS.length + 1;

function triToBool(value: Tri): boolean | null {
  if (value === "yes") {
    return true;
  }
  if (value === "no") {
    return false;
  }
  return null;
}

export default function EmployeeSurveyPage() {
  const queryClient = useQueryClient();
  const router = useRouter();
  const survey = useQuery({
    queryKey: ["employee", "survey"],
    queryFn: api.survey,
  });
  const [form, setForm] = useState<FormState>(emptyForm);
  const [step, setStep] = useState(0);
  const [wizard, setWizard] = useState(false);

  useEffect(() => {
    const current = survey.data?.survey;
    if (!current) {
      return;
    }
    setForm({
      physical_activity_30_min_daily:
        current.physical_activity_30_min_daily === null
          ? ""
          : current.physical_activity_30_min_daily
            ? "yes"
            : "no",
      vegetables_fruit_daily:
        current.vegetables_fruit_daily === null
          ? ""
          : current.vegetables_fruit_daily
            ? "yes"
            : "no",
      hypertension_medication:
        current.hypertension_medication === null
          ? ""
          : current.hypertension_medication
            ? "yes"
            : "no",
      previous_high_glucose:
        current.previous_high_glucose === null
          ? ""
          : current.previous_high_glucose
            ? "yes"
            : "no",
      smoking: current.smoking === null ? "" : current.smoking ? "yes" : "no",
      family_history_diabetes: current.family_history_diabetes ?? "",
    });
  }, [survey.data]);

  const payload = () => ({
    physical_activity_30_min_daily: triToBool(
      form.physical_activity_30_min_daily,
    ),
    vegetables_fruit_daily: triToBool(form.vegetables_fruit_daily),
    hypertension_medication: triToBool(form.hypertension_medication),
    previous_high_glucose: triToBool(form.previous_high_glucose),
    smoking: triToBool(form.smoking),
    family_history_diabetes: form.family_history_diabetes || null,
  });

  const save = useMutation({
    mutationFn: () => api.saveSurvey(payload()),
    onSuccess: () => {
      setWizard(false);
      void queryClient.invalidateQueries({ queryKey: ["employee", "survey"] });
    },
  });

  const completeAndCalculate = useMutation({
    mutationFn: async () => {
      await api.saveSurvey(payload());
      await api.completeSurvey();
      return api.calculateRisk();
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["employee", "survey"] });
      void queryClient.invalidateQueries({ queryKey: ["employee", "risk"] });
      void queryClient.invalidateQueries({
        queryKey: ["employee", "recommendations"],
      });
      router.push("/employee/risks");
    },
  });

  const startWizard = () => {
    setWizard(true);
    setStep(0);
  };

  const answerTri = (key: SurveyQuestionKey, value: Tri) => {
    setForm((current) => ({ ...current, [key]: value }));
    setStep((current) => Math.min(current + 1, TOTAL_STEPS - 1));
  };

  const pending = save.isPending || completeAndCalculate.isPending;
  const current = survey.data?.survey;

  const renderAnswer = (value: Tri): string => {
    if (value === "") {
      return "—";
    }
    return value === "yes" ? "Да" : "Нет";
  };

  const familyLabel = (value: string): string =>
    FAMILY_HISTORY_OPTIONS.find((option) => option.value === value)?.label ??
    "—";

  return (
    <div>
      <PageHeader title="Анкета здоровья" />

      {survey.isLoading ? (
        <LoadingState />
      ) : survey.isError ? (
        <ErrorState error={survey.error} />
      ) : wizard ? (
        <Card className="mx-auto max-w-xl">
          <div className="flex items-center justify-between gap-3">
            <CardTitle>
              Вопрос {step + 1} из {TOTAL_STEPS}
            </CardTitle>
            <Button
              variant="ghost"
              disabled={pending}
              onClick={() => save.mutate()}
            >
              {save.isPending ? "Сохраняем…" : "Сохранить и выйти"}
            </Button>
          </div>
          <div className="mt-3 h-1 overflow-hidden rounded-full bg-slate-100">
            <div
              className="h-full rounded-full bg-brand-700 transition-[width]"
              style={{ width: `${((step + 1) / TOTAL_STEPS) * 100}%` }}
            />
          </div>

          {step < SURVEY_QUESTIONS.length ? (
            <fieldset className="mt-6">
              <legend className="text-base font-medium text-slate-900">
                {SURVEY_QUESTIONS[step].text}
              </legend>
              <div className="mt-4 flex gap-2">
                {(["yes", "no"] as const).map((option) => {
                  const selected = form[SURVEY_QUESTIONS[step].key] === option;
                  return (
                    <button
                      key={option}
                      type="button"
                      onClick={() =>
                        answerTri(SURVEY_QUESTIONS[step].key, option)
                      }
                      className={`h-10 flex-1 rounded-lg border text-sm font-medium transition-colors sm:flex-none sm:px-10 ${
                        selected
                          ? "border-brand-700 bg-brand-700 text-white"
                          : "border-slate-200 bg-white text-slate-600 hover:border-slate-300 hover:bg-slate-50"
                      }`}
                    >
                      {option === "yes" ? "Да" : "Нет"}
                    </button>
                  );
                })}
              </div>
            </fieldset>
          ) : (
            <div className="mt-6">
              <Label htmlFor="family-history">{FAMILY_HISTORY_LABEL}</Label>
              <Select
                id="family-history"
                value={form.family_history_diabetes}
                onChange={(event) =>
                  setForm((state) => ({
                    ...state,
                    family_history_diabetes: event.target.value as
                      FamilyHistory | "",
                  }))
                }
              >
                <option value="">Не выбрано</option>
                {FAMILY_HISTORY_OPTIONS.map((option) => (
                  <option key={option.value} value={option.value}>
                    {option.label}
                  </option>
                ))}
              </Select>
            </div>
          )}

          <FieldError>
            {save.error?.message ??
              completeAndCalculate.error?.message ??
              undefined}
          </FieldError>

          <div className="mt-6 flex items-center justify-between gap-2 border-t border-slate-100 pt-4">
            <Button
              variant="ghost"
              disabled={pending}
              onClick={() =>
                setStep((currentStep) => Math.max(0, currentStep - 1))
              }
            >
              Назад
            </Button>
            {step === TOTAL_STEPS - 1 ? (
              <Button
                disabled={pending}
                onClick={() => completeAndCalculate.mutate()}
              >
                {completeAndCalculate.isPending
                  ? "Считаем…"
                  : "Завершить и рассчитать риск"}
              </Button>
            ) : null}
          </div>
        </Card>
      ) : current ? (
        <Card className="mx-auto max-w-xl">
          <div className="flex items-start justify-between gap-3">
            <div>
              <CardTitle>Результаты анкеты</CardTitle>
              <CardDescription>
                {current.status === "COMPLETED" ? "Заполнена" : "Черновик"} ·
                обновлено {formatDateTime(current.updated_at)}
              </CardDescription>
            </div>
            <Button variant="secondary" onClick={startWizard}>
              {current.status === "COMPLETED" ? "Пройти заново" : "Продолжить"}
            </Button>
          </div>
          <dl className="mt-5 divide-y divide-slate-100 text-sm">
            {SURVEY_QUESTIONS.map((question) => (
              <div
                key={question.key}
                className="flex items-center justify-between gap-3 py-2.5"
              >
                <dt className="text-slate-500">{question.text}</dt>
                <dd className="shrink-0 font-medium text-slate-900">
                  {renderAnswer(form[question.key])}
                </dd>
              </div>
            ))}
            <div className="flex items-center justify-between gap-3 py-2.5">
              <dt className="text-slate-500">{FAMILY_HISTORY_LABEL}</dt>
              <dd className="shrink-0 font-medium text-slate-900">
                {familyLabel(form.family_history_diabetes)}
              </dd>
            </div>
          </dl>
        </Card>
      ) : (
        <Card className="mx-auto max-w-xl">
          <CardTitle>Анкета здоровья</CardTitle>
          <p className="mt-2 text-sm leading-relaxed text-slate-500">
            Шесть вопросов о привычках и здоровье для расчёта оценки FINDRISC.
          </p>
          <div className="mt-5">
            <Button onClick={startWizard}>Начать</Button>
          </div>
        </Card>
      )}
    </div>
  );
}
