import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "react-router-dom";
import {
  ArrowRight,
  Baby,
  CalendarClock,
  CalendarDays,
  Check,
  CircleAlert,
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
import { useAuth } from "../../lib/auth";
import { Badge, Button, Card, CardTitle, EmptyState, PageLoading } from "../../components/ui";
import { ConfirmDialog } from "../../components/ConfirmDialog";
import { SheepMark } from "../../components/Brand";
import { SheepPhoto } from "../../components/SheepPhoto";
import { BreedingBadge, DueBadge } from "../../components/StatusBadge";
import { formatDate, weekdayLabel } from "../../lib/format";

export function DashboardPage() {
  const { user } = useAuth();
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
      <EmptyState
        icon={CircleAlert}
        title="首页数据加载失败"
        description="网络似乎开了小差，请稍后重试。"
        action={<Button variant="secondary" onClick={() => void refetch()}>重新加载</Button>}
      />
    );
  }

  const { counts, reminders } = data;
  const totalDue = reminders.overdue.length + reminders.today.length + reminders.upcoming.length;
  const reminderGroups = [
    { title: "已经逾期", items: reminders.overdue, tone: "rose" as const },
    { title: "今日预计生产", items: reminders.today, tone: "amber" as const },
    { title: `未来 ${data.settings.reminder_days_before} 天`, items: reminders.upcoming, tone: "sky" as const },
  ].filter((group) => group.items.length > 0);

  return (
    <div className="space-y-5">
      <section className="relative overflow-hidden rounded-[26px] bg-brand-800 px-5 pb-5 pt-6 text-white shadow-float sm:px-7 sm:pb-6 sm:pt-7">
        <div className="soft-grid absolute inset-0 opacity-70" aria-hidden="true" />
        <div className="absolute -right-16 -top-24 h-64 w-64 rounded-full bg-brand-300/15 blur-3xl" aria-hidden="true" />
        <SheepMark className="absolute -bottom-12 -right-5 h-52 w-52 rotate-[-8deg] text-white/[0.045] sm:h-64 sm:w-64" />

        <div className="relative">
          <div className="flex items-start justify-between gap-3">
            <div>
              <p className="text-[10px] font-semibold tracking-[0.22em] text-brand-200/80">TODAY ON THE FARM</p>
              <h1 className="mt-2 text-[25px] font-bold tracking-tight sm:text-[28px]">你好，{user?.username ?? "管理员"}</h1>
              <p className="mt-1.5 flex flex-wrap items-center gap-2 text-xs text-brand-100/65">
                <span>{formatDate(data.today)}</span>
                <span className="h-1 w-1 rounded-full bg-brand-200/40" />
                <span>{weekdayLabel(data.today)}</span>
                <span className="h-1 w-1 rounded-full bg-brand-200/40" />
                <span>{data.settings.timezone}</span>
              </p>
            </div>
            <Link
              to="/sheep/new"
              className="flex h-10 items-center gap-1.5 rounded-xl bg-white px-3.5 text-sm font-semibold text-brand-800 shadow-sm transition hover:-translate-y-0.5 hover:bg-brand-50"
            >
              <Plus className="h-4 w-4" />
              <span className="hidden sm:inline">添加羊只</span>
              <span className="sm:hidden">添加</span>
            </Link>
          </div>

          <div className="mt-6 grid grid-cols-3 divide-x divide-white/10 rounded-2xl bg-white/[0.065] py-3.5 ring-1 ring-inset ring-white/10 backdrop-blur-sm">
            <HeroStat label="在养羊只" value={counts.active} />
            <HeroStat label="待确认" value={counts.pending_breeding} accent="text-amber-200" />
            <HeroStat label="近期预产" value={totalDue} accent="text-rose-200" />
          </div>

          <div className="mt-4 grid grid-cols-3 gap-2">
            <HeroAction to="/sheep/new" label="羊只建档" />
            <HeroAction to="/breeding/new" label="登记配种" />
            <HeroAction to="/birth/new" label="登记生产" />
          </div>
        </div>
      </section>

      <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <StatCard label="在养羊只" value={counts.active} to="/sheep?status=active" icon={Users} tone="brand" />
        <StatCard label="在养母羊" value={counts.female} to="/sheep?status=active&sex=female" icon={Heart} tone="rose" />
        <StatCard label="待确认配种" value={counts.pending_breeding} to="/breeding?status=pending_confirmation" icon={ClipboardList} tone="amber" />
        <StatCard label="怀孕中" value={counts.confirmed_pregnant} to="/breeding?status=confirmed" icon={CalendarClock} tone="sky" />
      </div>

      <div className="flex items-center justify-between px-1">
        <div className="flex items-center gap-2">
          <CalendarDays className="h-4 w-4 text-brand-600" />
          <h2 className="text-[15px] font-semibold text-stone-900">繁殖提醒</h2>
          {totalDue > 0 && <Badge tone="rose">{totalDue} 项待关注</Badge>}
        </div>
        <button
          type="button"
          onClick={() => void refetch()}
          disabled={isFetching}
          className="flex items-center gap-1.5 rounded-lg px-2 py-1 text-xs text-stone-500 transition hover:bg-white hover:text-brand-700 disabled:opacity-50"
        >
          <RefreshCw className={`h-3.5 w-3.5 ${isFetching ? "animate-spin" : ""}`} />
          刷新
        </button>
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
            title="近期生产安排很从容"
            description="目前没有逾期或临近预产的记录，打开日历可查看后续安排。"
            action={<Link to="/calendar" className="text-sm font-medium text-brand-700 hover:underline">查看繁殖日历</Link>}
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
        {data.pending.length === 0 ? (
          <div className="flex items-center gap-3 rounded-xl bg-brand-50/70 px-3.5 py-3">
            <span className="flex h-8 w-8 items-center justify-center rounded-full bg-white text-brand-600 ring-1 ring-brand-100">
              <Check className="h-4 w-4" />
            </span>
            <p className="text-sm text-stone-600">所有配种记录都已处理，没有待确认事项。</p>
          </div>
        ) : (
          <ul className="divide-y divide-stone-100">
            {data.pending.map((item) => (
              <li key={item.breeding_id} className="flex items-center gap-3 py-3 first:pt-1 last:pb-0">
                <SheepPhoto photoId={item.photo_id} className="h-12 w-12 shrink-0 rounded-xl" />
                <div className="min-w-0 flex-1">
                  <Link to={`/breeding/${item.breeding_id}`} className="block truncate text-sm font-semibold text-stone-900 hover:text-brand-700">
                    {item.sheep_code} <span className="font-normal">{item.name || "未命名"}</span>
                  </Link>
                  <p className="mt-0.5 text-[11px] text-stone-500">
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

      <Card className="bg-white/65">
        <CardTitle action={<span className="text-[11px] text-stone-400">本月牧场小结</span>}>生产概览</CardTitle>
        <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
          <MiniStat label="本月预计" value={counts.month_expected} icon={Clock3} />
          <MiniStat label="本月生产" value={counts.month_births} icon={Baby} />
          <MiniStat label="累计产羔" value={counts.total_lambs} icon={Heart} />
          <MiniStat label="平均每胎" value={counts.avg_lambs_per_birth} suffix="只" />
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
        确认后，该配种记录将进入正式预产统计，并继续产生预产提醒。
      </ConfirmDialog>
    </div>
  );
}

function HeroStat({ label, value, accent = "text-white" }: { label: string; value: number; accent?: string }) {
  return (
    <div className="px-3 text-center first:pl-0 last:pr-0 sm:px-5">
      <p className={`text-2xl font-bold tabular-nums ${accent}`}>{value}</p>
      <p className="mt-1 text-[10px] text-brand-100/55 sm:text-[11px]">{label}</p>
    </div>
  );
}

function HeroAction({ to, label }: { to: string; label: string }) {
  return (
    <Link
      to={to}
      className="flex items-center justify-center gap-1.5 rounded-xl bg-white/[0.08] px-2 py-2.5 text-xs font-medium text-white/85 ring-1 ring-inset ring-white/10 transition hover:bg-white/[0.14] hover:text-white"
    >
      {label}
      <ArrowRight className="h-3 w-3 opacity-60" />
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
    rose: "bg-rose-50 text-rose-600 ring-rose-100",
    amber: "bg-amber-50 text-amber-700 ring-amber-100",
    sky: "bg-sky-50 text-sky-700 ring-sky-100",
  };
  return (
    <Link to={to} className="group rounded-2xl border border-stone-200/85 bg-white p-4 shadow-card transition-all hover:-translate-y-0.5 hover:border-brand-200 hover:shadow-float">
      <div className="flex items-start justify-between gap-2">
        <div>
          <p className="text-xs text-stone-500">{label}</p>
          <p className="mt-2 text-[26px] font-bold leading-none tabular-nums text-stone-900">{value}</p>
        </div>
        <span className={`flex h-9 w-9 items-center justify-center rounded-xl ring-1 ring-inset ${colors[tone]}`}>
          <Icon className="h-[17px] w-[17px]" />
        </span>
      </div>
      <p className="mt-3 flex items-center gap-1 text-[10px] font-medium text-stone-400 transition group-hover:text-brand-600">
        查看明细 <ArrowRight className="h-3 w-3" />
      </p>
    </Link>
  );
}

function MiniStat({ label, value, suffix, icon: Icon }: { label: string; value: number; suffix?: string; icon?: typeof Users }) {
  return (
    <div className="rounded-xl bg-stone-50/80 px-3 py-2.5">
      <p className="flex items-center gap-1.5 text-[11px] text-stone-500">
        {Icon && <Icon className="h-3.5 w-3.5 text-stone-400" />}
        {label}
      </p>
      <p className="mt-1 text-lg font-semibold tabular-nums text-stone-800">
        {value}{suffix && <span className="ml-0.5 text-[11px] font-normal text-stone-400">{suffix}</span>}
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
    rose: { border: "border-rose-200/80", icon: "bg-rose-50 text-rose-600 ring-rose-100" },
    amber: { border: "border-amber-200/80", icon: "bg-amber-50 text-amber-700 ring-amber-100" },
    sky: { border: "border-sky-200/80", icon: "bg-sky-50 text-sky-700 ring-sky-100" },
  }[tone];

  return (
    <Card className={styles.border}>
      <CardTitle
        action={
          <Link to="/calendar" className="text-xs font-medium text-stone-400 transition hover:text-brand-700">
            日历
          </Link>
        }
      >
        <span className="flex items-center gap-2">
          <span className={`flex h-7 w-7 items-center justify-center rounded-lg ring-1 ring-inset ${styles.icon}`}>
            <CalendarClock className="h-3.5 w-3.5" />
          </span>
          {title}
          <span className="text-xs font-normal text-stone-400">{items.length}</span>
        </span>
      </CardTitle>
      <ul className="space-y-3">
        {items.map((item) => (
          <li key={item.breeding_id} className="flex items-center gap-3">
            <SheepPhoto photoId={item.photo_id} className="h-14 w-14 shrink-0 rounded-xl" />
            <div className="min-w-0 flex-1">
              <div className="flex flex-wrap items-center gap-1.5">
                <Link to={`/breeding/${item.breeding_id}`} className="truncate text-sm font-semibold text-stone-900 hover:text-brand-700">
                  {item.sheep_code} <span className="font-normal">{item.name || "未命名"}</span>
                </Link>
                <BreedingBadge status={item.status} />
              </div>
              <div className="mt-1.5 flex flex-wrap items-center gap-1.5">
                <span className="text-[11px] text-stone-500">预产 {formatDate(item.due_date)}</span>
                <DueBadge bucket={item.days_until < 0 ? "overdue" : item.days_until === 0 ? "today" : "upcoming"} daysUntil={item.days_until} />
              </div>
            </div>
            <div className="flex shrink-0 flex-col items-stretch gap-1.5">
              <Link
                to={`/birth/new?breeding_id=${item.breeding_id}`}
                className="inline-flex h-8 items-center justify-center rounded-lg bg-brand-700 px-2.5 text-[11px] font-medium text-white transition hover:bg-brand-800"
              >
                登记生产
              </Link>
              {item.status === "pending_confirmation" && (
                <button
                  type="button"
                  className="h-7 rounded-lg border border-stone-200 px-2 text-[11px] text-stone-600 transition hover:bg-stone-50 disabled:opacity-50"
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
