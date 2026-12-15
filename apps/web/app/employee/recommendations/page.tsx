"use client";

import { useQuery } from "@tanstack/react-query";

import { Card } from "@/components/ui/card";
import { PageHeader } from "@/components/ui/page-header";
import { EmptyState, ErrorState, LoadingState } from "@/components/ui/states";
import { api } from "@/lib/api";
import { priorityLabel } from "@/lib/config";
import { formatDate } from "@/lib/format";

const priorityDot: Record<string, string> = {
  HIGH: "bg-rose-500",
  MEDIUM: "bg-amber-400",
  LOW: "bg-slate-300",
};

export default function EmployeeRecommendationsPage() {
  const recommendations = useQuery({
    queryKey: ["employee", "recommendations"],
    queryFn: api.recommendations,
  });

  return (
    <div>
      <PageHeader title="Рекомендации" />

      {recommendations.isLoading ? (
        <LoadingState />
      ) : recommendations.isError ? (
        <ErrorState error={recommendations.error} />
      ) : recommendations.data && recommendations.data.items.length > 0 ? (
        <div className="grid gap-3 md:grid-cols-2">
          {recommendations.data.items.map((item) => (
            <Card key={item.id} className="p-4">
              <div className="flex items-start justify-between gap-3">
                <h2 className="text-sm font-semibold text-slate-900">
                  {item.title_ru}
                </h2>
                <span className="flex shrink-0 items-center gap-1.5 text-xs text-slate-500">
                  <span
                    className={`h-1.5 w-1.5 rounded-full ${priorityDot[item.priority] ?? priorityDot.LOW}`}
                  />
                  {priorityLabel(item.priority)}
                </span>
              </div>
              <p className="mt-2 text-sm leading-relaxed text-slate-600">
                {item.body_ru}
              </p>
              <p className="mt-3 text-xs text-slate-400">
                {formatDate(item.created_at)}
              </p>
            </Card>
          ))}
        </div>
      ) : (
        <EmptyState
          title="Рекомендаций пока нет"
          description="Появятся после расчёта оценки."
        />
      )}
    </div>
  );
}
