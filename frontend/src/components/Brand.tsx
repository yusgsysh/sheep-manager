import { cn } from "./ui";

export function SheepMark({ className }: { className?: string }) {
  return (
    <svg className={cn("h-6 w-6", className)} viewBox="0 0 32 32" fill="none" aria-hidden="true">
      <path
        d="M10.2 8.4a4.4 4.4 0 0 1 8.1-1.8 4.8 4.8 0 0 1 7 4.2 4.8 4.8 0 0 1 1.5 8.9A7.2 7.2 0 0 1 20 28h-8a7.2 7.2 0 0 1-6.8-8.9 4.8 4.8 0 0 1 1.5-8.9 4.4 4.4 0 0 1 3.5-1.8Z"
        fill="currentColor"
      />
      <ellipse cx="16" cy="19.5" rx="6.2" ry="5.2" fill="var(--sheep-mark-face, #1f5946)" />
      <circle cx="13.8" cy="18.6" r="0.9" fill="white" />
      <circle cx="18.2" cy="18.6" r="0.9" fill="white" />
      <path d="M14.5 21.3c.8.7 2.2.7 3 0" stroke="white" strokeWidth="1.1" strokeLinecap="round" />
    </svg>
  );
}

export function Brand({ compact = false, light = false }: { compact?: boolean; light?: boolean }) {
  return (
    <div className="flex items-center gap-2.5">
      <span
        className={cn(
          "flex h-10 w-10 shrink-0 items-center justify-center rounded-2xl",
          light ? "bg-white/12 text-white ring-1 ring-white/15" : "bg-brand-700 text-white shadow-sm shadow-brand-900/15",
        )}
      >
        <SheepMark className="h-7 w-7" />
      </span>
      {!compact && (
        <div className="leading-none">
          <p className={cn("text-[17px] font-bold tracking-tight", light ? "text-white" : "text-stone-900")}>牧记</p>
          <p className={cn("mt-1 text-[9px] font-semibold tracking-[0.2em]", light ? "text-white/55" : "text-stone-400")}>
            SHEEP MANAGER
          </p>
        </div>
      )}
    </div>
  );
}
