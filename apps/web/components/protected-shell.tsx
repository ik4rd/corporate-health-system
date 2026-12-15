"use client";

import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState } from "react";

import { useAuth } from "@/components/auth-provider";
import { DemoBanner } from "@/components/demo-banner";
import { DemoDataPanel } from "@/components/demo-data-panel";
import { Icon } from "@/components/icons";
import { Logo } from "@/components/logo";
import { MobileNav, Sidebar } from "@/components/sidebar";
import { Button } from "@/components/ui/button";
import { roleFromPath } from "@/lib/auth";
import { roleHome, roleLabel } from "@/lib/config";
import type { Role } from "@/lib/types";

export function ProtectedShell({
  role,
  children,
}: {
  role: Role;
  children: React.ReactNode;
}) {
  const { me, loading, logout } = useAuth();
  const pathname = usePathname();
  const router = useRouter();
  const [loggingOut, setLoggingOut] = useState(false);
  const [logoutFailed, setLogoutFailed] = useState(false);

  useEffect(() => {
    if (loading) {
      return;
    }
    if (!me) {
      router.replace("/login");
      return;
    }
    if (me.role !== role) {
      router.replace(roleHome(me.role));
    }
  }, [loading, me, role, router]);

  const handleLogout = async () => {
    setLoggingOut(true);
    setLogoutFailed(false);
    try {
      await logout();
    } catch {
      setLogoutFailed(true);
    } finally {
      setLoggingOut(false);
    }
  };

  if (loading || !me || me.role !== role || roleFromPath(pathname) !== role) {
    return (
      <div className="flex min-h-screen flex-col items-center justify-center gap-3 bg-canvas">
        <Logo className="h-10 w-10" />
        <p className="text-sm text-slate-500">Проверяем доступ…</p>
      </div>
    );
  }

  return (
    <div className="flex min-h-screen bg-canvas">
      <Sidebar me={me} pathname={pathname} />
      <div className="flex min-w-0 flex-1 flex-col">
        <DemoBanner />
        <header className="flex items-center justify-between gap-3 border-b border-slate-200 bg-white px-4 py-2.5 md:px-6">
          <div className="flex items-center gap-2 md:hidden">
            <Logo className="h-7 w-7" />
            <span className="text-sm font-semibold text-slate-900">
              Wellora
            </span>
          </div>
          <span className="hidden text-sm text-slate-500 md:block">
            {roleLabel(me.role)} · {me.organization.name}
          </span>
          <div className="flex items-center gap-2 sm:gap-3">
            <span className="hidden max-w-[220px] truncate text-[13px] text-slate-500 sm:block">
              {me.email}
            </span>
            <DemoDataPanel role={role} />
            <Button
              variant="ghost"
              className="px-2.5"
              disabled={loggingOut}
              onClick={handleLogout}
            >
              <Icon name="logout" className="h-4 w-4" />
              {loggingOut ? "Выходим…" : "Выйти"}
            </Button>
          </div>
        </header>
        {logoutFailed ? (
          <p
            role="alert"
            className="border-b border-rose-200 bg-rose-50 px-4 py-2 text-sm text-rose-800 md:px-6"
          >
            Не удалось выйти. Попробуйте ещё раз.
          </p>
        ) : null}
        <MobileNav me={me} pathname={pathname} />
        <main id="main" className="flex-1 px-4 py-5 md:px-6 md:py-6">
          <div className="mx-auto w-full max-w-6xl">{children}</div>
        </main>
      </div>
    </div>
  );
}
