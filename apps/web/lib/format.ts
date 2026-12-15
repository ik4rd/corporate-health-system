function toDate(value: string | null | undefined): Date | null {
  if (!value) {
    return null;
  }
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? null : date;
}

export function formatDate(value: string | null | undefined): string {
  const date = toDate(value);
  if (!date) {
    return "—";
  }
  return date.toLocaleDateString("ru-RU", {
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
    timeZone: "UTC",
  });
}

export function formatDateTime(value: string | null | undefined): string {
  const date = toDate(value);
  if (!date) {
    return "—";
  }
  return date.toLocaleString("ru-RU", {
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    timeZone: "UTC",
  });
}

export function formatNumber(
  value: number | null | undefined,
  digits?: number,
): string {
  if (value === null || value === undefined) {
    return "—";
  }
  return value.toLocaleString("ru-RU", {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits ?? 3,
  });
}

export function formatPercent(
  rate: number | null | undefined,
  digits = 1,
): string {
  if (rate === null || rate === undefined) {
    return "—";
  }
  return `${formatNumber(rate * 100, digits)}%`;
}

export function formatRub(
  value: string | number | null | undefined,
  digits = 0,
): string {
  if (value === null || value === undefined || value === "") {
    return "—";
  }
  const numeric = typeof value === "number" ? value : Number(value);
  return Number.isNaN(numeric) ? "—" : `${formatNumber(numeric, digits)} ₽`;
}

export function formatMonth(value: string): string {
  const date = toDate(`${value}-01T00:00:00Z`);
  if (!date) {
    return value;
  }
  return date.toLocaleDateString("ru-RU", {
    month: "short",
    year: "numeric",
    timeZone: "UTC",
  });
}

export function formatSex(value: string): string {
  return value === "MALE" ? "Мужской" : "Женский";
}

export function formatRelation(value: string): string {
  switch (value) {
    case "SELF":
      return "Сотрудник";
    case "SPOUSE":
      return "Супруг(а)";
    case "CHILD":
      return "Ребёнок";
    default:
      return "Другой родственник";
  }
}

export function formatMeasurement(value: number | null, unit: string): string {
  return value === null ? "Не указано" : `${formatNumber(value)} ${unit}`;
}

export function formatRoi(value: string | null | undefined): string {
  if (!value) {
    return "—";
  }
  const numeric = Number(value);
  return Number.isNaN(numeric) ? "—" : formatPercent(numeric, 1);
}
