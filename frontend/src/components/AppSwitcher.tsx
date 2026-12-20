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
      className="flex h-10 items-center gap-1.5 rounded-full border border-line bg-surface px-3 text-[12px] font-medium text-ink-soft transition-colors hover:border-line-strong hover:bg-subtle hover:text-ink"
    >
      <ArrowLeftRight className="h-3.5 w-3.5 text-muted" />
      <span>{current.label}</span>
    </button>
  );
}
