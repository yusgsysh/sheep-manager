import { Link } from "react-router-dom";
import { ChevronRight } from "lucide-react";
import type { Sheep } from "../lib/api/types";
import { SheepPhoto } from "./SheepPhoto";
import { SheepStatusBadge, DueBadge, SexDot } from "./StatusBadge";
import { sexLabels, ageLabel } from "../lib/format";

export function SheepCard({ sheep }: { sheep: Sheep }) {
  return (
    <Link
      to={`/sheep/${sheep.id}`}
      className="flex items-center gap-3 rounded-2xl border border-slate-200 bg-white p-3 shadow-sm transition-colors hover:bg-slate-50"
    >
      <SheepPhoto photoId={sheep.photo_id} className="h-16 w-16 shrink-0 rounded-xl" />
      <div className="min-w-0 flex-1">
        <div className="flex items-center gap-2">
          <span className="font-mono text-xs font-semibold text-emerald-800">{sheep.sheep_code}</span>
          <SheepStatusBadge status={sheep.status} />
        </div>
        <p className="truncate text-base font-semibold text-slate-900">{sheep.name || "未命名"}</p>
        <div className="mt-0.5 flex items-center gap-2 text-xs text-slate-500">
          <SexDot sex={sheep.sex} />
          {sexLabels[sheep.sex]}
          <span aria-hidden>·</span>
          {ageLabel(sheep.birth_date)}
        </div>
        {sheep.active_breeding && (
          <div className="mt-1.5 flex flex-wrap items-center gap-1.5">
            <span className="text-xs text-slate-500">预产 {sheep.active_breeding.due_date}</span>
            <DueBadge bucket={sheep.active_breeding.bucket} daysUntil={sheep.active_breeding.days_until} />
          </div>
        )}
      </div>
      <ChevronRight className="h-5 w-5 shrink-0 text-slate-300" />
    </Link>
  );
}
