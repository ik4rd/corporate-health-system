"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";

import { Icon } from "@/components/icons";
import { Button } from "@/components/ui/button";
import { Label, Select } from "@/components/ui/fields";
import { api } from "@/lib/api";
import { SYNTHETIC_DATA_CONFIG } from "@/lib/config";
import { formatNumber } from "@/lib/format";
import type {
  EmployeeSyntheticResponse,
  EmployerSyntheticResponse,
  InsurerSyntheticResponse,
  Role,
} from "@/lib/types";

type MutationResult =
  | { role: "EMPLOYEE"; data: EmployeeSyntheticResponse }
  | { role: "EMPLOYER"; data: EmployerSyntheticResponse }
  | { role: "INSURER"; data: InsurerSyntheticResponse };

function ResultSummary({ result }: { result: MutationResult }) {
  if (result.role === "EMPLOYEE") {
    return (
      <dl className="mt-5 space-y-1.5 rounded-lg border border-emerald-200 bg-emerald-50 p-3 text-sm text-emerald-900">
        <div className="flex justify-between gap-3">
          <dt>Профиль и анкета</dt>
          <dd className="font-medium">Обновлены</dd>
        </div>
        <div className="flex justify-between gap-3">
          <dt>Активность</dt>
          <dd className="font-medium tabular-nums">
            {result.data.wearable_days} дн.
          </dd>
        </div>
        <div className="flex justify-between gap-3">
          <dt>Наблюдения</dt>
          <dd className="font-medium tabular-nums">
            {result.data.observations}
          </dd>
        </div>
        <div className="flex justify-between gap-3">
          <dt>FINDRISC</dt>
          <dd className="font-medium tabular-nums">
            {result.data.risk.score ?? "—"} ·{" "}
            {result.data.risk.risk_level_text ??
              result.data.risk.risk_level ??
              "—"}
          </dd>
        </div>
      </dl>
    );
  }
  if (result.role === "EMPLOYER") {
    return (
      <dl className="mt-5 space-y-1.5 rounded-lg border border-emerald-200 bg-emerald-50 p-3 text-sm text-emerald-900">
        <div className="flex justify-between gap-3">
          <dt>Сотрудников добавлено</dt>
          <dd className="font-medium tabular-nums">
            {result.data.employees_created}
          </dd>
        </div>
        <div className="flex justify-between gap-3">
          <dt>Анкет</dt>
          <dd className="font-medium tabular-nums">
            {result.data.surveys_created}
          </dd>
        </div>
        <div className="flex justify-between gap-3">
          <dt>Оценок FINDRISC</dt>
          <dd className="font-medium tabular-nums">
            {result.data.assessments_calculated}
          </dd>
        </div>
        <div className="flex justify-between gap-3">
          <dt>Дней активности</dt>
          <dd className="font-medium tabular-nums">
            {formatNumber(result.data.wearable_days)}
          </dd>
        </div>
        <div className="flex justify-between gap-3">
          <dt>Наблюдений</dt>
          <dd className="font-medium tabular-nums">
            {formatNumber(result.data.observations)}
          </dd>
        </div>
      </dl>
    );
  }
  return (
    <dl className="mt-5 space-y-1.5 rounded-lg border border-emerald-200 bg-emerald-50 p-3 text-sm text-emerald-900">
      <div className="flex justify-between gap-3">
        <dt>Сценариев создано</dt>
        <dd className="font-medium tabular-nums">
          {result.data.scenarios_created}
        </dd>
      </div>
    </dl>
  );
}

export function DemoDataPanel({ role }: { role: Role }) {
  const meta = useQuery({ queryKey: ["meta"], queryFn: api.meta });
  const queryClient = useQueryClient();
  const config = SYNTHETIC_DATA_CONFIG.roles[role];
  const [open, setOpen] = useState(false);
  const [amount, setAmount] = useState(config.default ?? config.options?.[0] ?? 0);

  useEffect(() => {
    if (!open) {
      return;
    }
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        setOpen(false);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [open]);

  const mutation = useMutation({
    mutationFn: async (): Promise<MutationResult> => {
      if (role === "EMPLOYEE") {
        return { role, data: await api.generateEmployeeData() };
      }
      if (role === "EMPLOYER") {
        return { role, data: await api.generateEmployerData(amount) };
      }
      return { role, data: await api.generateInsurerData(amount) };
    },
    onSuccess: () => {
      void queryClient.invalidateQueries();
    },
  });

  if (!meta.data?.demo_mode) {
    return null;
  }

  const close = () => {
    setOpen(false);
    mutation.reset();
  };

  return (
    <>
      <Button
        variant="secondary"
        className="h-8 px-2.5 text-[13px]"
        aria-label={SYNTHETIC_DATA_CONFIG.title}
        onClick={() => setOpen(true)}
      >
        <Icon name="info" className="h-4 w-4" />
        <span className="hidden lg:inline">Синтетические данные</span>
        <span className="lg:hidden">Данные</span>
      </Button>

      {open ? (
        <div className="fixed inset-0 z-50 flex justify-end">
          <button
            type="button"
            aria-label="Закрыть панель"
            className="absolute inset-0 bg-slate-900/20"
            onClick={close}
          />
          <div
            role="dialog"
            aria-modal="true"
            aria-label={SYNTHETIC_DATA_CONFIG.title}
            className="relative flex h-full w-full max-w-md flex-col border-l border-slate-200 bg-white"
          >
            <div className="flex items-center justify-between gap-3 border-b border-slate-200 px-5 py-4">
              <h2 className="text-sm font-semibold text-slate-900">
                {SYNTHETIC_DATA_CONFIG.title}
              </h2>
              <Button variant="ghost" className="px-2.5" onClick={close}>
                Закрыть
              </Button>
            </div>
            <div className="flex-1 overflow-y-auto px-5 py-5">
              <p className="text-sm leading-relaxed text-slate-600">
                {config.description}
              </p>

              {config.options ? (
                <div className="mt-5">
                  <Label htmlFor="synthetic-amount">{config.fieldLabel}</Label>
                  <Select
                    id="synthetic-amount"
                    value={String(amount)}
                    onChange={(event) => setAmount(Number(event.target.value))}
                  >
                    {config.options.map((option) => (
                      <option key={option} value={option}>
                        {option}
                      </option>
                    ))}
                  </Select>
                </div>
              ) : null}

              <Button
                className="mt-5 w-full"
                disabled={mutation.isPending}
                onClick={() => mutation.mutate()}
              >
                {mutation.isPending ? config.pending : config.action}
              </Button>

              {mutation.error ? (
                <p
                  role="alert"
                  className="mt-4 rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-sm text-rose-700"
                >
                  {mutation.error.message}
                </p>
              ) : null}

              {mutation.data ? (
                <div role="status">
                  <ResultSummary result={mutation.data} />
                </div>
              ) : null}
            </div>
          </div>
        </div>
      ) : null}
    </>
  );
}
