import { useEffect, useState } from "react";
import { NavLink, Outlet, useLocation } from "react-router-dom";
import { BarChart3, CalendarDays, Home, List, Menu, Receipt, Settings2, Wallet } from "lucide-react";
import type { LucideIcon } from "lucide-react";
import { AppSwitcher } from "./AppSwitcher";
import type { AppMode } from "./AppSwitcher";
import { Brand } from "./Brand";
import { ThemeToggle } from "./ThemeToggle";
import { cn } from "./ui";
import { useAuth } from "../lib/auth";

type NavItem = {
  to: string;
  label: string;
  icon: LucideIcon;
  end: boolean;
  activeWhen?: (pathname: string) => boolean;
};

function matchesPrefix(pathname: string, prefixes: string[]): boolean {
  return prefixes.some((prefix) => pathname === prefix || pathname.startsWith(`${prefix}/`));
}

const breedingItems: NavItem[] = [
  { to: "/", label: "今日", icon: Home, end: true },
  { to: "/sheep", label: "羊群", icon: List, end: false },
  { to: "/calendar", label: "日历", icon: CalendarDays, end: false },
  {
    to: "/more",
    label: "更多",
    icon: Menu,
    end: false,
    activeWhen: (pathname) => matchesPrefix(pathname, ["/more", "/breeding", "/births", "/archive", "/settings"]),
  },
];

const economicsItems: NavItem[] = [
  { to: "/economics", label: "概览", icon: BarChart3, end: true },
  { to: "/economics/transactions", label: "台账", icon: Receipt, end: false },
  { to: "/economics/valuations", label: "估值", icon: Wallet, end: false },
  {
    to: "/economics/more",
    label: "更多",
    icon: Menu,
    end: false,
    activeWhen: (pathname) =>
      matchesPrefix(pathname, ["/economics/more", "/economics/statistics", "/economics/batches", "/economics/settings", "/settings"]),
  },
];

const pageTitles: Record<string, string> = {
  "/": "今日概览",
  "/sheep": "羊群档案",
  "/sheep/new": "添加羊只",
  "/breeding": "配种记录",
  "/breeding/new": "登记配种",
  "/breeding/settings": "繁殖设置",
  "/births": "生产记录",
  "/birth/new": "登记生产",
  "/calendar": "繁殖日历",
  "/archive": "历史档案",
  "/settings": "系统设置",
  "/more": "更多",
  "/economics": "经济概览",
  "/economics/statistics": "经济统计",
  "/economics/transactions": "收支台账",
  "/economics/transactions/new": "记一笔",
  "/economics/valuations": "资产估值",
  "/economics/batches": "批次核算",
  "/economics/settings": "分类与期间",
  "/economics/more": "更多",
};

function pageTitle(pathname: string): string {
  if (pageTitles[pathname]) return pageTitles[pathname];
  if (/^\/sheep\/[^/]+\/edit$/.test(pathname)) return "编辑羊只档案";
  if (/^\/sheep\/[^/]+$/.test(pathname)) return "羊只档案";
  if (/^\/breeding\/[^/]+$/.test(pathname)) return "配种详情";
  if (/^\/births\/[^/]+$/.test(pathname)) return "生产详情";
  if (/^\/economics\/transactions\/[^/]+\/edit$/.test(pathname)) return "编辑交易";
  return "牧记";
}

function appFromPath(pathname: string): AppMode | null {
  if (pathname === "/economics" || pathname.startsWith("/economics/")) return "economics";
  if (pathname === "/settings") return null;
  return "breeding";
}

