import { useLocation, useNavigate } from "react-router-dom";
import { cn } from "./ui";

export type AppMode = "breeding" | "economics";

export const appOptions = [
  { id: "breeding" as const, label: "繁育记录", to: "/" },
  { id: "economics" as const, label: "经济统计", to: "/economics" },
];

export function AppSwitcher({ app, onSelect }: { app: AppMode; onSelect: (app: AppMode) => void }) {
  const navigate = useNavigate();
  const location = useLocation();

  function select(next: AppMode, to: string) {
    onSelect(next);
    if (next === app && location.pathname === to) return;
    navigate(to);
  }

  return (
    <div role="group" aria-label="切换应用" className="flex items-center rounded-full bg-white/80 p-1 ring-1 ring-stone-200/80">
      {appOptions.map(({ id, label, to }) => {
        const active = app === id;
        return (
          <button
            key={id}
            type="button"
            onClick={() => select(id, to)}
            aria-pressed={active}
            className={cn(
              "rounded-full px-2.5 py-1.5 text-[11px] font-medium transition sm:text-xs",
              active ? "bg-brand-700 text-white shadow-sm" : "text-stone-500 hover:bg-stone-100 hover:text-stone-900",
            )}
          >
            {label}
          </button>
        );
      })}
    </div>
  );
}
