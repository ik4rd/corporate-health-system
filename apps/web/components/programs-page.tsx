"use client";

import { useQuery } from "@tanstack/react-query";

import { ProgramCard } from "@/components/program-card";
import { PageHeader } from "@/components/ui/page-header";
import { ErrorState, LoadingState } from "@/components/ui/states";
import { api } from "@/lib/api";

export function ProgramsPage({ role }: { role: "EMPLOYER" | "INSURER" }) {
  const isInsurer = role === "INSURER";
  const programs = useQuery({
    queryKey: [role.toLowerCase(), "programs"],
    queryFn: isInsurer ? api.insurerPrograms : api.employerPrograms,
  });

  return (
    <div>
      <PageHeader
        title={
          isInsurer ? "Программы профилактики" : "Профилактические программы"
        }
      />

      {programs.isLoading ? (
        <LoadingState />
      ) : programs.isError ? (
        <ErrorState error={programs.error} />
      ) : programs.data && programs.data.items.length > 0 ? (
        <div className="grid gap-4 md:grid-cols-2">
          {programs.data.items.map((program) => (
            <ProgramCard key={program.id} program={program} role={role} />
          ))}
        </div>
      ) : (
        <p className="text-sm text-slate-500">Программы не найдены.</p>
      )}
    </div>
  );
}
