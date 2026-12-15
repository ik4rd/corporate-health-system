import { Icon } from "@/components/icons";

export function DemoBanner() {
  return (
    <div className="flex items-center gap-2 border-b border-amber-200 bg-amber-50 px-4 py-1.5 text-xs text-amber-900 md:px-6">
      <Icon name="info" className="h-3.5 w-3.5 shrink-0 text-amber-600" />
      <p className="min-w-0 truncate">
        <span className="font-semibold">Демо-режим.</span> Показаны синтетические данные.
      </p>
    </div>
  );
}
