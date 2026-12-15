import { cn } from "@/lib/cn";
import { riskLevelTone } from "@/lib/config";

export function RiskBadge({
  level,
  label,
  className,
}: {
  level: string | null | undefined;
  label?: string | null;
  className?: string;
}) {
  return (
    <span
      className={cn(
        "inline-flex items-center whitespace-nowrap rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset",
        riskLevelTone(level),
        className,
      )}
    >
      {label ?? level ?? "Нет данных"}
    </span>
  );
}
