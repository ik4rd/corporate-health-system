"use client";

import { Input, Label, Select } from "@/components/ui/fields";
import { AGE_GROUPS, SEX_OPTIONS } from "@/lib/config";
import type { CohortFilters } from "@/lib/types";

export function CohortFiltersBar({
  value,
  onChange,
}: {
  value: CohortFilters;
  onChange: (next: CohortFilters) => void;
}) {
  const update = (key: keyof CohortFilters, next: string) => {
    onChange({ ...value, [key]: next || undefined });
  };

  return (
    <div className="rounded-xl border border-slate-200 bg-white p-4">
      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-5">
        <div>
          <Label htmlFor="filter-department">Подразделение</Label>
          <Input
            id="filter-department"
            placeholder="Например, ИТ"
            value={value.department ?? ""}
            onChange={(event) => update("department", event.target.value)}
          />
        </div>
        <div>
          <Label htmlFor="filter-age">Возраст</Label>
          <Select
            id="filter-age"
            value={value.age_group ?? ""}
            onChange={(event) => update("age_group", event.target.value)}
          >
            <option value="">Все возраста</option>
            {AGE_GROUPS.map((group) => (
              <option key={group.value} value={group.value}>
                {group.label}
              </option>
            ))}
          </Select>
        </div>
        <div>
          <Label htmlFor="filter-sex">Пол</Label>
          <Select
            id="filter-sex"
            value={value.sex ?? ""}
            onChange={(event) => update("sex", event.target.value)}
          >
            <option value="">Все</option>
            {SEX_OPTIONS.map((option) => (
              <option key={option.value} value={option.value}>
                {option.label}
              </option>
            ))}
          </Select>
        </div>
        <div>
          <Label htmlFor="filter-from">С даты</Label>
          <Input
            id="filter-from"
            type="date"
            value={value.from ?? ""}
            onChange={(event) => update("from", event.target.value)}
          />
        </div>
        <div>
          <Label htmlFor="filter-to">По дату</Label>
          <Input
            id="filter-to"
            type="date"
            value={value.to ?? ""}
            onChange={(event) => update("to", event.target.value)}
          />
        </div>
      </div>
    </div>
  );
}
