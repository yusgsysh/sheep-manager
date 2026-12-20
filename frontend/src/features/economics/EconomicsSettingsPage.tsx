import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CalendarClock, Plus, Tag } from "lucide-react";
import * as api from "../../lib/api/client";
import { ApiError } from "../../lib/api/client";
import { ConfirmDialog } from "../../components/ConfirmDialog";
import { Badge, Button, Card, CardTitle, ErrorNotice, Field, Input, PageHeader, Select, Skeleton } from "../../components/ui";
import { costKindLabels, currentMonth, formatDate } from "../../lib/format";
import { BackButton } from "../../components/BackButton";

export function EconomicsSettingsPage() {
  const queryClient = useQueryClient();
  const [costName, setCostName] = useState("");
  const [costKind, setCostKind] = useState<"direct" | "indirect">("direct");
  const [revenueName, setRevenueName] = useState("");
  const [costError, setCostError] = useState<string | null>(null);
  const [revenueError, setRevenueError] = useState<string | null>(null);
  const [month, setMonth] = useState(currentMonth());
  const [notes, setNotes] = useState("");
  const [periodError, setPeriodError] = useState<string | null>(null);
  const [pendingClose, setPendingClose] = useState(false);
  const [pendingReopenId, setPendingReopenId] = useState<string | null>(null);

  const { data: categoryData, isLoading: categoryLoading, isError: categoryIsError, error: categoryLoadError, refetch: refetchCategories } = useQuery({
    queryKey: ["economics", "categories"],
    queryFn: api.getEconomicsCategories,
  });
  const { data: periodData, isLoading: periodLoading, isError: periodIsError, error: periodLoadError, refetch: refetchPeriods } = useQuery({
    queryKey: ["economics", "periods"],
    queryFn: api.listPeriods,
  });

  const createCost = useMutation({
    mutationFn: () => api.createCostCategory({ name: costName.trim(), kind: costKind }),
    onSuccess: () => {
      setCostName("");
      setCostError(null);
      void queryClient.invalidateQueries({ queryKey: ["economics"] });
    },
    onError: (err) => setCostError(err instanceof ApiError ? err.message : "保存失败，请稍后重试"),
  });

  const createRevenue = useMutation({
    mutationFn: () => api.createRevenueCategory({ name: revenueName.trim() }),
    onSuccess: () => {
      setRevenueName("");
      setRevenueError(null);
      void queryClient.invalidateQueries({ queryKey: ["economics"] });
    },
    onError: (err) => setRevenueError(err instanceof ApiError ? err.message : "保存失败，请稍后重试"),
  });

  const close = useMutation({
    mutationFn: () => api.closePeriod(month, notes.trim()),
    onSuccess: () => {
      setPendingClose(false);
      setNotes("");
      setPeriodError(null);
      void queryClient.invalidateQueries({ queryKey: ["economics", "periods"] });
    },
    onError: (err) => {
      setPendingClose(false);
      setPeriodError(err instanceof ApiError ? err.message : "关账失败，请稍后重试");
    },
  });

  const reopen = useMutation({
    mutationFn: (id: string) => api.reopenPeriod(id),
    onSuccess: () => {
      setPendingReopenId(null);
      setPeriodError(null);
      void queryClient.invalidateQueries({ queryKey: ["economics", "periods"] });
    },
    onError: (err) => {
      setPendingReopenId(null);
      setPeriodError(err instanceof ApiError ? err.message : "反结账失败，请稍后重试");
    },
  });

  return (
    <div className="space-y-4">
      <PageHeader
        eyebrow="CATEGORIES & PERIODS"
        title="分类与核算期间"
        subtitle="收支分类与月度关账"
        back={<BackButton fallback="/economics" label="返回经济概览" />}
      />

      <Card className="space-y-4">
        <CardTitle action={<Tag className="h-4 w-4 text-faint" />}>成本分类</CardTitle>
        {categoryLoading ? (
          <div className="space-y-2" role="status" aria-label="正在加载分类">
            {Array.from({ length: 3 }, (_, index) => <Skeleton key={index} className="h-12 w-full" />)}
          </div>
        ) : categoryIsError ? (
          <ErrorNotice message={categoryLoadError instanceof Error ? categoryLoadError.message : "分类加载失败"} />
        ) : (
          <div className="space-y-2">
            {(categoryData?.cost_categories ?? []).map((item) => (
              <div key={item.id} className="flex items-center justify-between gap-2 rounded-xl bg-subtle px-3 py-2">
                <div className="min-w-0">
                  <p className="truncate text-sm font-medium text-ink">{item.name}</p>
                  <p className="text-[11px] text-muted">{item.code}{item.is_system ? " · 系统内置" : " · 自定义"}</p>
                </div>
                <Badge tone={item.kind === "direct" ? "emerald" : "sky"}>{costKindLabels[item.kind]}</Badge>
              </div>
            ))}
          </div>
        )}
        <div className="grid grid-cols-[1fr_auto] gap-2">
          <Input value={costName} onChange={(event) => setCostName(event.target.value)} aria-label="新增成本分类名称" placeholder="新增成本分类名称" maxLength={100} />
          <Select value={costKind} onChange={(event) => setCostKind(event.target.value as "direct" | "indirect")} aria-label="成本分类类型" className="w-28">
            <option value="direct">直接</option>
            <option value="indirect">间接</option>
          </Select>
        </div>
        <ErrorNotice message={costError} />
        <Button size="sm" variant="secondary" loading={createCost.isPending} disabled={!costName.trim()} onClick={() => { setCostError(null); createCost.mutate(); }}><Plus className="h-4 w-4" /> 添加成本分类</Button>
        {categoryIsError && <Button size="sm" variant="ghost" onClick={() => void refetchCategories()}>重新加载分类</Button>}
      </Card>

      <Card className="space-y-4">
        <CardTitle>收入分类</CardTitle>
        <div className="space-y-2">
          {(categoryData?.revenue_categories ?? []).map((item) => (
            <div key={item.id} className="flex items-center justify-between gap-2 rounded-xl bg-subtle px-3 py-2">
              <div className="min-w-0">
                <p className="truncate text-sm font-medium text-ink">{item.name}</p>
                <p className="text-[11px] text-muted">{item.code}{item.is_system ? " · 系统内置" : " · 自定义"}</p>
              </div>
            </div>
          ))}
        </div>
        <div className="flex gap-2">
          <Input value={revenueName} onChange={(event) => setRevenueName(event.target.value)} aria-label="新增收入分类名称" placeholder="新增收入分类名称" maxLength={100} />
          <Button size="sm" variant="secondary" loading={createRevenue.isPending} disabled={!revenueName.trim()} onClick={() => { setRevenueError(null); createRevenue.mutate(); }}><Plus className="h-4 w-4" /> 添加</Button>
        </div>
        <ErrorNotice message={revenueError} />
      </Card>

      <Card className="space-y-4">
        <CardTitle action={<CalendarClock className="h-4 w-4 text-faint" />}>核算期间关账</CardTitle>
        <p className="text-xs leading-5 text-muted">关账后锁定该月交易与估值，反结账后可修改。</p>
        <div className="grid gap-3 sm:grid-cols-2">
          <Field label="月份">
            <Input type="month" value={month} onChange={(event) => setMonth(event.target.value)} />
          </Field>
          <Field label="备注">
            <Input value={notes} onChange={(event) => setNotes(event.target.value)} placeholder="例如：月末结转" />
          </Field>
        </div>
        <Button size="sm" loading={close.isPending} disabled={!month} onClick={() => { setPeriodError(null); setPendingClose(true); }}>关账该月</Button>
        <ErrorNotice message={periodError} />
        {periodLoading ? (
          <div className="space-y-2" role="status" aria-label="正在加载核算期间">
            {Array.from({ length: 2 }, (_, index) => <Skeleton key={index} className="h-12 w-full" />)}
          </div>
        ) : periodIsError ? (
          <div className="space-y-2">
            <ErrorNotice message={periodLoadError instanceof Error ? periodLoadError.message : "期间加载失败"} />
            <Button size="sm" variant="ghost" onClick={() => void refetchPeriods()}>重新加载期间</Button>
          </div>
        ) : (periodData?.items ?? []).length === 0 ? (
          <p className="text-sm text-muted">还没有关账记录。</p>
        ) : (
          <ul className="divide-y divide-line-subtle">
            {(periodData?.items ?? []).map((item) => (
              <li key={item.id} className="flex items-center justify-between gap-2 py-2.5">
                <div>
                  <p className="text-sm font-medium text-ink">{item.month}</p>
                  <p className="text-xs text-muted">
                    {item.status === "closed" ? `已关账${item.closed_at ? ` · ${formatDate(item.closed_at)}` : ""}` : "开放中"}
                    {item.notes ? ` · ${item.notes}` : ""}
                  </p>
                </div>
                <div className="flex items-center gap-2">
                  <Badge tone={item.status === "closed" ? "violet" : "emerald"}>{item.status === "closed" ? "已关账" : "开放"}</Badge>
                  {item.status === "closed" && (
                    <Button size="sm" variant="secondary" loading={reopen.isPending && pendingReopenId === item.id} onClick={() => setPendingReopenId(item.id)}>反结账</Button>
                  )}
                </div>
              </li>
            ))}
          </ul>
        )}
      </Card>

      <ConfirmDialog
        open={pendingClose}
        title="确认关账"
        confirmText="确认关账"
        loading={close.isPending}
        onClose={() => setPendingClose(false)}
        onConfirm={() => close.mutate()}
      >
        将锁定 {month} 的收支、分摊与估值记录。
      </ConfirmDialog>

      <ConfirmDialog
        open={pendingReopenId !== null}
        title="确认反结账"
        confirmText="反结账"
        loading={reopen.isPending}
        onClose={() => setPendingReopenId(null)}
        onConfirm={() => pendingReopenId && reopen.mutate(pendingReopenId)}
      >
        反结账后该月份可再次修改。
      </ConfirmDialog>
    </div>
  );
}
