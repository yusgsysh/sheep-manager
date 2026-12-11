import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "react-router-dom";
import { Plus } from "lucide-react";
import { useState } from "react";
import * as api from "../../lib/api/client";
import type { Reminder } from "../../lib/api/types";
import { useAuth } from "../../lib/auth";
import { Button, Card, CardTitle, EmptyState, PageHeader, Spinner } from "../../components/ui";
import { ConfirmDialog } from "../../components/ConfirmDialog";
import { SheepPhoto } from "../../components/SheepPhoto";
import { BreedingBadge, DueBadge } from "../../components/StatusBadge";
import { dueLabel, formatDate, weekdayLabel } from "../../lib/format";

export function DashboardPage() {
  const { user } = useAuth();
  const queryClient = useQueryClient();
  const [confirmTarget, setConfirmTarget] = useState<string | null>(null);
  const { data, isLoading, error } = useQuery({ queryKey: ["dashboard"], queryFn: api.dashboardSummary });
  const confirm = useMutation({
    mutationFn: (id: string) => api.confirmBreeding(id),
    onSuccess: () => {
      setConfirmTarget(null);
      void queryClient.invalidateQueries({ queryKey: ["dashboard"] });
      void queryClient.invalidateQueries({ queryKey: ["breeding"] });
    },
  });

  if (isLoading) {
    return (
      <div className="flex justify-center py-16 text-emerald-700">
        <Spinner className="h-8 w-8" />
      </div>
    );
  }
  if (error || !data) {
    return <EmptyState title="首页数据加载失败" description="请检查网络后重试" />;
  }

  const { counts, reminders } = data;
  const totalDue = reminders.overdue.length + reminders.today.length + reminders.upcoming.length;

  return (
    <div className="space-y-4">
      <PageHeader
        title={`你好，${user?.username ?? "管理员"}`}
        subtitle={`${data.today} · ${weekdayLabel(data.today)} · ${data.settings.timezone}`}
        action={
          <Link to="/sheep/new">
            <Button size="sm">
              <Plus className="h-4 w-4" /> 羊只
            </Button>
          </Link>
        }
      />

      <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
        <Stat label="在养羊只" value={counts.active} to="/sheep?status=active" />
        <Stat label="在养母羊" value={counts.female} to="/sheep?status=active&sex=female" />
        <Stat label="待确认配种" value={counts.pending_breeding} to="/breeding?status=pending_confirmation" tone="amber" />
        <Stat label="怀孕中" value={counts.confirmed_pregnant} to="/breeding?status=confirmed" tone="sky" />
      </div>

      {totalDue > 0 && (
        <Card className="border-rose-200 bg-rose-50/40">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-rose-800">需要关注的预产</p>
              <p className="mt-1 text-2xl font-bold text-rose-900">{totalDue}</p>
            </div>
            <Link to="/calendar" className="text-sm font-medium text-rose-700 underline-offset-4 hover:underline">
              查看日历
            </Link>
          </div>
        </Card>
      )}

      <ReminderSection
        title="已经逾期"
        items={reminders.overdue}
        tone="rose"
        empty="没有逾期未生产的母羊"
        onConfirm={(id: string) => setConfirmTarget(id)}
        confirmingId={confirm.isPending ? confirm.variables : undefined}
      />
      <ReminderSection
        title="今日预计生产"
        items={reminders.today}
        tone="amber"
        empty="今天没有预产记录"
        onConfirm={(id: string) => setConfirmTarget(id)}
        confirmingId={confirm.isPending ? confirm.variables : undefined}
      />
      <ReminderSection
        title={`未来 ${data.settings.reminder_days_before} 天预计生产`}
        items={reminders.upcoming}
        tone="sky"
        empty="近期没有预产计划"
        onConfirm={(id: string) => setConfirmTarget(id)}
        confirmingId={confirm.isPending ? confirm.variables : undefined}
      />

      <Card>
        <CardTitle action={<Link to="/breeding?status=pending_confirmation" className="text-sm text-emerald-700">全部</Link>}>
          待确认配种
        </CardTitle>
        {data.pending.length === 0 ? (
          <p className="text-sm text-slate-500">没有待确认的配种记录。</p>
        ) : (
          <ul className="divide-y divide-slate-100">
            {data.pending.map((item) => (
              <li key={item.breeding_id} className="flex items-center gap-3 py-3">
                <SheepPhoto photoId={item.photo_id} className="h-11 w-11 rounded-lg" />
                <div className="min-w-0 flex-1">
                  <Link to={`/breeding/${item.breeding_id}`} className="truncate text-sm font-semibold text-slate-900">
                    {item.sheep_code} {item.name}
                  </Link>
                  <p className="text-xs text-slate-500">
                    配种 {formatDate(item.mating_date)} · 预产 {formatDate(item.due_date)}
                  </p>
                </div>
                <Button
                  size="sm"
                  variant="secondary"
                  loading={confirm.isPending && confirm.variables === item.breeding_id}
                  onClick={() => setConfirmTarget(item.breeding_id)}
                >
                  确认怀孕
                </Button>
              </li>
            ))}
          </ul>
        )}
      </Card>

      <div className="grid grid-cols-3 gap-2">
        <QuickAction to="/sheep/new" label="添加羊只" />
        <QuickAction to="/breeding/new" label="登记配种" />
        <QuickAction to="/birth/new" label="登记生产" />
      </div>

      <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
        <MiniStat label="羔羊" value={counts.lambs} />
        <MiniStat label="本月预计" value={counts.month_expected} />
        <MiniStat label="本月生产" value={counts.month_births} />
        <MiniStat label="累计产羔" value={counts.total_lambs} />
      </div>

      <ConfirmDialog
        open={confirmTarget !== null}
        title="确认怀孕"
        confirmText="确认怀孕"
        loading={confirm.isPending}
        onClose={() => setConfirmTarget(null)}
        onConfirm={() => confirmTarget && confirm.mutate(confirmTarget)}
      >
        确认将该配种记录标记为「已确认怀孕」？确认后记录会进入正式预产统计，并继续产生预产提醒。
      </ConfirmDialog>
    </div>
  );
}

