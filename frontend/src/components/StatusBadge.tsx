import { Badge } from "./ui";
import type { Bucket, BreedingStatus, SheepStatus } from "../lib/api/types";
import { breedingStatusLabels, dueLabel, sheepStatusLabels } from "../lib/format";

export function BreedingBadge({ status }: { status: BreedingStatus }) {
  const tone =
    status === "pending_confirmation"
      ? "amber"
      : status === "confirmed"
        ? "sky"
        : status === "birthed"
          ? "brand"
          : "slate";
  return <Badge tone={tone} dot>{breedingStatusLabels[status]}</Badge>;
}

export function SheepStatusBadge({ status }: { status: SheepStatus }) {
  return (
    <Badge tone={status === "active" ? "brand" : "slate"} dot>
      {sheepStatusLabels[status]}
    </Badge>
  );
}

export function DueBadge({ bucket, daysUntil }: { bucket: Bucket; daysUntil: number }) {
  const tone = bucket === "overdue" ? "rose" : bucket === "today" ? "amber" : bucket === "upcoming" ? "sky" : "slate";
  return <Badge tone={tone} dot>{dueLabel(daysUntil)}</Badge>;
}

export function SexDot({ sex }: { sex: string }) {
  const color = sex === "female" ? "bg-danger-solid" : sex === "male" ? "bg-info-solid" : "bg-line-strong";
  return <span className={`inline-block h-1.5 w-1.5 rounded-full ${color}`} aria-hidden="true" />;
}
