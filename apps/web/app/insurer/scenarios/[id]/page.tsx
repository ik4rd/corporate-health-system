"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useParams } from "next/navigation";

import { PageHeader } from "@/components/ui/page-header";
import { ErrorState, LoadingState } from "@/components/ui/states";
import { api } from "@/lib/api";
import { formatDateTime } from "@/lib/format";

import { ScenarioResultCard } from "../scenario-result";

export default function SavedScenarioPage() {
  const { id } = useParams<{ id: string }>();
  const scenario = useQuery({
    queryKey: ["insurer", "scenarios", id],
    queryFn: () => api.scenario(encodeURIComponent(id)),
    retry: false,
  });

  return (
    <div>
      <PageHeader
        title="Сохранённый сценарий"
        description={
          scenario.data
            ? `Сохранён ${formatDateTime(scenario.data.created_at)}`
            : undefined
        }
        actions={
          <Link
            href="/insurer/scenarios"
            className="self-center text-[13px] font-medium text-brand-700 hover:underline"
          >
            К списку сценариев
          </Link>
        }
      />
      {scenario.isPending ? (
        <LoadingState />
      ) : scenario.isError ? (
        <ErrorState error={scenario.error} />
      ) : (
        <ScenarioResultCard result={scenario.data} />
      )}
    </div>
  );
}
