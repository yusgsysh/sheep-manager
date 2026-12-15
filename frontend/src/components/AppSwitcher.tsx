import { useLocation, useNavigate } from "react-router-dom";
import { ArrowLeftRight } from "lucide-react";

export type AppMode = "breeding" | "economics";

export const appOptions = [
  { id: "breeding" as const, label: "繁育记录", to: "/" },
  { id: "economics" as const, label: "经济统计", to: "/economics" },
];

export function AppSwitcher({ app, onSelect }: { app: AppMode; onSelect: (app: AppMode) => void }) {
  const navigate = useNavigate();
  const location = useLocation();
  const current = appOptions.find((option) => option.id === app) ?? appOptions[0];
  const next = appOptions.find((option) => option.id !== app) ?? appOptions[0];

  function toggle() {
    onSelect(next.id);
    if (location.pathname === next.to) return;
    navigate(next.to);
  }

  return (
    <button
      type="button"
      onClick={toggle}
      aria-label={`当前：${current.label}，点击切换到${next.label}`}
      title={`切换到${next.label}`}
      className="flex items-center gap-1.5 rounded-full bg-white/80 px-2.5 py-1.5 text-[11px] font-medium text-stone-500 ring-1 ring-stone-200/80 transition hover:bg-white hover:text-stone-900 sm:text-xs"
    >
      <span className="h-1.5 w-1.5 rounded-full bg-brand-500" />
      <span>{current.label}</span>
      <ArrowLeftRight className="h-3.5 w-3.5" />
    </button>
  );
}
