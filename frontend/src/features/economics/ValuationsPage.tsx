import { useEffect, useState, type FormEvent } from "react";
import { useSearchParams } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus } from "lucide-react";
import * as api from "../../lib/api/client";
import { ApiError } from "../../lib/api/client";
import type { ValuationEntryType } from "../../lib/api/types";
import { Badge, Button, Card, ErrorNotice, ErrorState, Field, Input, Modal, PageHeader, PageLoading, Select, Textarea } from "../../components/ui";
import { BackButton } from "../../components/BackButton";
import { formatDate, todayString, valuationEntryLabels } from "../../lib/format";

export function ValuationsPage() {
  const queryClient = useQueryClient();
  const [searchParams, setSearchParams] = useSearchParams();
  const sheepFilter = searchParams.get("sheep_id") ?? "";
  const [offset, setOffset] = useState(0);
  useEffect(() => {
    setOffset(0);
  }, [sheepFilter]);
  const [open, setOpen] = useState(false);
  const [sheepId, setSheepId] = useState("");
  const [date, setDate] = useState(todayString());
  const [entryType, setEntryType] = useState<ValuationEntryType>("manual_adjustment");
  const [amount, setAmount] = useState("");
  const [estimate, setEstimate] = useState("");
  const [basis, setBasis] = useState("");
  const [formError, setFormError] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});

  const { data: sheepPage } = useQuery({ queryKey: ["sheep", "economics-options"], queryFn: () => api.listSheep({ limit: 200 }) });
  const { data: assets } = useQuery({ queryKey: ["economics", "dashboard", {}], queryFn: () => api.economicsDashboard({}) });
  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ["economics", "valuations", sheepFilter, offset],
    queryFn: () => api.listValuations({ sheep_id: sheepFilter, limit: 50, offset }),
  });

  const create = useMutation({
    mutationFn: () =>
      api.createValuation({
        sheep_id: sheepId,
        valuation_date: date,
        entry_type: entryType,
        amount: amount.trim(),
        estimated_sale_value: estimate.trim(),
        basis: basis.trim(),
      }),
    onSuccess: () => {
      setOpen(false);
      setSheepId("");
      setAmount("");
      setEstimate("");
      setBasis("");
      setFormError(null);
      setFieldErrors({});
      void queryClient.invalidateQueries({ queryKey: ["economics"] });
      void queryClient.invalidateQueries({ queryKey: ["sheep"] });
    },
    onError: (err) => {
      if (err instanceof ApiError) {
        setFormError(err.message);
        setFieldErrors(err.fields ?? {});
      } else {
        setFormError("保存失败，请稍后重试");
      }
    },
  });

  function submit(event: FormEvent) {
    event.preventDefault();
    if (create.isPending) return;
    setFormError(null);
    setFieldErrors({});
    create.mutate();
  }

  function openCreate() {
    const activeFilter = sheepFilter && (sheepPage?.items ?? []).some((item) => item.id === sheepFilter && item.status === "active");
    setSheepId(activeFilter ? sheepFilter : "");
    setDate(todayString());
    setEntryType("manual_adjustment");
    setAmount("");
    setEstimate("");
    setBasis("");
    setFormError(null);
    setFieldErrors({});
    setOpen(true);
  }

  function updateSheepFilter(value: string) {
    setOffset(0);
    setSearchParams(
      (previous) => {
        const next = new URLSearchParams(previous);
        if (value) next.set("sheep_id", value);
        else next.delete("sheep_id");
        return next;
      },
      { replace: true },
    );
  }

  const items = data?.items ?? [];
  const total = data?.total ?? 0;
  const sheepOptions = sheepPage?.items ?? [];

  return (
    <div className="space-y-4">
      <PageHeader
        eyebrow="BIOLOGICAL ASSETS"
        title="生物资产估值"
        subtitle="累计羊只成本价值、人工调整依据与处置核销台账"
        back={<BackButton fallback="/economics" label="返回经济概览" />}
        action={<Button size="sm" onClick={openCreate}><Plus className="h-4 w-4" /> 登记估值</Button>}
      />

      {assets && (
        <div className="grid grid-cols-3 gap-2">
          <Card className="p-3"><p className="text-[11px] text-stone-500">在养存栏</p><p className="mt-1 text-lg font-bold tabular-nums text-stone-900">{assets.current_assets.active_sheep} 只</p></Card>
          <Card className="p-3"><p className="text-[11px] text-stone-500">账面价值</p><p className="mt-1 text-lg font-bold tabular-nums text-stone-900">{assets.current_assets.book_value}</p></Card>
          <Card className="p-3"><p className="text-[11px] text-stone-500">预计销售价值</p><p className="mt-1 text-lg font-bold tabular-nums text-stone-900">{assets.current_assets.estimated_sale_value}</p></Card>
        </div>
      )}

      <Card className="space-y-3">
        <Field label="按羊只筛选">
          <Select value={sheepFilter} onChange={(event) => updateSheepFilter(event.target.value)}>
            <option value="">全部羊只</option>
            {sheepOptions.map((item) => <option key={item.id} value={item.id}>{item.sheep_code} {item.name || ""}（{item.status === "active" ? "在养" : "已离栏"}）</option>)}
          </Select>
        </Field>
        <p className="text-xs leading-5 text-stone-500">购入成本、直接归集到羊只的支出会自动累计账面价值；出售、死亡或淘汰时系统自动生成核销记录。</p>
      </Card>

      {isLoading ? (
        <PageLoading label="正在加载资产估值" />
      ) : isError ? (
        <ErrorState title="估值台账加载失败" description={error instanceof Error ? error.message : undefined} onRetry={() => void refetch()} />
      ) : items.length === 0 ? (
        <Card><p className="text-center text-sm text-stone-500">还没有估值记录。</p></Card>
      ) : (
        <div className="space-y-3">
          <p className="px-1 text-xs text-stone-500">共 {total} 条估值记录</p>
          {items.map((item) => {
            const negative = item.amount.startsWith("-");
            return (
              <Card key={item.id}>
                <div className="flex items-start justify-between gap-3">
                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-1.5">
                      <Badge tone={item.entry_type === "write_off" || item.entry_type === "reversal" ? "rose" : "brand"}>{valuationEntryLabels[item.entry_type]}</Badge>
                      <span className="text-xs text-stone-500">{formatDate(item.valuation_date)}</span>
                      {item.sheep && <span className="text-xs font-medium text-stone-700">{item.sheep.sheep_code} {item.sheep.name || ""}</span>}
                    </div>
                    {item.basis && <p className="mt-2 text-sm leading-6 text-stone-600">{item.basis}</p>}
                    {item.estimated_sale_value && <p className="mt-1 text-xs text-stone-500">预计销售价值：{item.estimated_sale_value} 元</p>}
                  </div>
                  <div className="shrink-0 text-right">
                    <p className={`text-base font-bold tabular-nums ${negative ? "text-rose-700" : "text-brand-700"}`}>{item.amount}</p>
                    <p className="text-[10px] text-stone-400">元</p>
                  </div>
                </div>
              </Card>
            );
          })}
          <div className="flex justify-between gap-2">
            <Button variant="secondary" size="sm" disabled={offset === 0} onClick={() => setOffset(Math.max(0, offset - 50))}>上一页</Button>
            <Button variant="secondary" size="sm" disabled={offset + 50 >= total} onClick={() => setOffset(offset + 50)}>下一页</Button>
          </div>
        </div>
      )}

      <Modal
        open={open}
        title="登记资产估值"
        onClose={() => { if (!create.isPending) setOpen(false); }}
        dismissible={!create.isPending}
        footer={
          <>
            <Button variant="secondary" size="sm" onClick={() => { if (!create.isPending) setOpen(false); }} disabled={create.isPending}>取消</Button>
            <Button size="sm" type="submit" form="valuation-form" loading={create.isPending}>保存估值</Button>
          </>
        }
      >
        <form id="valuation-form" onSubmit={submit} className="space-y-3">
          <Field label="羊只" required error={fieldErrors.sheep_id}>
            <Select value={sheepId} onChange={(event) => setSheepId(event.target.value)} disabled={create.isPending}>
              <option value="">请选择在养羊只</option>
              {sheepOptions.filter((item) => item.status === "active").map((item) => <option key={item.id} value={item.id}>{item.sheep_code} {item.name || ""}</option>)}
            </Select>
          </Field>
          <Field label="估值日期" required error={fieldErrors.valuation_date}>
            <Input type="date" value={date} onChange={(event) => setDate(event.target.value)} disabled={create.isPending} />
          </Field>
          <Field label="估值类型" required error={fieldErrors.entry_type}>
            <Select value={entryType} onChange={(event) => setEntryType(event.target.value as ValuationEntryType)} disabled={create.isPending}>
              <option value="purchase">购入成本</option>
              <option value="self_raised">自繁培育成本</option>
              <option value="cost_accumulation">成本累计调整</option>
              <option value="manual_adjustment">人工调整估值</option>
            </Select>
          </Field>
          <Field label="金额（元）" required error={fieldErrors.amount} hint="人工调整可填写负数，其余类型须大于 0">
            <Input value={amount} onChange={(event) => setAmount(event.target.value)} inputMode="decimal" placeholder="0.00" disabled={create.isPending} />
          </Field>
          <Field label="预计销售价值（元）" error={fieldErrors.estimated_sale_value} hint="可选。只影响资产参考价值，不计入经营收入。">
            <Input value={estimate} onChange={(event) => setEstimate(event.target.value)} inputMode="decimal" placeholder="可留空" disabled={create.isPending} />
          </Field>
          <Field label="估值依据" required={entryType === "manual_adjustment"} error={fieldErrors.basis}>
            <Textarea value={basis} onChange={(event) => setBasis(event.target.value)} placeholder="例如：市场行情调整、培育饲料与人工累计" disabled={create.isPending} />
          </Field>
          <ErrorNotice message={formError} />
        </form>
      </Modal>
    </div>
  );
}
