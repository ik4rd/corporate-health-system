"use client";

import { useQuery } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";

import { useAuth } from "@/components/auth-provider";
import { DemoBanner } from "@/components/demo-banner";
import { Logo } from "@/components/logo";
import { Button } from "@/components/ui/button";
import { FieldError, Input, Label } from "@/components/ui/fields";
import { ApiError, api } from "@/lib/api";
import { DEMO_ROLES, roleHome, roleLabel } from "@/lib/config";
import type { Role } from "@/lib/types";

export default function LoginPage() {
  const { me, loading, login, demoLogin } = useAuth();
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState<string | null>(null);
  const meta = useQuery({
    queryKey: ["meta"],
    queryFn: api.meta,
    enabled: !loading && !me,
  });
  const demoMode = meta.isSuccess && meta.data?.demo_mode === true;
  const submitting = loading || pending !== null;

  useEffect(() => {
    if (!loading && me) {
      router.replace(roleHome(me.role));
    }
  }, [loading, me, router]);

  const authenticate = async (
    action: () => Promise<{ role: Role }>,
    key: string,
  ) => {
    if (submitting) return;
    setPending(key);
    setError(null);
    try {
      const current = await action();
      router.replace(roleHome(current.role));
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : err instanceof Error
            ? err.message
            : "Не удалось войти",
      );
      setPending(null);
    }
  };

  return (
    <div className="flex min-h-screen flex-col bg-canvas">
      <DemoBanner />
      <main
        id="main"
        className="flex flex-1 items-center justify-center px-4 py-10"
      >
        <div className="w-full max-w-sm">
          <div className="mb-6 flex items-center justify-center gap-2.5">
            <Logo className="h-9 w-9" />
            <span className="text-lg font-semibold text-slate-900">
              Wellora
            </span>
          </div>
          <div className="rounded-xl border border-slate-200 bg-white p-6">
            <h1 className="text-base font-semibold text-slate-900">
              Вход в платформу
            </h1>

            <form
              className="mt-4 space-y-3.5"
              onSubmit={(event) => {
                event.preventDefault();
                void authenticate(() => login(email.trim(), password), "form");
              }}
            >
              <div>
                <Label htmlFor="email">Email</Label>
                <Input
                  id="email"
                  name="email"
                  type="email"
                  autoComplete="email"
                  spellCheck={false}
                  value={email}
                  onChange={(event) => setEmail(event.target.value)}
                  required
                />
              </div>
              <div>
                <Label htmlFor="password">Пароль</Label>
                <Input
                  id="password"
                  name="password"
                  type="password"
                  autoComplete="current-password"
                  value={password}
                  onChange={(event) => setPassword(event.target.value)}
                  required
                />
              </div>
              <FieldError>{error ?? undefined}</FieldError>
              <Button type="submit" className="w-full" disabled={submitting}>
                {pending === "form" ? "Входим…" : "Войти"}
              </Button>
            </form>

            {demoMode ? (
              <div className="mt-5 border-t border-slate-200 pt-4">
                <p className="text-xs font-medium text-slate-500">
                  Быстрый вход в демо
                </p>
                <div className="mt-2 grid gap-1.5">
                  {DEMO_ROLES.map((item) => (
                    <button
                      key={item.role}
                      type="button"
                      disabled={submitting}
                      onClick={() =>
                        void authenticate(() => demoLogin(item.role), item.role)
                      }
                      className="flex items-center justify-between rounded-lg border border-slate-200 px-3 py-2 text-left transition-colors hover:border-brand-300 hover:bg-brand-50 disabled:opacity-60"
                    >
                      <span className="text-sm font-medium text-slate-800">
                        {roleLabel(item.role)}
                      </span>
                      <span className="text-xs text-slate-500">
                        {item.email}
                      </span>
                    </button>
                  ))}
                </div>
              </div>
            ) : null}
          </div>
          <p className="mt-4 text-center text-[13px] text-slate-500">
            <a
              href="/about-demo"
              className="font-medium text-brand-700 hover:underline"
            >
              О демо-данных
            </a>
          </p>
        </div>
      </main>
    </div>
  );
}
