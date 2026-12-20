import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "react-router-dom";
import {
  ArrowRight,
  Baby,
  CalendarClock,
  CalendarDays,
  Check,
  ClipboardList,
  Clock3,
  Heart,
  Plus,
  RefreshCw,
  Sparkles,
  Users,
} from "lucide-react";
import { useState } from "react";
import * as api from "../../lib/api/client";
import type { Reminder } from "../../lib/api/types";
import { Badge, Button, Card, CardTitle, EmptyState, ErrorState, LinkButton, PageHeader, PageLoading } from "../../components/ui";
import { ConfirmDialog } from "../../components/ConfirmDialog";
import { SheepPhoto } from "../../components/SheepPhoto";
import { BreedingBadge, DueBadge } from "../../components/StatusBadge";
import { formatDate, todayString, weekdayLabel } from "../../lib/format";

export function DashboardPage() {
  const queryClient = useQueryClient();
  const [confirmTarget, setConfirmTarget] = useState<string | null>(null);
  const { data, isLoading, isFetching, error, refetch } = useQuery({ queryKey: ["dashboard"], queryFn: api.dashboardSummary });
  const confirm = useMutation({
    mutationFn: (id: string) => api.confirmBreeding(id),
    onSuccess: () => {
      setConfirmTarget(null);
      void queryClient.invalidateQueries({ queryKey: ["dashboard"] });
      void queryClient.invalidateQueries({ queryKey: ["breeding"] });
      void queryClient.invalidateQueries({ queryKey: ["sheep"] });
    },
  });

  function openConfirm(id: string) {
    confirm.reset();
    setConfirmTarget(id);
  }

  function closeConfirm() {
    if (confirm.isPending) return;
    setConfirmTarget(null);
    confirm.reset();
  }

  if (isLoading) return <PageLoading label="正在整理今日牧场概览" />;
  if (error || !data) {
    return (
      <ErrorState
        title="首页数据加载失败"
        description="请稍后重试。"
        onRetry={() => void refetch()}
      />
    );
  }

  const today = todayString();
  const { counts, reminders } = data;
  const totalDue = reminders.overdue.length + reminders.today.length + reminders.upcoming.length;
  const reminderGroups = [
    { title: "已经逾期", items: reminders.overdue, tone: "rose" as const },
    { title: "今日预计生产", items: reminders.today, tone: "amber" as const },
    { title: `未来 ${data.settings.reminder_days_before} 天`, items: reminders.upcoming, tone: "sky" as const },
  ].filter((group) => group.items.length > 0);
  const remindedIds = new Set(reminderGroups.flatMap((group) => group.items.map((item) => item.breeding_id)));
  const pending = data.pending.filter((item) => !remindedIds.has(item.breeding_id));

  return (
    <div className="space-y-5 sm:space-y-6">
      <PageHeader
        eyebrow="TODAY"
        title="今日概览"
        subtitle={`${today} · ${weekdayLabel(today)}`}
        action={
          <Button variant="secondary" size="sm" onClick={() => void refetch()} disabled={isFetching}>
            <RefreshCw className={`h-3.5 w-3.5 ${isFetching ? "animate-spin" : ""}`} />
            刷新
          </Button>
        }
      />

      <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <StatCard label="在养羊只" value={counts.active} to="/sheep?status=active" icon={Users} tone="brand" />
        <StatCard label="在养母羊" value={counts.female} to="/sheep?status=active&sex=female" icon={Heart} tone="rose" />
        <StatCard label="待确认配种" value={counts.pending_breeding} to="/breeding?status=pending_confirmation" icon={ClipboardList} tone="amber" />
        <StatCard label="怀孕中" value={counts.confirmed_pregnant} to="/breeding?status=confirmed" icon={CalendarClock} tone="sky" />
      </div>

      <div className="grid grid-cols-3 gap-2.5 sm:gap-3">
        <QuickAction to="/sheep/new" label="羊只建档" icon={Plus} />
        <QuickAction to="/breeding/new" label="登记配种" icon={Heart} />
        <QuickAction to="/birth/new" label="登记生产" icon={Baby} />
      </div>

      <div className="flex items-center justify-between px-1">
        <div className="flex min-w-0 flex-wrap items-center gap-2">
          <CalendarDays className="h-4 w-4 shrink-0 text-brand-700" />
          <h2 className="text-[15px] font-semibold text-ink">繁殖提醒</h2>
          {totalDue > 0 && <Badge tone="rose">{totalDue} 项待关注</Badge>}
        </div>
        <Link to="/calendar" className="shrink-0 text-xs font-medium text-brand-700 hover:underline">
          查看日历
        </Link>
      </div>

      {reminderGroups.length > 0 ? (
        reminderGroups.map((group) => (
          <ReminderSection
            key={group.title}
            title={group.title}
            items={group.items}
            tone={group.tone}
            onConfirm={openConfirm}
            confirmingId={confirm.isPending ? confirm.variables : undefined}
          />
        ))
      ) : (
        <Card>
          <EmptyState
            compact
            icon={Sparkles}
            title="暂无逾期或临近预产"
            action={<Link to="/calendar" className="text-sm font-medium text-brand-700 hover:underline">查看日历</Link>}
          />
        </Card>
      )}

      <Card>
        <CardTitle
          action={
            <Link to="/breeding?status=pending_confirmation" className="flex items-center gap-1 text-xs font-medium text-brand-700 hover:underline">
              全部记录 <ArrowRight className="h-3.5 w-3.5" />
            </Link>
          }
        >
          待确认配种
        </CardTitle>
        {pending.length === 0 ? (
          <div className="flex items-center gap-3 rounded-xl bg-brand-50 px-3.5 py-3">
            <span className="flex h-8 w-8 items-center justify-center rounded-full bg-surface text-brand-700 ring-1 ring-brand-100">
              <Check className="h-4 w-4" />
            </span>
            <p className="text-sm text-ink-soft">
              {data.pending.length === 0 ? "全部处理完毕。" : "其余待确认记录见上方提醒。"}
            </p>
          </div>
        ) : (
          <ul className="divide-y divide-line-subtle">
            {pending.map((item) => (
              <li key={item.breeding_id} className="flex items-center gap-3 py-3 first:pt-1 last:pb-0">
                <SheepPhoto photoId={item.photo_id} className="h-12 w-12 shrink-0 rounded-xl" />
                <div className="min-w-0 flex-1">
                  <Link to={`/breeding/${item.breeding_id}`} className="block truncate text-sm font-semibold text-ink hover:text-brand-700">
                    {item.sheep_code} <span className="font-normal">{item.name || "未命名"}</span>
                  </Link>
                  <p className="mt-0.5 text-[11px] text-muted">
                    配种 {formatDate(item.mating_date)} · 预产 {formatDate(item.due_date)}
                  </p>
                </div>
                <Button size="sm" variant="secondary" loading={confirm.isPending && confirm.variables === item.breeding_id} onClick={() => openConfirm(item.breeding_id)}>
                  确认怀孕
                </Button>
              </li>
            ))}
          </ul>
        )}
      </Card>

      <Card>
        <CardTitle>生产概览</CardTitle>
        <div className="grid grid-cols-2 gap-2.5 sm:grid-cols-4">
          <MiniStat label="本月预计" value={counts.month_expected} icon={Clock3} />
          <MiniStat label="本月生产" value={counts.month_births} icon={Baby} />
          <MiniStat label="累计产羔" value={counts.total_lambs} icon={Heart} />
          <MiniStat label="平均每胎" value={Number(counts.avg_lambs_per_birth.toFixed(1))} suffix="只" />
        </div>
      </Card>

      <ConfirmDialog
        open={confirmTarget !== null}
        title="确认怀孕"
        confirmText="确认怀孕"
        loading={confirm.isPending}
        error={confirm.error instanceof Error ? confirm.error.message : undefined}
        onClose={closeConfirm}
        onConfirm={() => confirmTarget && confirm.mutate(confirmTarget)}
      >
        确认后进入预产统计与提醒。
      </ConfirmDialog>
    </div>
  );
}

