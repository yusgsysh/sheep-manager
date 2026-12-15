import { useEffect, useRef, useState } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { BarChart3, Check, ChevronDown, Sprout } from "lucide-react";
import { cn } from "./ui";

export type AppMode = "breeding" | "economics";

export const appOptions = [
  {
    id: "breeding" as const,
    label: "繁育记录",
    description: "羊群档案、配种、生产与繁殖日历",
    to: "/",
    icon: Sprout,
  },
  {
    id: "economics" as const,
    label: "经济统计",
    description: "收支台账、资产估值、批次与经营分析",
    to: "/economics",
    icon: BarChart3,
  },
];

export function AppSwitcher({ app, onSelect }: { app: AppMode; onSelect: (app: AppMode) => void }) {
  const [open, setOpen] = useState(false);
  const containerRef = useRef<HTMLDivElement>(null);
  const navigate = useNavigate();
  const location = useLocation();
  const current = appOptions.find((option) => option.id === app) ?? appOptions[0];

  useEffect(() => {
    setOpen(false);
  }, [location.pathname]);

  useEffect(() => {
    if (!open) return;
    function handlePointerDown(event: MouseEvent) {
      if (containerRef.current && !containerRef.current.contains(event.target as Node)) {
        setOpen(false);
      }
    }
    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") setOpen(false);
    }
    document.addEventListener("mousedown", handlePointerDown);
    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("mousedown", handlePointerDown);
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [open]);

  function select(next: AppMode, to: string) {
    setOpen(false);
    onSelect(next);
    if (next === app && location.pathname === to) return;
    navigate(to);
  }

  return (
    <div ref={containerRef} className="relative">
      <button
        type="button"
        onClick={() => setOpen((value) => !value)}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-label={`切换应用，当前：${current.label}`}
        className="flex items-center gap-1.5 rounded-full bg-white/80 px-2.5 py-1.5 text-[11px] font-medium text-stone-500 ring-1 ring-stone-200/80 transition hover:bg-white hover:text-stone-900 sm:text-xs"
      >
        <span className="h-1.5 w-1.5 rounded-full bg-brand-500" />
        <span>{current.label}</span>
        <ChevronDown className={cn("h-3.5 w-3.5 transition-transform", open && "rotate-180")} />
      </button>

      {open && (
        <div
          role="menu"
          aria-label="切换应用"
          className="absolute right-0 top-full z-50 mt-2 w-64 rounded-2xl border border-stone-200/80 bg-white p-1.5 shadow-float"
        >
          {appOptions.map(({ id, label, description, to, icon: Icon }) => (
            <button
              key={id}
              type="button"
              role="menuitemradio"
              aria-checked={app === id}
              onClick={() => select(id, to)}
              className={cn(
                "flex w-full items-start gap-3 rounded-xl px-3 py-2.5 text-left transition",
                app === id ? "bg-brand-50" : "hover:bg-stone-50",
              )}
            >
              <span
                className={cn(
                  "mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-xl ring-1 ring-inset",
                  app === id ? "bg-brand-100 text-brand-700 ring-brand-200" : "bg-stone-50 text-stone-500 ring-stone-100",
                )}
              >
                <Icon className="h-4 w-4" />
              </span>
              <span className="min-w-0 flex-1">
                <span className="block text-sm font-medium text-stone-900">{label}</span>
                <span className="mt-0.5 block text-[11px] leading-4 text-stone-500">{description}</span>
              </span>
              {app === id && <Check className="mt-1 h-4 w-4 shrink-0 text-brand-700" />}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
