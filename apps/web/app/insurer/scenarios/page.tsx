"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useState } from "react";

import { Button } from "@/components/ui/button";
import { Card, CardTitle } from "@/components/ui/card";
import { Input, Label, Select } from "@/components/ui/fields";
import { PageHeader } from "@/components/ui/page-header";
import { ErrorState, LoadingState } from "@/components/ui/states";
import { api } from "@/lib/api";
import { SCENARIO_FIELDS, type ScenarioFieldKey } from "@/lib/config";
import {
  formatDate,
  formatNumber,
  formatPercent,
  formatRoi,
} from "@/lib/format";
import type { ScenarioInput } from "@/lib/types";

import { formatScenarioRub, ScenarioResultCard } from "./scenario-result";

interface FormState {
  programId: string;
  population: string;
  participation: string;
  eventProbability: string;
  relativeReduction: string;
  averageClaim: string;
  costPerParticipant: string;
}

const fieldLabel = (key: ScenarioFieldKey): string =>
  SCENARIO_FIELDS.find((field) => field.key === key)?.label ?? key;

const initialForm: FormState = {
  programId: "",
  ...Object.fromEntries(
    SCENARIO_FIELDS.map((field) => [field.key, field.default]),
  ) as Record<ScenarioFieldKey, string>,
} as FormState;

function toNumber(value: string, key: ScenarioFieldKey): number {
  const label = fieldLabel(key);
  const normalized = value.trim().replace(",", ".");
  if (!normalized) {
    throw new Error(`Заполните поле «${label}».`);
  }
  const number = Number(normalized);
  if (
    !/^[+-]?(?:\d+(?:\.\d*)?|\.\d+)$/.test(normalized) ||
    !Number.isFinite(number)
  ) {
    throw new Error(`Введите число в поле «${label}».`);
  }
  return number;
}

function toInput(form: FormState): ScenarioInput {
  const population = toNumber(form.population, "population");
  if (!Number.isInteger(population)) {
    throw new Error(
      `Укажите целое число в поле «${fieldLabel("population")}».`,
    );
  }
  return {
    program_id: form.programId || null,
    target_population: population,
    participation_rate: toNumber(form.participation, "participation") / 100,
    event_probability:
      toNumber(form.eventProbability, "eventProbability") / 100,
    relative_risk_reduction:
      toNumber(form.relativeReduction, "relativeReduction") / 100,
    average_claim_cost_rub: toNumber(form.averageClaim, "averageClaim"),
    cost_per_participant_rub: toNumber(
      form.costPerParticipant,
      "costPerParticipant",
    ),
  };
}

