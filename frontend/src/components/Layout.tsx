import { useEffect, useState } from "react";
import { NavLink, Outlet, useLocation } from "react-router-dom";
import { BarChart3, CalendarDays, Home, List, Menu, Receipt, Settings2, Wallet } from "lucide-react";
import type { LucideIcon } from "lucide-react";
import { AppSwitcher } from "./AppSwitcher";
import type { AppMode } from "./AppSwitcher";
import { Brand } from "./Brand";
import { cn } from "./ui";
import { useAuth } from "../lib/auth";

const APP_STORAGE_KEY = "sheep-manager:app";

type NavItem = {
  to: string;
  label: string;
  icon: LucideIcon;
  end: boolean;
};

const breedingItems: NavItem[] = [
  { to: "/", label: "今日", icon: Home, end: true },
  { to: "/sheep", label: "羊群", icon: List, end: false },
  { to: "/calendar", label: "日历", icon: CalendarDays, end: false },
  { to: "/more", label: "更多", icon: Menu, end: false },
];

const economicsItems: NavItem[] = [
  { to: "/economics", label: "概览", icon: BarChart3, end: true },
  { to: "/economics/transactions", label: "台账", icon: Receipt, end: false },
  { to: "/economics/valuations", label: "估值", icon: Wallet, end: false },
  { to: "/economics/more", label: "更多", icon: Menu, end: false },
];

const pageTitles: Record<string, string> = {
  "/": "今日概览",
  "/sheep": "羊群档案",
  "/sheep/new": "添加羊只",
  "/breeding": "配种记录",
  "/breeding/new": "登记配种",
  "/births": "生产记录",
  "/birth/new": "登记生产",
  "/calendar": "繁殖日历",
  "/archive": "历史档案",
  "/settings": "设置",
  "/more": "更多",
  "/economics": "经济统计",
  "/economics/transactions": "收支台账",
  "/economics/transactions/new": "记一笔",
  "/economics/valuations": "资产估值",
  "/economics/batches": "批次核算",
  "/economics/settings": "分类与期间",
  "/economics/more": "更多",
};

function readStoredApp(): AppMode {
  try {
    return window.localStorage.getItem(APP_STORAGE_KEY) === "economics" ? "economics" : "breeding";
  } catch {
    return "breeding";
  }
}

function appFromPath(pathname: string): AppMode | null {
  if (pathname === "/economics" || pathname.startsWith("/economics/")) return "economics";
  if (pathname === "/settings") return null;
  return "breeding";
}

export function Layout() {
  const { pathname } = useLocation();
  const { user } = useAuth();
  const [storedApp, setStoredApp] = useState<AppMode>(readStoredApp);
  const pathApp = appFromPath(pathname);
  const app: AppMode = pathApp ?? storedApp;
  const items = app === "economics" ? economicsItems : breedingItems;

  useEffect(() => {
    if (!pathApp) return;
    setStoredApp(pathApp);
    try {
      window.localStorage.setItem(APP_STORAGE_KEY, pathApp);
    } catch {
      // Storage may be unavailable (for example, private mode); path-based detection still works.
    }
  }, [pathApp]);

  useEffect(() => {
    window.scrollTo(0, 0);
    const title = pageTitles[pathname] ?? (pathname.includes("/edit") ? "编辑档案" : "档案详情");
    document.title = `${title} · 牧记`;
  }, [pathname]);

  function selectApp(next: AppMode) {
    setStoredApp(next);
    try {
      window.localStorage.setItem(APP_STORAGE_KEY, next);
    } catch {
      // Ignore storage failures; navigation still switches the app.
    }
  }

  return (
    <div className="min-h-full">
      <header className="sticky top-0 z-40 border-b border-stone-200/70 bg-canvas/85 backdrop-blur-xl">
        <div className="mx-auto flex h-16 w-full max-w-6xl items-center justify-between gap-3 px-4 sm:h-[72px] sm:px-6 lg:px-8">
          <NavLink to={app === "economics" ? "/economics" : "/"} aria-label={app === "economics" ? "经济统计首页" : "牧记首页"} className="rounded-xl">
            <Brand />
          </NavLink>

          <nav className="hidden items-center gap-1 rounded-2xl border border-stone-200/80 bg-white/70 p-1 shadow-sm md:flex" aria-label="主导航">
            {items.map(({ to, label, icon: Icon, end }) => (
              <NavLink
                key={to}
                to={to}
                end={end}
                className={({ isActive }) =>
                  cn(
                    "flex items-center gap-2 rounded-xl px-3.5 py-2 text-sm font-medium transition-colors",
                    isActive ? "bg-brand-700 text-white shadow-sm" : "text-stone-500 hover:bg-stone-100 hover:text-stone-900",
                  )
                }
              >
                <Icon className="h-4 w-4" />
                {label}
              </NavLink>
            ))}
          </nav>

          <div className="flex items-center gap-2">
            <AppSwitcher app={app} onSelect={selectApp} />
            <NavLink
              to="/settings"
              className="hidden items-center gap-2 rounded-xl py-1.5 pl-2 pr-1 text-sm text-stone-500 transition hover:bg-white hover:text-stone-900 md:flex"
              aria-label="打开设置"
            >
              <Settings2 className="h-4 w-4" />
              <span className="max-w-20 truncate">{user?.username ?? "管理员"}</span>
              <span className="flex h-8 w-8 items-center justify-center rounded-full bg-brand-100 text-xs font-semibold text-brand-700">
                {(user?.username ?? "管").slice(0, 1)}
              </span>
            </NavLink>
          </div>
        </div>
      </header>

      <main className="mx-auto w-full max-w-6xl px-4 pt-5 page-bottom-space sm:px-6 sm:pt-7 lg:px-8">
        <div key={pathname} className="page-enter">
          <Outlet />
        </div>
      </main>

      <nav
        className="safe-bottom fixed inset-x-0 bottom-0 z-40 border-t border-stone-200/80 bg-white/92 shadow-[0_-8px_30px_-24px_rgba(30,57,47,0.4)] backdrop-blur-xl md:hidden"
        aria-label="底部导航"
      >
        <div className="mx-auto grid max-w-lg grid-cols-4 px-2 pt-1.5">
          {items.map(({ to, label, icon: Icon, end }) => (
            <NavLink
              key={to}
              to={to}
              end={end}
              className={({ isActive }) =>
                cn(
                  "flex min-h-14 flex-col items-center justify-center gap-0.5 rounded-xl text-[11px] font-medium transition-colors",
                  isActive ? "text-brand-700" : "text-stone-400 hover:text-stone-700",
                )
              }
            >
              {({ isActive }) => (
                <>
                  <span className={cn("flex h-7 w-12 items-center justify-center rounded-full transition-colors", isActive && "bg-brand-100")}>
                    <Icon className="h-[19px] w-[19px]" strokeWidth={isActive ? 2.3 : 1.8} />
                  </span>
                  {label}
                </>
              )}
            </NavLink>
          ))}
        </div>
      </nav>
    </div>
  );
}
