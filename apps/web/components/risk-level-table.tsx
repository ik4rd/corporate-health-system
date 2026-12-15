"use client";

import { useQuery } from "@tanstack/react-query";

import { api } from "@/lib/api";
import { formatNumber, formatPercent } from "@/lib/format";
import type { Distribution, RiskLevelItem } from "@/lib/types";

export function RiskLevelTable({
  items,
  highRisk,
  denominator,
}: {
  items: RiskLevelItem[] | null;
  highRisk?: Distribution["high_risk"];
  denominator?: number;
}) {
  const meta = useQuery({ queryKey: ["meta"], queryFn: api.meta });

  if (items === null) {
    const threshold = meta.data?.min_cohort_size ?? 10;
    return (
      <div className="rounded-lg border border-slate-200 bg-slate-50 p-4">
        <p className="text-sm font-medium text-slate-800">
          Детализация по уровням скрыта
        </p>
        <p className="mt-1 text-sm text-slate-500">
          Группы меньше {threshold} человек не раскрываются.
        </p>
        <dl className="mt-3 space-y-1.5 border-t border-slate-200 pt-3 text-sm">
          <div className="flex items-baseline justify-between gap-3">
            <dt className="text-slate-600">Высокий и очень высокий риск</dt>
            <dd className="font-semibold tabular-nums text-slate-900">
              {highRisk
                ? `${formatPercent(highRisk.rate)} · ${formatNumber(highRisk.numerator)} чел.`
                : "—"}
            </dd>
          </div>
          {denominator !== undefined ? (
            <div className="flex items-baseline justify-between gap-3">
              <dt className="text-slate-600">База</dt>
              <dd className="font-medium tabular-nums text-slate-700">
                {formatNumber(denominator)} чел.
              </dd>
            </div>
          ) : null}
        </dl>
      </div>
    );
  }
  return (
    <div className="overflow-x-auto">
      <table className="w-full text-left text-sm">
        <thead>
          <tr className="border-b border-slate-200 text-xs font-medium text-slate-500">
            <th scope="col" className="pb-2 pr-3 font-medium">
              Уровень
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
          {items.map((item) => (
            <tr key={item.risk_level}>
              <td className="py-2.5 pr-3 text-slate-700">
                {item.risk_level_text}
              </td>
              <td className="py-2.5 pr-3 tabular-nums text-slate-600">
                {formatNumber(item.numerator)}
              </td>
              <td className="py-2.5 font-medium tabular-nums text-slate-900">
                {formatPercent(item.rate)}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
