import { Link } from "react-router-dom";
import { CalendarClock, ChevronRight } from "lucide-react";
import type { Sheep } from "../lib/api/types";
import { SheepPhoto } from "./SheepPhoto";
import { SheepStatusBadge, DueBadge, SexDot } from "./StatusBadge";
import { sexLabels, ageLabel, formatDate } from "../lib/format";

export function SheepCard({ sheep }: { sheep: Sheep }) {
  return (
    <Link
      to={`/sheep/${sheep.id}`}
      className="group flex items-center gap-3.5 rounded-2xl border border-stone-200/85 bg-white p-3 shadow-card transition-all duration-200 hover:-translate-y-0.5 hover:border-brand-200 hover:shadow-float sm:p-4"
    >
      <div className="relative shrink-0">
        <SheepPhoto photoId={sheep.photo_id} className="h-[68px] w-[68px] rounded-2xl ring-1 ring-stone-900/5 sm:h-[72px] sm:w-[72px]" />
        <span className="absolute -bottom-1 -right-1 h-3.5 w-3.5 rounded-full border-2 border-white bg-brand-400" aria-hidden="true" />
      </div>
      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-center gap-2">
          <span className="font-mono text-[11px] font-semibold tracking-wide text-brand-700">{sheep.sheep_code}</span>
          <SheepStatusBadge status={sheep.status} />
        </div>
        <p className="mt-1 truncate text-base font-semibold text-stone-900">{sheep.name || "未命名"}</p>
        <div className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-stone-500">
          <SexDot sex={sheep.sex} />
          {sexLabels[sheep.sex]}
          <span aria-hidden="true">·</span>
          {ageLabel(sheep.birth_date)}
        </div>
        {sheep.active_breeding && (
          <div className="mt-2 flex flex-wrap items-center gap-1.5 border-t border-stone-100 pt-2">
            <CalendarClock className="h-3.5 w-3.5 text-stone-400" />
            <span className="text-[11px] text-stone-500">预产 {formatDate(sheep.active_breeding.due_date)}</span>
            <DueBadge bucket={sheep.active_breeding.bucket} daysUntil={sheep.active_breeding.days_until} />
          </div>
        )}
      </div>
      <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-stone-50 text-stone-300 transition-colors group-hover:bg-brand-50 group-hover:text-brand-600">
        <ChevronRight className="h-4 w-4" />
      </span>
    </Link>
  );
}