export default function InsurerScenariosPage() {
  const queryClient = useQueryClient();
  const [form, setForm] = useState<FormState>(initialForm);
  const programs = useQuery({
    queryKey: ["insurer", "programs"],
    queryFn: api.insurerPrograms,
  });
  const scenarios = useQuery({
    queryKey: ["insurer", "scenarios"],
    queryFn: api.scenarios,
  });

  const submission = useMutation({
    mutationFn: async ({
      form,
      persist,
    }: {
      form: FormState;
      persist: boolean;
    }) => {
      const input = toInput(form);
      return persist ? api.saveScenario(input) : api.calculateScenario(input);
    },
    onSuccess: (_, { persist }) => {
      if (persist) {
        void queryClient.invalidateQueries({
          queryKey: ["insurer", "scenarios"],
        });
      }
    },
  });
  const isCurrent = submission.variables?.form === form;

  const update = (key: keyof FormState, value: string) => {
    setForm((current) => {
      const next = { ...current, [key]: value };
      if (key === "programId" && value) {
        const program = programs.data?.items.find((item) => item.id === value);
        if (program) {
          next.costPerParticipant = program.default_cost_per_participant_rub;
        }
      }
      return next;
    });
  };

  return (
    <div>
      <PageHeader title="Сценарии ROI" />

      <div className="grid gap-4 lg:grid-cols-5">
        <Card className="lg:col-span-2" aria-busy={submission.isPending}>
          <CardTitle>Параметры сценария</CardTitle>
          <div className="mt-4 space-y-3">
            <div>
              <Label htmlFor="program">Программа</Label>
              <Select
                id="program"
                value={form.programId}
                onChange={(event) => update("programId", event.target.value)}
              >
                <option value="">Без программы</option>
                {programs.data?.items.map((program) => (
                  <option key={program.id} value={program.id}>
                    {program.name}
                  </option>
                ))}
              </Select>
            </div>
            <div className="grid grid-cols-2 gap-3">
              {SCENARIO_FIELDS.map((field) => (
                <div key={field.key}>
                  <Label htmlFor={field.id}>{field.label}</Label>
                  <Input
                    id={field.id}
                    inputMode={field.inputMode}
                    value={form[field.key]}
                    onChange={(event) => update(field.key, event.target.value)}
                  />
                </div>
              ))}
            </div>
          </div>

          {isCurrent && submission.error ? (
            <p
              role="alert"
              className="mt-3 rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-[13px] text-rose-700"
            >
              {submission.error.message}
            </p>
          ) : null}

          <div className="mt-4 flex flex-wrap gap-2">
            <Button
              disabled={submission.isPending}
              onClick={() => submission.mutate({ form, persist: false })}
            >
              Рассчитать
            </Button>
            <Button
              variant="secondary"
              disabled={submission.isPending}
              onClick={() => submission.mutate({ form, persist: true })}
            >
              Сохранить
            </Button>
          </div>
        </Card>

        <ScenarioResultCard
          result={isCurrent ? (submission.data ?? null) : null}
          className="lg:col-span-3"
        />
      </div>

      <Card className="mt-4">
        <CardTitle>Сохранённые сценарии</CardTitle>
        {scenarios.isLoading ? (
          <div className="mt-4">
            <LoadingState />
          </div>
        ) : scenarios.isError ? (
          <div className="mt-4">
            <ErrorState error={scenarios.error} />
          </div>
        ) : scenarios.data && scenarios.data.items.length > 0 ? (
          <div className="mt-4 overflow-x-auto">
            <table className="w-full min-w-[620px] text-left text-sm">
              <thead>
                <tr className="border-b border-slate-200 text-xs font-medium text-slate-500">
                  <th scope="col" className="pb-2 pr-4 font-medium">
                    Дата
                  </th>
                  <th scope="col" className="pb-2 pr-4 font-medium">
                    Популяция
                  </th>
                  <th scope="col" className="pb-2 pr-4 font-medium">
                    Участие
                  </th>
                  <th scope="col" className="pb-2 pr-4 font-medium">
                    Чистый эффект
                  </th>
                  <th scope="col" className="pb-2 font-medium">
                    ROI
                  </th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {scenarios.data.items.map((item) => (
                  <tr key={item.id}>
                    <td className="py-2.5 pr-4">
                      <Link
                        href={`/insurer/scenarios/${item.id}`}
                        className="font-medium text-brand-700 underline underline-offset-2"
                      >
                        <span className="sr-only">Открыть сценарий от </span>
                        {formatDate(item.created_at)}
                      </Link>
                    </td>
                    <td className="py-2.5 pr-4 tabular-nums text-slate-700">
                      {formatNumber(item.target_population)}
                    </td>
                    <td className="py-2.5 pr-4 tabular-nums text-slate-600">
                      {formatPercent(item.participation_rate)}
                    </td>
                    <td className="py-2.5 pr-4 font-medium tabular-nums text-slate-900">
                      {formatScenarioRub(item.net_financial_effect_rub)}
                    </td>
                    <td className="py-2.5 tabular-nums text-slate-600">
                      {formatRoi(item.roi)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <p className="mt-4 text-sm text-slate-500">
            Сохранённых сценариев пока нет.
          </p>
        )}
      </Card>
    </div>
  );
}
