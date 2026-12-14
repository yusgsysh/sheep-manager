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

export const transactionTypeLabels: Record<string, string> = {
  expense: "支出",
  revenue: "收入",
};

export const transactionStatusLabels: Record<string, string> = {
  active: "有效",
  reversed: "已冲销",
  cancelled: "已作废",
};

export const accountingStatusLabels: Record<string, string> = {
  pending: "待入账",
  posted: "已入账",
};

export const paymentStatusLabels: Record<string, string> = {
  paid: "已收付",
  unpaid: "未收付",
};

export const recurrenceLabels: Record<string, string> = {
  one_time: "一次性",
  monthly: "每月",
  quarterly: "每季度",
  yearly: "每年",
};

export const valuationEntryLabels: Record<string, string> = {
  purchase: "购入成本",
  self_raised: "自繁培育",
  cost_accumulation: "成本累计",
  manual_adjustment: "人工调整",
  write_off: "处置核销",
  reversal: "冲回",
};

export const costKindLabels: Record<string, string> = {
  direct: "直接成本",
  indirect: "间接成本",
};

export const quantityUnitLabels: Record<string, string> = {
  head: "只",
  jin: "斤",
  other: "其他",
};

/** Converts stored grams to a jin (500g) input value. */
export function gramsToJin(grams?: number | null): string {
  if (!grams) return "";
  const jin = grams / 500;
  return Number.isInteger(jin) ? String(jin) : String(Number(jin.toFixed(3)));
}

/** Converts a jin input value to stored integer grams. */
export function jinToGrams(value: string): number | null {
  const trimmed = value.trim();
  if (!trimmed) return null;
  const jin = Number(trimmed);
  if (!Number.isFinite(jin) || jin < 0) return null;
  return Math.round(jin * 500);
}

export const batchStatusLabels: Record<string, string> = {
  active: "进行中",
  closed: "已结束",
};
