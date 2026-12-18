import { useQueryClient } from "@tanstack/react-query";
import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from "react";
import type { ReactNode } from "react";
import * as api from "./api/client";
import { UNAUTHORIZED_EVENT } from "./api/client";
import type { User } from "./api/types";

interface AuthContextValue {
  user: User | null;
  loading: boolean;
  setupRequired: boolean;
  offline: boolean;
  signIn: (username: string, password: string) => Promise<void>;
  completeSetup: (username: string, password: string) => Promise<void>;
  signOut: () => Promise<void>;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);
  const [setupRequired, setSetupRequired] = useState(false);
  const [offline, setOffline] = useState(false);
  const queryClient = useQueryClient();
  const mounted = useRef(true);

  useEffect(() => {
    mounted.current = true;
    api
      .setupStatus()
      .then(async (status) => {
        if (!mounted.current) return;
        if (status.offline) {
          setOffline(true);
          setSetupRequired(false);
          setUser({ id: "offline", username: "本机", created_at: new Date(0).toISOString() });
          return;
        }
        setSetupRequired(status.required);
        if (status.required) return;
        const session = await api.refreshSession();
        if (mounted.current) setUser(session?.user ?? null);
      })
      .catch(() => {
        if (mounted.current) setUser(null);
      })
      .finally(() => {
        if (mounted.current) setLoading(false);
      });
    return () => {
      mounted.current = false;
    };
  }, []);

  useEffect(() => {
    function handleUnauthorized() {
      if (offline) return;
      setUser(null);
      setSetupRequired(false);
      queryClient.clear();
    }
    window.addEventListener(UNAUTHORIZED_EVENT, handleUnauthorized);
    return () => window.removeEventListener(UNAUTHORIZED_EVENT, handleUnauthorized);
  }, [offline, queryClient]);

  const signIn = useCallback(
    async (username: string, password: string) => {
      const response = await api.login(username, password);
      setUser(response.user);
      setSetupRequired(false);
      queryClient.clear();
    },
    [queryClient],
  );

  const completeSetup = useCallback(
    async (username: string, password: string) => {
      try {
        const response = await api.setup(username, password);
        setUser(response.user);
        setSetupRequired(false);
        queryClient.clear();
      } catch (err) {
        // Another device finished setup first: fall back to the login page.
        if (err instanceof api.ApiError && err.code === "already_initialized") {
          setSetupRequired(false);
        }
        throw err;
      }
    },
    [queryClient],
  );

  const signOut = useCallback(async () => {
    if (offline) return;
    try {
      await api.logout();
    } finally {
      setUser(null);
      setSetupRequired(false);
      queryClient.clear();
    }
  }, [offline, queryClient]);

  const value = useMemo(
    () => ({ user, loading, setupRequired, offline, signIn, completeSetup, signOut }),
    [user, loading, setupRequired, offline, signIn, completeSetup, signOut],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const context = useContext(AuthContext);
  if (!context) throw new Error("useAuth must be used inside AuthProvider");
  return context;
}
