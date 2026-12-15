"use client";

import {
  Area,
  AreaChart,
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  LabelList,
  Legend,
  Line,
  LineChart,
  ReferenceLine,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";

import { CHARTS, RISK_LEVELS } from "@/lib/config";
import { formatMonth, formatNumber } from "@/lib/format";
import type {
  RiskLevelItem,
  SimulationPoint,
  TrendItem,
  WearableDay,
} from "@/lib/types";

const levelColor = (level: string): string =>
  RISK_LEVELS.find((item) => item.code === level)?.color ??
  CHARTS.riskBar.fallbackColor;

const levelLabel = (level: string): string =>
  RISK_LEVELS.find((item) => item.code === level)?.label ?? level;

function formatCount(value: number): string {
  return formatNumber(value, Number.isInteger(value) ? 0 : 1);
}

function formatTick(value: unknown): string {
  return formatNumber(Number(value), Number.isInteger(Number(value)) ? 0 : 1);
}

function niceAxis(
  values: number[],
  tickCount: number,
): { domain: [number, number]; ticks: number[] } {
  const maxValue = Math.max(
    0,
    ...values.filter((value) => Number.isFinite(value)),
  );
  if (maxValue <= 0) {
    return { domain: [0, 1], ticks: [0, 0.5, 1] };
  }
  const rough = (maxValue * 1.05) / tickCount;
  const exponent = Math.floor(Math.log10(rough));
  const fraction = rough / 10 ** exponent;
  const niceFraction =
    fraction <= 1 ? 1 : fraction <= 2 ? 2 : fraction <= 5 ? 5 : 10;
  const step = niceFraction * 10 ** exponent;
  const upper = Math.ceil((maxValue * 1.05) / step) * step;
  const ticks: number[] = [];
  for (let value = 0; value <= upper + step / 1000; value += step) {
    ticks.push(Math.round(value * 1000) / 1000);
  }
  return {
    domain: [0, ticks[ticks.length - 1] ?? upper],
    ticks,
  };
}

interface TooltipItem {
  name?: string | number;
  value?: unknown;
  color?: string;
  dataKey?: string | number;
  payload?: Record<string, unknown>;
}

function TooltipShell({
  label,
  children,
}: {
  label?: string | number;
  children: React.ReactNode;
}) {
  return (
    <div
      className="rounded-lg border bg-white px-3 py-2 text-xs"
      style={{ border: CHARTS.tooltip.border }}
    >
      {label ? (
        <p
          className="mb-1 font-semibold text-slate-900"
          style={{ fontSize: CHARTS.tooltip.fontSize }}
        >
          {label}
        </p>
      ) : null}
      <div className="space-y-1">{children}</div>
    </div>
  );
}

function TooltipRow({
  color,
  name,
  value,
  detail,
}: {
  color?: string;
  name: string;
  value: string;
  detail?: string;
}) {
  return (
    <div className="flex items-center justify-between gap-4">
      <span className="flex items-center gap-1.5 text-slate-600">
        <span
          className="h-2 w-2 shrink-0 rounded-full"
          style={{ backgroundColor: color }}
        />
        {name}
      </span>
      <span className="font-medium tabular-nums text-slate-900">
        {value}
        {detail ? (
          <span className="ml-1 font-normal text-slate-500">{detail}</span>
        ) : null}
      </span>
    </div>
  );
}

function ChartFrame({
  label,
  height = CHARTS.height,
  children,
}: {
  label: string;
  height?: number;
  children: React.ReactNode;
}) {
  return (
    <div role="img" aria-label={label} className="w-full" style={{ height }}>
      <ResponsiveContainer width="100%" height="100%">
        {children}
      </ResponsiveContainer>
    </div>
  );
}

function DistributionTooltip({
  active,
  payload,
}: {
  active?: boolean;
  payload?: readonly TooltipItem[];
}) {
  if (!active || !payload?.length) {
    return null;
  }
  const row = payload[0];
  const data = row.payload as
    | { name?: string; count?: number; total?: number; value?: number }
    | undefined;
  if (!data) {
    return null;
  }
  return (
    <TooltipShell label={data.name}>
      <TooltipRow
        color={row.color}
        name="Численность"
        value={`${formatNumber(data.count)} чел.`}
        detail={`${formatNumber(data.value, 1)}% от ${formatNumber(data.total)}`}
      />
    </TooltipShell>
  );
}

export function RiskDistributionChart({ items }: { items: RiskLevelItem[] }) {
  const total = items.reduce((sum, item) => sum + item.numerator, 0);
  const data = items.map((item) => ({
    name: item.risk_level_text,
    value: Math.round(item.rate * 1000) / 10,
    count: item.numerator,
    total,
    level: item.risk_level,
  }));
  const axis = niceAxis(
    data.map((item) => item.value),
    CHARTS.distribution.tickCount,
  );

  return (
    <ChartFrame
      label="Распределение сотрудников по уровню риска"
      height={CHARTS.distribution.height}
    >
      <BarChart
        data={data}
        layout="vertical"
        margin={CHARTS.distribution.margin}
        barCategoryGap={6}
      >
        <CartesianGrid
          strokeDasharray={CHARTS.grid.strokeDasharray}
          horizontal={false}
          stroke={CHARTS.grid.stroke}
        />
        <XAxis
          type="number"
          domain={axis.domain}
          ticks={axis.ticks}
          unit="%"
          tick={CHARTS.tick}
          tickLine={false}
          axisLine={false}
          tickFormatter={formatTick}
        />
        <YAxis
          type="category"
          dataKey="name"
          width={CHARTS.distribution.labelWidth}
          tick={CHARTS.tick}
          tickLine={false}
          axisLine={false}
        />
        <Tooltip
          content={<DistributionTooltip />}
          cursor={{ fill: "#f8fafc" }}
        />
        <Bar
          dataKey="value"
          radius={CHARTS.riskBar.radius}
          barSize={CHARTS.riskBar.barSize}
        >
          {data.map((entry) => (
            <Cell key={entry.level} fill={levelColor(entry.level)} />
          ))}
          <LabelList
            dataKey="value"
            position="right"
            formatter={(value: unknown) => `${formatNumber(Number(value), 1)}%`}
            style={{ fontSize: 11, fill: "#475569" }}
          />
        </Bar>
      </BarChart>
    </ChartFrame>
  );
}

function TrendTooltip({
  active,
  payload,
  label,
}: {
  active?: boolean;
  payload?: readonly TooltipItem[];
  label?: string | number;
}) {
  if (!active || !payload?.length) {
    return null;
  }
  const first = payload[0];
  const data = first.payload as
    | {
        denominator?: number | null;
        highRiskCount?: number | null;
      }
    | undefined;
  return (
    <TooltipShell label={label}>
      {payload.map((row) => {
        if (row.value === null || row.value === undefined) {
          return null;
        }
        const isRisk = String(row.dataKey) === "risk";
        const detail =
          isRisk && data?.denominator
            ? `${formatNumber(data.highRiskCount)} из ${formatNumber(data.denominator)}`
            : undefined;
        return (
          <TooltipRow
            key={String(row.dataKey)}
            color={row.color}
            name={String(row.name)}
            value={`${formatNumber(Number(row.value), 1)}%`}
            detail={detail}
          />
        );
      })}
    </TooltipShell>
  );
}

export function TrendChart({ items }: { items: TrendItem[] }) {
  const data = items.map((item) => ({
    month: formatMonth(item.month),
    risk:
      item.suppressed || item.high_risk_rate === null
        ? null
        : Math.round(item.high_risk_rate * 1000) / 10,
    completeness:
      item.suppressed || item.completeness === null
        ? null
        : Math.round(item.completeness * 1000) / 10,
    denominator: item.denominator,
    highRiskCount: item.high_risk_numerator,
  }));
  const riskAxis = niceAxis(
    data
      .map((item) => item.risk)
      .filter((value): value is number => value !== null),
    CHARTS.trend.riskTickCount,
  );

  return (
    <ChartFrame label="Динамика доли высокого риска и полноты данных">
      <LineChart data={data} margin={{ ...CHARTS.margin, right: 0 }}>
        <CartesianGrid
          strokeDasharray={CHARTS.grid.strokeDasharray}
          vertical={false}
          stroke={CHARTS.grid.stroke}
        />
        <XAxis
          dataKey="month"
          tick={CHARTS.tick}
          tickLine={false}
          axisLine={false}
        />
        <YAxis
          yAxisId="risk"
          unit="%"
          domain={riskAxis.domain}
          ticks={riskAxis.ticks}
          tick={CHARTS.tick}
          tickLine={false}
          axisLine={false}
          tickFormatter={formatTick}
        />
        <YAxis
          yAxisId="completeness"
          orientation="right"
          unit="%"
          domain={CHARTS.trend.completenessDomain}
          ticks={CHARTS.trend.completenessTicks}
          tick={CHARTS.tick}
          tickLine={false}
          axisLine={false}
        />
        <Tooltip content={<TrendTooltip />} />
        <Legend
          wrapperStyle={{ fontSize: CHARTS.legend.fontSize }}
          iconSize={CHARTS.legend.iconSize}
        />
        <Line
          yAxisId="risk"
          type="monotone"
          dataKey="risk"
          name={CHARTS.highRiskLine.name}
          stroke={CHARTS.highRiskLine.stroke}
          strokeWidth={CHARTS.highRiskLine.strokeWidth}
          dot={{ r: CHARTS.highRiskLine.dotRadius, strokeWidth: 2 }}
          activeDot={{ r: CHARTS.highRiskLine.dotRadius + 2 }}
          connectNulls={false}
        />
        <Line
          yAxisId="completeness"
          type="monotone"
          dataKey="completeness"
          name={CHARTS.completenessLine.name}
          stroke={CHARTS.completenessLine.stroke}
          strokeWidth={CHARTS.completenessLine.strokeWidth}
          strokeDasharray={CHARTS.completenessLine.strokeDasharray}
          dot={{ r: 2 }}
          activeDot={{ r: 4 }}
          connectNulls={false}
        />
      </LineChart>
    </ChartFrame>
  );
}

function ScenarioTooltip({
  active,
  payload,
  label,
}: {
  active?: boolean;
  payload?: readonly TooltipItem[];
  label?: string | number;
}) {
  if (!active || !payload?.length) {
    return null;
  }
  return (
    <TooltipShell label={label}>
      {payload.map((row) => {
        const data = row.payload as
          | { highCount?: number; moderateCount?: number }
          | undefined;
        const detail =
          String(row.dataKey) === "high"
            ? `${formatCount(Number(data?.highCount ?? 0))} чел.`
            : `${formatCount(Number(data?.moderateCount ?? 0))} чел.`;
        return (
          <TooltipRow
            key={String(row.dataKey)}
            color={row.color}
            name={String(row.name)}
            value={`${formatNumber(Number(row.value), 1)}%`}
            detail={detail}
          />
        );
      })}
    </TooltipShell>
  );
}

export function ScenarioChart({
  items,
  detailAvailable = true,
}: {
  items: SimulationPoint[];
  detailAvailable?: boolean;
}) {
  const data = items.map((point) => {
    const moderate = point.levels.find(
      (level) => level.risk_level === "MODERATE",
    );
    return {
      month: formatMonth(point.month),
      high: Math.round(point.high_risk_rate * 1000) / 10,
      moderate: Math.round((moderate?.rate ?? 0) * 1000) / 10,
      highCount: point.high_risk,
      moderateCount: moderate?.count ?? 0,
    };
  });
  const axis = niceAxis(
    detailAvailable
      ? [
          ...data.map((item) => item.high),
          ...data.map((item) => item.moderate),
        ]
      : data.map((item) => item.high),
    CHARTS.scenario.tickCount,
  );

  return (
    <ChartFrame label="Прогноз динамики риска">
      <LineChart data={data} margin={CHARTS.margin}>
        <CartesianGrid
          strokeDasharray={CHARTS.grid.strokeDasharray}
          vertical={false}
          stroke={CHARTS.grid.stroke}
        />
        <XAxis
          dataKey="month"
          tick={CHARTS.tick}
          tickLine={false}
          axisLine={false}
          minTickGap={24}
        />
        <YAxis
          unit="%"
          domain={axis.domain}
          ticks={axis.ticks}
          tick={CHARTS.tick}
          tickLine={false}
          axisLine={false}
          tickFormatter={formatTick}
        />
        <Tooltip content={<ScenarioTooltip />} />
        <Legend
          wrapperStyle={{ fontSize: CHARTS.legend.fontSize }}
          iconSize={CHARTS.legend.iconSize}
        />
        <Line
          type="monotone"
          dataKey="high"
          name={CHARTS.highRiskLine.name}
          stroke={CHARTS.highRiskLine.stroke}
          strokeWidth={CHARTS.highRiskLine.strokeWidth}
          dot={{ r: CHARTS.scenario.dotRadius, strokeWidth: 2 }}
          activeDot={{ r: CHARTS.scenario.dotRadius + 2 }}
        />
        {detailAvailable ? (
          <Line
            type="monotone"
            dataKey="moderate"
            name={CHARTS.scenario.moderateName}
            stroke={CHARTS.scenario.moderateStroke}
            strokeWidth={2}
            strokeDasharray="4 4"
            dot={{ r: 2.5 }}
            activeDot={{ r: 4 }}
          />
        ) : null}
      </LineChart>
    </ChartFrame>
  );
}

function StepsTooltip({
  active,
  payload,
  label,
}: {
  active?: boolean;
  payload?: readonly TooltipItem[];
  label?: string | number;
}) {
  if (!active || !payload?.length) {
    return null;
  }
  const value = payload[0].value;
  return (
    <TooltipShell label={label}>
      <TooltipRow
        color={CHARTS.stepsArea.stroke}
        name="Шаги"
        value={formatNumber(Number(value))}
      />
    </TooltipShell>
  );
}

export function StepsChart({ items }: { items: WearableDay[] }) {
  const data = items.map((item) => ({
    date: `${item.date.slice(8, 10)}.${item.date.slice(5, 7)}`,
    steps: item.steps,
  }));
  const average =
    data.length > 0
      ? Math.round(
          data.reduce((sum, item) => sum + item.steps, 0) / data.length,
        )
      : 0;

  return (
    <ChartFrame label="Шаги по дням">
      <AreaChart data={data} margin={CHARTS.margin}>
        <defs>
          <linearGradient id="stepsFill" x1="0" y1="0" x2="0" y2="1">
            <stop
              offset="0%"
              stopColor={CHARTS.stepsArea.fillColor}
              stopOpacity={CHARTS.stepsArea.fillTopOpacity}
            />
            <stop
              offset="100%"
              stopColor={CHARTS.stepsArea.fillColor}
              stopOpacity={CHARTS.stepsArea.fillBottomOpacity}
            />
          </linearGradient>
        </defs>
        <CartesianGrid
          strokeDasharray={CHARTS.grid.strokeDasharray}
          vertical={false}
          stroke={CHARTS.grid.stroke}
        />
        <XAxis
          dataKey="date"
          tick={CHARTS.tick}
          tickLine={false}
          axisLine={false}
          minTickGap={CHARTS.stepsMinTickGap}
        />
        <YAxis
          tick={CHARTS.tick}
          tickLine={false}
          axisLine={false}
          tickFormatter={(value: unknown) =>
            Number(value) >= 1000
              ? `${Math.round(Number(value) / 1000)}к`
              : String(value)
          }
        />
        <Tooltip content={<StepsTooltip />} />
        <ReferenceLine
          y={average}
          stroke={CHARTS.stepsArea.averageStroke}
          strokeDasharray={CHARTS.stepsArea.averageStrokeDasharray}
          label={{
            value: `Среднее ${formatNumber(average)}`,
            position: "insideTopRight",
            fontSize: 11,
            fill: "#64748b",
          }}
        />
        <Area
          type="monotone"
          dataKey="steps"
          stroke={CHARTS.stepsArea.stroke}
          strokeWidth={CHARTS.stepsArea.strokeWidth}
          fill="url(#stepsFill)"
          activeDot={{ r: 4 }}
        />
      </AreaChart>
    </ChartFrame>
  );
}
