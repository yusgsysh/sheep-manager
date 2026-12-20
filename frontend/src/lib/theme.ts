import { useSyncExternalStore } from "react";

export type ThemePreference = "system" | "light" | "dark";
export type ResolvedTheme = "light" | "dark";

const STORAGE_KEY = "sheep-manager.theme";
const listeners = new Set<() => void>();
let mediaQuery: MediaQueryList | null = null;
let preference: ThemePreference = "system";

function isPreference(value: unknown): value is ThemePreference {
  return value === "system" || value === "light" || value === "dark";
}

function readStoredPreference(): ThemePreference {
  if (typeof window === "undefined") return "system";
  try {
    const stored = window.localStorage.getItem(STORAGE_KEY);
    return isPreference(stored) ? stored : "system";
  } catch {
    return "system";
  }
}

function systemPrefersDark(): boolean {
  return typeof window !== "undefined" && window.matchMedia("(prefers-color-scheme: dark)").matches;
}

export function resolveTheme(value: ThemePreference): ResolvedTheme {
  if (value === "system") return systemPrefersDark() ? "dark" : "light";
  return value;
}

function applyTheme(): void {
  if (typeof document === "undefined") return;
  const resolved = resolveTheme(preference);
  const root = document.documentElement;
  root.classList.toggle("dark", resolved === "dark");
  root.style.colorScheme = resolved;
  const meta = document.querySelector('meta[name="theme-color"]');
  if (meta) meta.setAttribute("content", resolved === "dark" ? "#0f1511" : "#244436");
}

function emit(): void {
  for (const listener of listeners) listener();
}

/** Call once before rendering so the React tree matches the boot script. */
export function initTheme(): void {
  preference = readStoredPreference();
  applyTheme();
  if (typeof window !== "undefined" && !mediaQuery) {
    mediaQuery = window.matchMedia("(prefers-color-scheme: dark)");
    mediaQuery.addEventListener("change", () => {
      if (preference !== "system") return;
      applyTheme();
      emit();
    });
  }
}

export function setThemePreference(next: ThemePreference): void {
  preference = isPreference(next) ? next : "system";
  try {
    window.localStorage.setItem(STORAGE_KEY, preference);
  } catch {
    // Private browsing or blocked storage: keep the in-memory preference.
  }
  applyTheme();
  emit();
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

function snapshot(): ThemePreference {
  return preference;
}

export function useTheme() {
  const current = useSyncExternalStore(subscribe, snapshot, snapshot);
  return {
    preference: current,
    resolved: resolveTheme(current),
    setPreference: setThemePreference,
  };
}
