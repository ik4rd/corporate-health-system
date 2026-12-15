"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { Button } from "@/components/ui/button";
import { Card, CardTitle } from "@/components/ui/card";
import { FieldError, Input, Label } from "@/components/ui/fields";
import { PageHeader } from "@/components/ui/page-header";
import { ErrorState, LoadingState } from "@/components/ui/states";
import { api } from "@/lib/api";
import {
  formatDate,
  formatMeasurement,
  formatRelation,
  formatSex,
} from "@/lib/format";
import type { ProfileUpdate } from "@/lib/types";

const MEASUREMENT_FIELDS = [
  { key: "height_cm", label: "Рост, см", min: 50, max: 250 },
  { key: "weight_kg", label: "Вес, кг", min: 20, max: 400 },
  { key: "waist_cm", label: "Обхват талии, см", min: 30, max: 250 },
] as const;

type MeasurementKey = (typeof MEASUREMENT_FIELDS)[number]["key"];

interface MeasurementForm {
  height_cm: string;
  weight_kg: string;
  waist_cm: string;
}

function toNumber(value: string): number | null {
  const normalized = value.trim().replace(",", ".");
  if (!normalized) {
    return null;
  }
  const number = Number(normalized);
  return Number.isFinite(number) ? number : null;
}

function formFrom(profile: {
  height_cm: number | null;
  weight_kg: number | null;
  waist_cm: number | null;
}): MeasurementForm {
  return {
    height_cm: profile.height_cm === null ? "" : String(profile.height_cm),
    weight_kg: profile.weight_kg === null ? "" : String(profile.weight_kg),
    waist_cm: profile.waist_cm === null ? "" : String(profile.waist_cm),
  };
}

export default function EmployeeProfilePage() {
  const queryClient = useQueryClient();
  const profile = useQuery({
    queryKey: ["employee", "profile"],
    queryFn: api.profile,
  });
  const family = useQuery({
    queryKey: ["employee", "family"],
    queryFn: api.family,
  });
  const [editing, setEditing] = useState(false);
  const [form, setForm] = useState<MeasurementForm>({
    height_cm: "",
    weight_kg: "",
    waist_cm: "",
  });

  const save = useMutation({
    mutationFn: async (): Promise<void> => {
      const payload: ProfileUpdate = {};
      for (const field of MEASUREMENT_FIELDS) {
        const value = toNumber(form[field.key]);
        if (
          value !== null &&
          (value < field.min || value > field.max)
        ) {
          throw new Error(
            `${field.label} — допустимо от ${field.min} до ${field.max}.`,
          );
        }
        payload[field.key] = value;
      }
      await api.updateProfile(payload);
    },
    onSuccess: () => {
      setEditing(false);
      void queryClient.invalidateQueries({ queryKey: ["employee", "profile"] });
    },
  });

  const startEditing = () => {
    if (!profile.data) {
      return;
    }
    setForm(formFrom(profile.data));
    setEditing(true);
  };

  const setField = (key: MeasurementKey, value: string) => {
    setForm((current) => ({ ...current, [key]: value }));
  };

  const current = profile.data;

  return (
    <div>
      <PageHeader title="Профиль" />

      {profile.isLoading ? (
        <LoadingState />
      ) : profile.isError ? (
        <ErrorState error={profile.error} />
      ) : current ? (
        <div className="grid gap-4 lg:grid-cols-2">
          <Card>
            <div className="flex items-center justify-between gap-3">
              <CardTitle>Основные данные</CardTitle>
              {editing ? null : (
                <Button variant="secondary" onClick={startEditing}>
                  Изменить
                </Button>
              )}
            </div>

            {editing ? (
              <div className="mt-4 space-y-3.5">
                {MEASUREMENT_FIELDS.map((field) => (
                  <div key={field.key}>
                    <Label htmlFor={`profile-${field.key}`}>
                      {field.label}
                    </Label>
                    <Input
                      id={`profile-${field.key}`}
                      inputMode="decimal"
                      value={form[field.key]}
                      onChange={(event) =>
                        setField(field.key, event.target.value)
                      }
                    />
                  </div>
                ))}
                <FieldError>{save.error?.message ?? undefined}</FieldError>
                <div className="flex gap-2 border-t border-slate-100 pt-4">
                  <Button
                    disabled={save.isPending}
                    onClick={() => save.mutate()}
                  >
                    {save.isPending ? "Сохраняем…" : "Сохранить"}
                  </Button>
                  <Button
                    variant="ghost"
                    disabled={save.isPending}
                    onClick={() => setEditing(false)}
                  >
                    Отмена
                  </Button>
                </div>
              </div>
            ) : (
              <dl className="mt-4 grid grid-cols-2 gap-x-4 gap-y-3 text-sm">
                {[
                  ["Внешний ID", current.external_id],
                  ["Тип участника", current.member_type],
                  ["Роль", formatRelation(current.relation)],
                  ["Подразделение", current.department ?? "—"],
                  ["Пол", formatSex(current.sex)],
                  ["Возраст", `${current.age_years} лет`],
                  ["Дата рождения", formatDate(current.birth_date)],
                  [
                    "Начало покрытия",
                    formatDate(current.coverage_started_at),
                  ],
                  ["Рост", formatMeasurement(current.height_cm, "см")],
                  ["Вес", formatMeasurement(current.weight_kg, "кг")],
                  [
                    "Обхват талии",
                    formatMeasurement(current.waist_cm, "см"),
                  ],
                ].map(([label, value]) => (
                  <div key={label}>
                    <dt className="text-xs font-medium text-slate-500">
                      {label}
                    </dt>
                    <dd className="mt-0.5 font-medium text-slate-900">
                      {value}
                    </dd>
                  </div>
                ))}
              </dl>
            )}
          </Card>

          <Card>
            <CardTitle>Семья</CardTitle>
            {family.isLoading ? (
              <div className="mt-4">
                <LoadingState />
              </div>
            ) : family.isError ? (
              <div className="mt-4">
                <ErrorState error={family.error} />
              </div>
            ) : family.data && family.data.items.length > 0 ? (
              <ul className="mt-4 divide-y divide-slate-100">
                {family.data.items.map((member) => (
                  <li
                    key={member.id}
                    className="flex items-center justify-between gap-3 py-3"
                  >
                    <div className="min-w-0">
                      <p className="truncate text-sm font-medium text-slate-900">
                        {member.external_id}
                      </p>
                      <p className="mt-0.5 text-xs text-slate-500">
                        {formatRelation(member.relation)} ·{" "}
                        {formatSex(member.sex)} · {member.age_years} лет
                      </p>
                    </div>
                    <span className="shrink-0 text-xs text-slate-500">
                      {member.member_type}
                    </span>
                  </li>
                ))}
              </ul>
            ) : (
              <p className="mt-4 text-sm text-slate-500">
                Нет связанных участников.
              </p>
            )}
          </Card>
        </div>
      ) : null}
    </div>
  );
}
