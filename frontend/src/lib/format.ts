import type { BreedingStatus, Sex, SheepStatus } from "./api/types";

export const sexLabels: Record<Sex, string> = {
  male: "公羊",
  female: "母羊",
  unknown: "未知",
};

export const sheepStatusLabels: Record<SheepStatus, string> = {
  active: "在养",
  sold: "已出售",
  deceased: "已死亡",
  culled: "已淘汰",
};

export const breedingStatusLabels: Record<BreedingStatus, string> = {
  pending_confirmation: "待确认",
  confirmed: "已确认怀孕",
  not_pregnant: "未受孕",
  birthed: "已生产",
  cancelled: "已取消",
};

export const bucketLabels: Record<string, string> = {
  overdue: "已逾期",
  today: "今日预产",
  upcoming: "即将生产",
  later: "稍后",
};

export const outcomeLabels: Record<string, string> = {
  live: "存活",
  stillborn: "死胎",
};

export function formatDate(value?: string | null): string {
  if (!value) return "—";
  return value.slice(0, 10);
}

export function formatDateTime(value?: string | null): string {
  if (!value) return "—";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString("zh-CN", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  });
}

export function todayString(): string {
  const now = new Date();
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, "0");
  const day = String(now.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

export function currentMonth(): string {
  return todayString().slice(0, 7);
}

export function addDays(dateString: string, days: number): string {
  const date = new Date(`${dateString}T00:00:00Z`);
  date.setUTCDate(date.getUTCDate() + days);
  return date.toISOString().slice(0, 10);
}

export function daysBetween(from: string, to: string): number {
  const a = new Date(`${from}T00:00:00Z`).getTime();
  const b = new Date(`${to}T00:00:00Z`).getTime();
  return Math.round((b - a) / 86_400_000);
}

/** Human readable age from a birth date. */
export function ageLabel(birthDate?: string | null): string {
  if (!birthDate) return "出生日期未知";
  const days = daysBetween(birthDate, todayString());
  if (days < 0) return "日期有误";
  if (days < 30) return `${days} 天`;
  if (days < 365) return `${Math.floor(days / 30)} 个月`;
  const years = Math.floor(days / 365);
  const months = Math.floor((days % 365) / 30);
  return months > 0 ? `${years} 岁 ${months} 个月` : `${years} 岁`;
}

export function dueLabel(daysUntil: number): string {
  if (daysUntil < 0) return `已逾期 ${Math.abs(daysUntil)} 天`;
  if (daysUntil === 0) return "今天预产";
  return `还有 ${daysUntil} 天`;
}

export function formatBytes(size: number): string {
  if (size < 1024) return `${size} B`;
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(0)} KB`;
  return `${(size / 1024 / 1024).toFixed(1)} MB`;
}

export function weekdayLabel(dateString: string): string {
  const date = new Date(`${dateString}T00:00:00Z`);
  return ["周日", "周一", "周二", "周三", "周四", "周五", "周六"][date.getUTCDay()];
}