function QuickAction({ to, label, icon: Icon }: { to: string; label: string; icon: typeof Users }) {
  return (
    <Link
      to={to}
      className="group flex h-full flex-col items-center justify-center gap-2 rounded-2xl border border-line bg-surface px-2 py-3.5 text-center text-xs font-semibold text-ink-soft shadow-card transition-colors hover:border-line-strong hover:text-ink sm:flex-row sm:gap-2.5 sm:py-4"
    >
      <span className="flex h-8 w-8 items-center justify-center rounded-xl bg-brand-50 text-brand-700 ring-1 ring-inset ring-brand-100 transition-colors group-hover:bg-brand-100">
        <Icon className="h-4 w-4" />
      </span>
      {label}
    </Link>
  );
}

function StatCard({
  label,
  value,
  to,
  icon: Icon,
  tone,
}: {
  label: string;
  value: number;
  to: string;
  icon: typeof Users;
  tone: "brand" | "rose" | "amber" | "sky";
}) {
  const colors = {
    brand: "bg-brand-50 text-brand-700 ring-brand-100",
    rose: "bg-danger-soft text-danger-ink ring-danger-line",
    amber: "bg-warn-soft text-warn-ink ring-warn-line",
    sky: "bg-info-soft text-info-ink ring-info-line",
  };
  return (
    <Link
      to={to}
      className="group flex h-full flex-col rounded-2xl border border-line bg-surface p-4 shadow-card transition-colors hover:border-line-strong hover:shadow-float"
    >
      <div className="flex items-start justify-between gap-2">
        {/* Two lines are reserved so a label that wraps keeps the numbers and the
            footer of every card in the same row aligned. */}
        <p className="line-clamp-2 min-h-[2lh] min-w-0 text-xs leading-5 text-muted">{label}</p>
        <span className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-xl ring-1 ring-inset ${colors[tone]}`}>
          <Icon className="h-[17px] w-[17px]" />
        </span>
      </div>
      <p className="mt-2 text-[26px] font-bold leading-none tabular-nums text-ink">{value}</p>
      <p className="mt-auto flex items-center gap-1 pt-3 text-[10px] font-medium text-faint transition-colors group-hover:text-brand-700">
        查看明细 <ArrowRight className="h-3 w-3" />
      </p>
    </Link>
  );
}

function MiniStat({ label, value, suffix, icon: Icon }: { label: string; value: number; suffix?: string; icon?: typeof Users }) {
  return (
    <div className="rounded-xl bg-subtle px-3 py-2.5">
      <p className="flex items-center gap-1.5 text-[11px] text-muted">
        {Icon && <Icon className="h-3.5 w-3.5 text-faint" />}
        {label}
      </p>
      <p className="mt-1 text-lg font-semibold tabular-nums text-ink">
        {value}{suffix && <span className="ml-0.5 text-[11px] font-normal text-faint">{suffix}</span>}
      </p>
    </div>
  );
}

function ReminderSection({
  title,
  items,
  tone,
  onConfirm,
  confirmingId,
}: {
  title: string;
  items: Reminder[];
  tone: "rose" | "amber" | "sky";
  onConfirm: (id: string) => void;
  confirmingId?: string;
}) {
  const styles = {
    rose: { border: "border-danger-line", icon: "bg-danger-soft text-danger-ink ring-danger-line" },
    amber: { border: "border-warn-line", icon: "bg-warn-soft text-warn-ink ring-warn-line" },
    sky: { border: "border-info-line", icon: "bg-info-soft text-info-ink ring-info-line" },
  }[tone];

  return (
    <Card className={styles.border}>
      <CardTitle>
        <span className="flex items-center gap-2">
          <span className={`flex h-7 w-7 items-center justify-center rounded-lg ring-1 ring-inset ${styles.icon}`}>
            <CalendarClock className="h-3.5 w-3.5" />
          </span>
          {title}
          <span className="text-xs font-normal text-faint">{items.length}</span>
        </span>
      </CardTitle>
      <ul className="space-y-3">
        {items.map((item) => (
          <li key={item.breeding_id} className="flex items-center gap-3">
            <SheepPhoto photoId={item.photo_id} className="h-14 w-14 shrink-0 rounded-xl" />
            <div className="min-w-0 flex-1">
              <div className="flex flex-wrap items-center gap-1.5">
                <Link to={`/breeding/${item.breeding_id}`} className="truncate text-sm font-semibold text-ink hover:text-brand-700">
                  {item.sheep_code} <span className="font-normal">{item.name || "未命名"}</span>
                </Link>
                <BreedingBadge status={item.status} />
              </div>
              <div className="mt-1.5 flex flex-wrap items-center gap-1.5">
                <span className="text-[11px] text-muted">预产 {formatDate(item.due_date)}</span>
                <DueBadge bucket={item.days_until < 0 ? "overdue" : item.days_until === 0 ? "today" : "upcoming"} daysUntil={item.days_until} />
              </div>
            </div>
            <div className="flex shrink-0 flex-col items-stretch gap-1.5">
              <LinkButton
                to={`/birth/new?breeding_id=${item.breeding_id}`}
                size="sm"
                className="h-8 px-2.5 text-[11px]"
              >
                登记生产
              </LinkButton>
              {item.status === "pending_confirmation" && (
                <button
                  type="button"
                  className="h-8 whitespace-nowrap rounded-lg border border-line px-2.5 text-[11px] font-medium text-ink-soft transition-colors hover:bg-subtle disabled:opacity-50"
                  disabled={confirmingId === item.breeding_id}
                  onClick={() => onConfirm(item.breeding_id)}
                >
                  确认怀孕
                </button>
              )}
            </div>
          </li>
        ))}
      </ul>
    </Card>
  );
}
