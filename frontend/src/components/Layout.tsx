import { NavLink, Outlet } from "react-router-dom";
import { CalendarDays, Home, List, Menu } from "lucide-react";
import { cn } from "./ui";

const items = [
  { to: "/", label: "今日", icon: Home, end: true },
  { to: "/sheep", label: "羊群", icon: List, end: false },
  { to: "/calendar", label: "日历", icon: CalendarDays, end: false },
  { to: "/more", label: "更多", icon: Menu, end: false },
];

export function Layout() {
  return (
    <div className="min-h-full">
      <main className="mx-auto w-full max-w-3xl px-4 pt-4 page-bottom-space">
        <Outlet />
      </main>
      <nav className="safe-bottom fixed inset-x-0 bottom-0 z-40 border-t border-slate-200 bg-white/95 backdrop-blur">
        <div className="mx-auto grid max-w-3xl grid-cols-4">
          {items.map(({ to, label, icon: Icon, end }) => (
            <NavLink
              key={to}
              to={to}
              end={end}
              className={({ isActive }) =>
                cn(
                  "flex h-16 flex-col items-center justify-center gap-1 text-xs font-medium transition-colors",
                  isActive ? "text-emerald-700" : "text-slate-500 hover:text-slate-800",
                )
              }
            >
              <Icon className="h-5 w-5" />
              {label}
            </NavLink>
          ))}
        </div>
      </nav>
    </div>
  );
}
