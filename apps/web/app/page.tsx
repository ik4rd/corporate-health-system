"use client";

import { useRouter } from "next/navigation";
import { useEffect } from "react";

import { useAuth } from "@/components/auth-provider";
import { Logo } from "@/components/logo";
import { roleHome } from "@/lib/config";

export default function HomePage() {
  const { me, loading } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (loading) {
      return;
    }
    router.replace(me ? roleHome(me.role) : "/login");
  }, [loading, me, router]);

  return (
    <div className="flex min-h-screen flex-col items-center justify-center gap-3 bg-canvas">
      <Logo className="h-12 w-12" />
      <p className="text-sm text-slate-500">Загружаем Wellora…</p>
    </div>
  );
}
