import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useParams } from "react-router-dom";
import { ArrowLeft, CalendarPlus } from "lucide-react";
import { useState } from "react";
import * as api from "../../lib/api/client";
import { ApiError } from "../../lib/api/client";
import { Button, Card, CardTitle, ErrorState, Field, Input, LinkButton, Modal, PageHeader, PageLoading, Textarea } from "../../components/ui";
import { ConfirmDialog } from "../../components/ConfirmDialog";
import { BreedingBadge, DueBadge } from "../../components/StatusBadge";
import { SheepPhoto } from "../../components/SheepPhoto";
import { dueLabel, formatDate, formatDateTime } from "../../lib/format";
import { buildBreedingIcs, downloadIcs } from "../../lib/ics";

export function BreedingDetailPage() {
  const { id } = useParams<{ id: string }>();
  const queryClient = useQueryClient();
  const [action, setAction] = useState<"confirm" | "not_pregnant" | "cancel" | null>(null);
  const [adjustOpen, setAdjustOpen] = useState(false);
  const [newDueDate, setNewDueDate] = useState("");
  const [reason, setReason] = useState("");
  const [adjustError, setAdjustError] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);

  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ["breeding", id],
    queryFn: () => api.getBreeding(id!),
    enabled: Boolean(id),
  });

  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: ["breeding"] });
    void queryClient.invalidateQueries({ queryKey: ["dashboard"] });
    void queryClient.invalidateQueries({ queryKey: ["sheep"] });
    void queryClient.invalidateQueries({ queryKey: ["calendar"] });
  };

  const confirm = useMutation({
    mutationFn: () => api.confirmBreeding(id!),
    onSuccess: () => {
      setAction(null);
      setActionError(null);
      invalidate();
    },
    onError: (err) => setActionError(err instanceof ApiError ? err.message : "操作失败"),
  });
  const notPregnant = useMutation({
    mutationFn: () => api.markNotPregnant(id!),
    onSuccess: () => {
      setAction(null);
      setActionError(null);
      invalidate();
    },
    onError: (err) => setActionError(err instanceof ApiError ? err.message : "操作失败"),
  });
  const cancel = useMutation({
    mutationFn: () => api.cancelBreeding(id!),
    onSuccess: () => {
      setAction(null);
      setActionError(null);
      invalidate();
    },
    onError: (err) => setActionError(err instanceof ApiError ? err.message : "操作失败"),
  });
  const adjust = useMutation({
    mutationFn: () => api.adjustDueDate(id!, newDueDate, reason.trim()),
    onSuccess: () => {
      setAdjustOpen(false);
      setAdjustError(null);
      invalidate();
    },
    onError: (err) => setAdjustError(err instanceof ApiError ? err.message : "调整失败"),
  });

  if (isLoading) return <PageLoading label="正在加载配种记录" />;
  if (isError) return <ErrorState title="配种记录加载失败" description={error instanceof Error ? error.message : undefined} onRetry={() => void refetch()} />;
  if (!data) return <ErrorState title="配种记录不存在" description="记录可能已被删除。" />;

  const active = data.status === "pending_confirmation" || data.status === "confirmed";
  const pending = data.status === "pending_confirmation";

  function openAdjust() {
    setNewDueDate(data!.due_date);
    setReason("");
    setAdjustError(null);
    setAdjustOpen(true);
  }

  function addToCalendar() {
    if (!data) return;
    downloadIcs(
      `breeding-${data.sheep?.sheep_code ?? data.id}-due.ics`,
      buildBreedingIcs({
        id: data.id,
        sheepCode: data.sheep?.sheep_code ?? "羊只",
        sheepName: data.sheep?.name,
        dueDate: data.due_date,
        matingDate: data.mating_date,
        gestationDays: data.gestation_days,
        url: `${window.location.origin}/breeding/${data.id}`,
      }),
    );
  }

  function openAction(next: "confirm" | "not_pregnant" | "cancel") {
    setActionError(null);
    setAction(next);
  }

  return (
    <div className="space-y-4">
      <PageHeader
        title="配种记录"
        subtitle={`记录创建于 ${formatDate(data.created_at)}`}
        back={
          <Link to="/breeding" className="rounded-full p-2 text-stone-500 hover:bg-stone-100" aria-label="返回">
            <ArrowLeft className="h-5 w-5" />
          </Link>
        }
      />

      <Card>
        <div className="flex items-center gap-3">
          <SheepPhoto photoId={data.sheep?.photo_id} className="h-16 w-16 rounded-xl" />
          <div className="min-w-0 flex-1">
            <Link to={`/sheep/${data.sheep_id}`} className="font-mono text-sm font-semibold text-brand-800">
              {data.sheep?.sheep_code}
            </Link>
            <p className="truncate text-base font-semibold text-stone-900">{data.sheep?.name || "未命名"}</p>
            <div className="mt-1 flex flex-wrap items-center gap-1.5">
              <BreedingBadge status={data.status} />
              {active && <DueBadge bucket={data.bucket} daysUntil={data.days_until} />}
            </div>
          </div>
        </div>

        <dl className="mt-4 grid grid-cols-2 gap-3 text-sm">
          <div>
            <dt className="text-xs text-stone-500">配种日期</dt>
            <dd className="font-medium text-stone-900">{formatDate(data.mating_date)}</dd>
          </div>
          <div>
            <dt className="text-xs text-stone-500">妊娠天数</dt>
            <dd className="font-medium text-stone-900">{data.gestation_days} 天</dd>
          </div>
          <div>
            <dt className="text-xs text-stone-500">系统计算预产期</dt>
            <dd className="text-stone-700">{formatDate(data.calculated_due_date)}</dd>
          </div>
          <div>
            <dt className="text-xs text-stone-500">当前有效预产期</dt>
            <dd className="font-semibold text-stone-900">
              {formatDate(data.due_date)}
              {data.due_date_adjusted && <span className="ml-1 text-xs text-amber-700">已调整</span>}
            </dd>
          </div>
          {data.confirmed_at && (
            <div className="col-span-2">
              <dt className="text-xs text-stone-500">确认怀孕时间</dt>
              <dd className="text-stone-700">{formatDateTime(data.confirmed_at)}</dd>
            </div>
          )}
          {active && (
            <div className="col-span-2">
              <dt className="text-xs text-stone-500">距离预产</dt>
              <dd className="font-medium text-stone-900">{dueLabel(data.days_until)}</dd>
            </div>
          )}
        </dl>

        {data.notes && <p className="mt-3 rounded-xl bg-stone-50 px-3 py-2 text-sm text-stone-700">{data.notes}</p>}

        <div className="mt-3 flex flex-wrap gap-2">
          {pending && (
            <Button size="sm" onClick={() => openAction("confirm")}>
              确认怀孕
            </Button>
          )}
          {active && (
            <>
              <Button size="sm" variant="secondary" onClick={openAdjust}>
                调整预产期
              </Button>
              <Button size="sm" variant="secondary" onClick={addToCalendar}>
                <CalendarPlus className="h-4 w-4" /> 添加到日历
              </Button>
              <LinkButton to={`/birth/new?breeding_id=${data.id}`} size="sm">登记生产</LinkButton>
            </>
          )}
          {active && (
            <Button size="sm" variant="secondary" onClick={() => openAction("not_pregnant")}>
              标记未受孕
            </Button>
          )}
          {active && (
            <Button size="sm" variant="ghost" onClick={() => openAction("cancel")}>
              取消记录
            </Button>
          )}
        </div>
      </Card>

      {data.birth && (
        <Card className="border-brand-200">
          <CardTitle>生产结果</CardTitle>
          <Link to={`/births/${data.birth.id}`} className="text-sm font-medium text-stone-800">
            {formatDate(data.birth.actual_birth_date)} · 产羔 {data.birth.total_lambs} 只（存活 {data.birth.live_lambs}，死胎{" "}
            {data.birth.dead_lambs}）
          </Link>
        </Card>
      )}

      <Card>
        <CardTitle>预产期调整历史</CardTitle>
        {data.due_date_history.length === 0 ? (
          <p className="text-sm text-stone-500">没有手动调整记录。</p>
        ) : (
          <ul className="space-y-2">
            {data.due_date_history.map((change, index) => (
              <li key={`${change.changed_at}-${index}`} className="text-sm text-stone-700">
                {formatDateTime(change.changed_at)}：{change.old_due_date} → {change.new_due_date}
                {change.reason && <span className="text-stone-500">（{change.reason}）</span>}
              </li>
            ))}
          </ul>
        )}
      </Card>

      <div className="text-center">
        <Link to={`/sheep/${data.sheep_id}`} className="text-sm text-brand-700 underline-offset-4 hover:underline">
          查看母羊档案
        </Link>
      </div>

      <ConfirmDialog
        open={action === "confirm"}
        title="确认怀孕"
        confirmText="确认怀孕"
        loading={confirm.isPending}
        error={actionError ?? undefined}
        onClose={() => setAction(null)}
        onConfirm={() => confirm.mutate()}
      >
        确认后进入正式预产统计，并继续产生提醒。
      </ConfirmDialog>
      <ConfirmDialog
        open={action === "not_pregnant"}
        title="标记未受孕"
        destructive
        confirmText="标记未受孕"
        loading={notPregnant.isPending}
        error={actionError ?? undefined}
        onClose={() => setAction(null)}
        onConfirm={() => notPregnant.mutate()}
      >
        确认后停止预产提醒，记录仍保留在历史中。
      </ConfirmDialog>
      <ConfirmDialog
        open={action === "cancel"}
        title="取消配种记录"
        destructive
        confirmText="取消记录"
        loading={cancel.isPending}
        error={actionError ?? undefined}
        onClose={() => setAction(null)}
        onConfirm={() => cancel.mutate()}
      >
        取消后不再参与预产提醒，记录仍保留。
      </ConfirmDialog>

      <Modal
        open={adjustOpen}
        title="调整预产期"
        onClose={() => setAdjustOpen(false)}
        dismissible={!adjust.isPending}
        footer={
          <>
            <Button size="sm" variant="secondary" onClick={() => setAdjustOpen(false)} disabled={adjust.isPending}>
              取消
            </Button>
            <Button size="sm" loading={adjust.isPending} disabled={!newDueDate} onClick={() => adjust.mutate()}>
              保存
            </Button>
          </>
        }
      >
        <div className="space-y-3">
          <p className="text-sm text-stone-600">当前预产期：{formatDate(data.due_date)}</p>
          <Field label="新预产期" required error={adjustError ?? undefined}>
            <Input type="date" value={newDueDate} onChange={(event) => setNewDueDate(event.target.value)} required disabled={adjust.isPending} />
          </Field>
          <Field label="调整原因" hint="选填，便于日后追溯">
            <Textarea value={reason} onChange={(event) => setReason(event.target.value)} />
          </Field>
        </div>
      </Modal>
    </div>
  );
}
