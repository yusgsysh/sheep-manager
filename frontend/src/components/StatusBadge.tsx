import { Badge } from "./ui";
import type { BreedingStatus, SheepStatus } from "../lib/api/types";
import { breedingStatusLabels, sheepStatusLabels, dueLabel } from "../lib/format";

export function BreedingBadge({ status }: { status: BreedingStatus }) {
  const tone =
    status === "pending_confirmation"
      ? "amber"
      : status === "confirmed"
        ? "sky"
        : status === "birthed"
          ? "emerald"
          : "slate";
  return <Badge tone={tone}>{breedingStatusLabels[status]}</Badge>;
}

export function SheepStatusBadge({ status }: { status: SheepStatus }) {
  return <Badge tone={status === "active" ? "emerald" : "slate"}>{sheepStatusLabels[status]}</Badge>;
}

export function DueBadge({ bucket, daysUntil }: { bucket: string; daysUntil: number }) {
  const tone = bucket === "overdue" ? "rose" : bucket === "today" ? "amber" : bucket === "upcoming" ? "sky" : "slate";
  return <Badge tone={tone}>{dueLabel(daysUntil)}</Badge>;
}

export function SexDot({ sex }: { sex: string }) {
  const color = sex === "female" ? "bg-rose-400" : sex === "male" ? "bg-sky-400" : "bg-slate-300";
  return <span className={`inline-block h-2 w-2 rounded-full ${color}`} aria-hidden />;
}