function Stat({
  label,
  value,
  to,
  tone = "emerald",
}: {
  label: string;
  value: number;
  to: string;
  tone?: "emerald" | "amber" | "sky";
}) {
  const color = tone === "amber" ? "text-amber-700" : tone === "sky" ? "text-sky-700" : "text-emerald-800";
  return (
    <Link to={to} className="rounded-2xl border border-slate-200 bg-white p-3 shadow-sm transition-colors hover:bg-slate-50">
      <p className="text-xs text-slate-500">{label}</p>
      <p className={`mt-1 text-2xl font-bold ${color}`}>{value}</p>
    </Link>
  );
}

function MiniStat({ label, value }: { label: string; value: number }) {
  return (
    <div className="rounded-xl bg-white/70 px-3 py-2 ring-1 ring-slate-200">
      <p className="text-xs text-slate-500">{label}</p>
      <p className="text-lg font-semibold text-slate-800">{value}</p>
    </div>
  );
}

function QuickAction({ to, label }: { to: string; label: string }) {
  return (
    <Link
      to={to}
      className="rounded-xl border border-dashed border-emerald-300 bg-emerald-50/50 px-2 py-3 text-center text-sm font-medium text-emerald-800 hover:bg-emerald-50"
    >
      {label}
    </Link>
  );
}

function ReminderSection({
  title,
  items,
  tone,
  empty,
  onConfirm,
  confirmingId,
}: {
  title: string;
  items: Reminder[];
  tone: "rose" | "amber" | "sky";
  empty: string;
  onConfirm: (id: string) => void;
  confirmingId?: string;
}) {
  const border = tone === "rose" ? "border-rose-200" : tone === "amber" ? "border-amber-200" : "border-sky-200";
  return (
    <Card className={border}>
      <CardTitle>{title}</CardTitle>
      {items.length === 0 ? (
        <p className="text-sm text-slate-500">{empty}</p>
      ) : (
        <ul className="space-y-3">
          {items.map((item) => (
            <li key={item.breeding_id} className="flex items-center gap-3">
              <SheepPhoto photoId={item.photo_id} className="h-14 w-14 shrink-0 rounded-xl" />
              <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-2">
                  <Link to={`/breeding/${item.breeding_id}`} className="text-sm font-semibold text-slate-900">
                    {item.sheep_code} {item.name}
                  </Link>
                  <BreedingBadge status={item.status} />
                  <DueBadge bucket={item.days_until < 0 ? "overdue" : item.days_until === 0 ? "today" : "upcoming"} daysUntil={item.days_until} />
                </div>
                <p className="mt-0.5 text-xs text-slate-500">
                  预产 {formatDate(item.due_date)} · {dueLabel(item.days_until)}
                </p>
              </div>
              <div className="flex shrink-0 flex-col gap-1">
                <Link
                  to={`/birth/new?breeding_id=${item.breeding_id}`}
                  className="rounded-lg bg-emerald-700 px-2 py-1 text-xs font-medium text-white hover:bg-emerald-800"
                >
                  登记生产
                </Link>
                {item.status === "pending_confirmation" && (
                  <button
                    type="button"
                    className="rounded-lg border border-slate-300 px-2 py-1 text-xs text-slate-700 hover:bg-slate-50 disabled:opacity-50"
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
      )}
    </Card>
  );
}
