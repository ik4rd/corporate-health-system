"use client";

import { useQueryClient } from "@tanstack/react-query";
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react";

import { api, onSessionExpired } from "@/lib/api";
import type { Me, Role } from "@/lib/types";

interface AuthContextValue {
  me: Me | null;
  loading: boolean;
  login: (email: string, password: string) => Promise<Me>;
  demoLogin: (role: Role) => Promise<Me>;
  logout: () => Promise<void>;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const queryClient = useQueryClient();
  const [me, setMe] = useState<Me | null>(null);
  const [loading, setLoading] = useState(true);

  const setSession = useCallback(
    (current: Me | null) => {
      queryClient.clear();
      setMe(current);
    },
    [queryClient],
  );

  useEffect(() => {
    let active = true;
    const unsubscribe = onSessionExpired(() => setSession(null));
    void api
      .me()
      .catch(() => null)
      .then((current) => {
        if (active) {
          setSession(current);
          setLoading(false);
        }
      });
    return () => {
      active = false;
      unsubscribe();
    };
  }, [setSession]);

  const login = useCallback(
    async (email: string, password: string) => {
      const current = await api.login(email, password);
      setSession(current);
      return current;
    },
    [setSession],
  );

  const demoLogin = useCallback(
    async (role: Role) => {
      const current = await api.demoLogin(role);
      setSession(current);
      return current;
    },
    [setSession],
  );

  const logout = useCallback(async () => {
    await api.logout();
    setSession(null);
  }, [setSession]);

  const value = useMemo(
    () => ({ me, loading, login, demoLogin, logout }),
    [me, loading, login, demoLogin, logout],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error("useAuth must be used inside AuthProvider");
  }
  return context;
}