export function Layout() {
  const { pathname } = useLocation();
  const { user } = useAuth();
  const [selectedApp, setSelectedApp] = useState<AppMode>("breeding");
  const pathApp = appFromPath(pathname);
  const app: AppMode = pathApp ?? selectedApp;
  const items = app === "economics" ? economicsItems : breedingItems;

  useEffect(() => {
    if (pathApp) setSelectedApp(pathApp);
  }, [pathApp]);

  useEffect(() => {
    window.scrollTo(0, 0);
    document.title = `${pageTitle(pathname)} · 牧记`;
  }, [pathname]);

  function selectApp(next: AppMode) {
    setSelectedApp(next);
  }

  return (
    <div className="min-h-full">
      <a
        href="#main-content"
        className="sr-only focus:not-sr-only focus:fixed focus:left-4 focus:top-4 focus:z-[60] focus:rounded-lg focus:bg-primary focus:px-4 focus:py-2 focus:text-sm focus:font-medium focus:text-on-primary"
      >
        跳到主要内容
      </a>

      <header className="sticky top-0 z-40 border-b border-line-subtle bg-canvas/85 backdrop-blur-md">
        <div className="mx-auto flex h-16 w-full max-w-6xl items-center justify-between gap-3 px-4 sm:h-[72px] sm:px-6 lg:px-8">
          <NavLink
            to={app === "economics" ? "/economics" : "/"}
            aria-label={app === "economics" ? "经济概览首页" : "牧记首页"}
            className="rounded-xl"
          >
            <Brand />
          </NavLink>

          <nav className="hidden items-center gap-1 rounded-2xl border border-line bg-surface/80 p-1 shadow-sm md:flex" aria-label="主导航">
            {items.map(({ to, label, icon: Icon, end, activeWhen }) => (
              <NavLink
                key={to}
                to={to}
                end={end}
                className={({ isActive }) =>
                  cn(
                    "flex items-center gap-2 rounded-xl px-3.5 py-2 text-sm font-medium transition-colors",
                    isActive || activeWhen?.(pathname)
                      ? "bg-primary text-on-primary shadow-sm"
                      : "text-muted hover:bg-subtle hover:text-ink",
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
            <ThemeToggle />
            <NavLink
              to="/settings"
              className="hidden items-center gap-2 rounded-xl py-1.5 pl-2 pr-1 text-sm text-muted transition-colors hover:bg-subtle hover:text-ink md:flex"
              aria-label="打开设置"
            >
              <Settings2 className="h-4 w-4" />
              <span className="max-w-20 truncate">{user?.username ?? "管理员"}</span>
              <span className="flex h-8 w-8 items-center justify-center rounded-full bg-brand-100 text-xs font-semibold text-brand-800">
                {(user?.username ?? "管").slice(0, 1)}
              </span>
            </NavLink>
          </div>
        </div>
      </header>

      <main
        id="main-content"
        tabIndex={-1}
        className="page-bottom-space mx-auto w-full max-w-6xl px-4 pt-5 outline-none sm:px-6 sm:pt-7 lg:px-8"
      >
        <div key={pathname} className="page-enter">
          <Outlet />
        </div>
      </main>

      <nav
        className="safe-bottom fixed inset-x-0 bottom-0 z-40 border-t border-line bg-surface/95 shadow-[0_-8px_30px_-24px_rgba(0,0,0,0.35)] backdrop-blur-md md:hidden"
        aria-label="底部导航"
      >
        <div className="mx-auto grid max-w-lg grid-cols-4 px-2 pt-1.5">
          {items.map(({ to, label, icon: Icon, end, activeWhen }) => (
            <NavLink
              key={to}
              to={to}
              end={end}
              className={({ isActive }) => {
                const active = isActive || Boolean(activeWhen?.(pathname));
                return cn(
                  "flex min-h-14 flex-col items-center justify-center gap-0.5 rounded-xl text-[11px] font-medium transition-colors",
                  active ? "text-brand-700" : "text-muted hover:text-ink",
                );
              }}
            >
              {({ isActive }) => {
                const active = isActive || Boolean(activeWhen?.(pathname));
                return (
                  <>
                    <span className={cn("flex h-7 w-12 items-center justify-center rounded-full transition-colors", active && "bg-brand-50")}>
                      <Icon className="h-[19px] w-[19px]" strokeWidth={active ? 2.3 : 1.8} />
                    </span>
                    {label}
                  </>
                );
              }}
            </NavLink>
          ))}
        </div>
      </nav>
    </div>
  );
}
