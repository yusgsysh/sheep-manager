import { useEffect, useRef, useState, type FormEvent } from "react";
import { Link, useNavigate, useParams, useSearchParams } from "react-router-dom";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, Plus, Trash2 } from "lucide-react";
import * as api from "../../lib/api/client";
import { ApiError } from "../../lib/api/client";
import type { TransactionInput } from "../../lib/api/client";
import type { TransactionType } from "../../lib/api/types";
import { Button, Card, CardTitle, ErrorNotice, ErrorState, Field, Input, LinkButton, PageHeader, PageLoading, Select, Textarea } from "../../components/ui";
import { todayString } from "../../lib/format";

interface AllocationRow {
  target_type: "sheep" | "flock" | "batch";
  target_id: string;
  amount: string;
  note: string;
}

export function TransactionFormPage() {
  const { id } = useParams<{ id?: string }>();
  const [searchParams] = useSearchParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const editing = Boolean(id);
  const loadedId = useRef<string | null>(null);

  const { data: categoryData } = useQuery({ queryKey: ["economics", "categories"], queryFn: api.getEconomicsCategories });
  const { data: sheepPage } = useQuery({ queryKey: ["sheep", "economics-options"], queryFn: () => api.listSheep({ limit: 200 }) });
  const { data: flockData } = useQuery({ queryKey: ["economics", "flocks"], queryFn: api.listFlocks });
  const { data: batchData } = useQuery({ queryKey: ["economics", "batches"], queryFn: api.listBatches });
  const { data: existing, isLoading, isError, error, refetch } = useQuery({
    queryKey: ["economics", "transaction", id],
    queryFn: () => api.getTransaction(id!),
    enabled: editing,
  });

  const [type, setType] = useState<TransactionType>((searchParams.get("type") === "revenue" ? "revenue" : "expense"));
  const [costCategoryId, setCostCategoryId] = useState("");
  const [revenueCategoryId, setRevenueCategoryId] = useState("");
  const [amount, setAmount] = useState("");
  const [date, setDate] = useState(todayString());
  const [quantity, setQuantity] = useState("");
  const [quantityUnit, setQuantityUnit] = useState("head");
  const [unitPrice, setUnitPrice] = useState("");
  const [description, setDescription] = useState("");
  const [supplier, setSupplier] = useState("");
  const [buyer, setBuyer] = useState("");
  const [documentRef, setDocumentRef] = useState("");
  const [notes, setNotes] = useState("");
  const [accountingStatus, setAccountingStatus] = useState("posted");
  const [paymentStatus, setPaymentStatus] = useState("paid");
  const [paymentDate, setPaymentDate] = useState("");
  const [recurrence, setRecurrence] = useState("one_time");
  const [recurrenceEndDate, setRecurrenceEndDate] = useState("");
  const [allocationMode, setAllocationMode] = useState<"direct" | "auto" | "manual">("direct");
  const [targetType, setTargetType] = useState<"none" | "sheep" | "flock" | "batch">("none");
  const [sheepId, setSheepId] = useState("");
  const [flockId, setFlockId] = useState("");
  const [batchId, setBatchId] = useState("");
  const [autoTargetType, setAutoTargetType] = useState<"flock" | "batch">("flock");
  const [autoTargetId, setAutoTargetId] = useState("");
  const [allocations, setAllocations] = useState<AllocationRow[]>([]);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [saving, setSaving] = useState(false);

  // Default category selection once categories are available for a new record.
  useEffect(() => {
    if (editing || !categoryData) return;
    if (!costCategoryId && categoryData.cost_categories[0]) setCostCategoryId(categoryData.cost_categories[0].id);
    if (!revenueCategoryId && categoryData.revenue_categories[0]) setRevenueCategoryId(categoryData.revenue_categories[0].id);
  }, [categoryData, editing, costCategoryId, revenueCategoryId]);

  // Prefill direct target from query parameters (from sheep/flock/batch pages).
  useEffect(() => {
    if (editing) return;
    const sheep = searchParams.get("sheep_id");
    const flock = searchParams.get("flock_id");
    const batch = searchParams.get("batch_id");
    if (sheep) {
      setTargetType("sheep");
      setSheepId(sheep);
      setAllocationMode("direct");
    } else if (flock) {
      setTargetType("flock");
      setFlockId(flock);
      setAllocationMode("direct");
    } else if (batch) {
      setTargetType("batch");
      setBatchId(batch);
      setAllocationMode("direct");
    }
  }, [editing, searchParams]);

  useEffect(() => {
    if (!existing || loadedId.current === existing.id) return;
    loadedId.current = existing.id;
    setType(existing.type);
    setCostCategoryId(existing.cost_category?.id ?? "");
    setRevenueCategoryId(existing.revenue_category?.id ?? "");
    setAmount(existing.amount);
    setDate(existing.transaction_date);
    setQuantity(existing.quantity === "0" ? "" : existing.quantity);
    setQuantityUnit(existing.quantity_unit || "head");
    setUnitPrice(existing.unit_price === "0.00" ? "" : existing.unit_price);
    setDescription(existing.description ?? "");
    setSupplier(existing.supplier ?? "");
    setBuyer(existing.buyer ?? "");
    setDocumentRef(existing.document_ref ?? "");
    setNotes(existing.notes ?? "");
    setAccountingStatus(existing.accounting_status);
    setPaymentStatus(existing.payment_status);
    setPaymentDate(existing.payment_date ?? "");
    setRecurrence(existing.recurrence);
    setRecurrenceEndDate(existing.recurrence_end_date ?? "");
    if (existing.allocations.length > 0) {
      setAllocationMode("manual");
      setAllocations(
        existing.allocations.map((item) => ({
          target_type: item.target_type,
          target_id: item.sheep_id ?? item.flock_id ?? item.batch_id ?? "",
          amount: item.amount,
          note: item.note ?? "",
        })),
      );
    } else if (existing.sheep) {
      setTargetType("sheep");
      setSheepId(existing.sheep.id);
    } else if (existing.flock) {
      setTargetType("flock");
      setFlockId(existing.flock.id);
    } else if (existing.batch) {
      setTargetType("batch");
      setBatchId(existing.batch.id);
    }
  }, [existing]);

  if (editing && isLoading) return <PageLoading label="正在加载交易记录" />;
  if (editing && (isError || !existing)) {
    return <ErrorState title="交易记录加载失败" description={error instanceof Error ? error.message : undefined} onRetry={() => void refetch()} />;
  }

  const costCategories = categoryData?.cost_categories ?? [];
  const revenueCategories = categoryData?.revenue_categories ?? [];
  const sheepOptions = sheepPage?.items ?? [];
  const flockOptions = flockData?.items ?? [];
  const batchOptions = batchData?.items ?? [];
  const readOnly = Boolean(existing && existing.status !== "active");

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (saving || readOnly) return;
    setErrorMessage(null);
    setFieldErrors({});
    setSaving(true);
    try {
      const input: TransactionInput = {
        type,
        amount: amount.trim(),
        transaction_date: date,
        quantity: quantity.trim(),
        quantity_unit: quantityUnit,
        unit_price: unitPrice.trim(),
        description: description.trim(),
        supplier: supplier.trim(),
        buyer: buyer.trim(),
        document_ref: documentRef.trim(),
        notes: notes.trim(),
        accounting_status: accountingStatus,
        payment_status: paymentStatus,
        payment_date: paymentDate,
        recurrence,
        recurrence_end_date: recurrence === "one_time" ? "" : recurrenceEndDate,
      };
      if (type === "expense") {
        input.cost_category_id = costCategoryId;
      } else {
        input.revenue_category_id = revenueCategoryId;
      }
      if (type === "expense" && allocationMode === "auto") {
        input.auto_allocate = { target_type: autoTargetType, target_id: autoTargetType === "flock" ? autoTargetId : autoTargetId };
      } else if (type === "expense" && allocationMode === "manual") {
        input.allocations = allocations
          .filter((row) => row.target_id && row.amount.trim())
          .map((row) => ({ target_type: row.target_type, target_id: row.target_id, amount: row.amount.trim(), note: row.note.trim() }));
      } else if (targetType === "sheep") {
        input.sheep_id = sheepId;
      } else if (targetType === "flock") {
        input.flock_id = flockId;
      } else if (targetType === "batch") {
        input.batch_id = batchId;
      }
      if (editing) {
        await api.updateTransaction(id!, input);
      } else {
        await api.createTransaction(input);
      }
      void queryClient.invalidateQueries({ queryKey: ["economics"] });
      void queryClient.invalidateQueries({ queryKey: ["sheep"] });
      navigate("/economics/transactions", { replace: true });
    } catch (err) {
      if (err instanceof ApiError) {
        setErrorMessage(err.message);
        setFieldErrors(err.fields ?? {});
      } else {
        setErrorMessage("保存失败，请稍后重试");
      }
    } finally {
      setSaving(false);
    }
  }

  function updateAllocation(index: number, patch: Partial<AllocationRow>) {
    setAllocations((rows) => rows.map((row, i) => (i === index ? { ...row, ...patch } : row)));
  }

  return (
    <div className="space-y-4">
      <PageHeader
        eyebrow="ECONOMICS LEDGER"
        title={editing ? (readOnly ? "查看交易记录" : "编辑交易记录") : type === "expense" ? "记一笔支出" : "记一笔收入"}
        subtitle="金额请填写到分，例如 128.50"
        back={<Link to="/economics/transactions" className="-ml-2 rounded-full p-2 text-stone-500 hover:bg-white hover:text-stone-900" aria-label="返回交易列表"><ArrowLeft className="h-5 w-5" /></Link>}
      />
      {readOnly && existing && (
        <Card className="border-amber-200 bg-amber-50/60">
          <p className="text-sm text-amber-800">该记录已{existing.status === "reversed" ? "冲销" : "作废"}，只能查看不能修改。</p>
          {existing.reversal_of_id && (
            <LinkButton to={`/economics/transactions/${existing.reversal_of_id}/edit`} size="sm" variant="secondary" className="mt-3">查看原记录</LinkButton>
          )}
        </Card>
      )}
      <form onSubmit={submit} className="space-y-4">
        <Card className="space-y-4">
          <div className="grid grid-cols-2 gap-2 rounded-2xl bg-stone-100 p-1">
            <button
              type="button"
              disabled={readOnly || saving}
              onClick={() => setType("expense")}
              className={`h-10 rounded-xl text-sm font-medium transition ${type === "expense" ? "bg-white text-rose-700 shadow-sm" : "text-stone-500"}`}
            >
              支出 / 成本
            </button>
            <button
              type="button"
              disabled={readOnly || saving}
              onClick={() => setType("revenue")}
              className={`h-10 rounded-xl text-sm font-medium transition ${type === "revenue" ? "bg-white text-brand-700 shadow-sm" : "text-stone-500"}`}
            >
              收入 / 销售
            </button>
          </div>

          <Field label={type === "expense" ? "成本分类" : "收入分类"} required error={fieldErrors.cost_category_id || fieldErrors.revenue_category_id}>
            {type === "expense" ? (
              <Select value={costCategoryId} onChange={(event) => setCostCategoryId(event.target.value)} disabled={readOnly || saving}>
                {costCategories.map((item) => (
                  <option key={item.id} value={item.id}>{item.name}（{item.kind === "direct" ? "直接" : "间接"}）</option>
                ))}
              </Select>
            ) : (
              <Select value={revenueCategoryId} onChange={(event) => setRevenueCategoryId(event.target.value)} disabled={readOnly || saving}>
                {revenueCategories.map((item) => (
                  <option key={item.id} value={item.id}>{item.name}</option>
                ))}
              </Select>
            )}
          </Field>

          <div className="grid grid-cols-2 gap-3">
            <Field label="金额（元）" required error={fieldErrors.amount}>
              <Input value={amount} onChange={(event) => setAmount(event.target.value)} inputMode="decimal" placeholder="0.00" disabled={readOnly || saving} />
            </Field>
            <Field label="发生日期" required error={fieldErrors.transaction_date}>
              <Input type="date" value={date} onChange={(event) => setDate(event.target.value)} disabled={readOnly || saving} />
            </Field>
          </div>

          <div className="grid grid-cols-3 gap-2">
            <Field label="数量" error={fieldErrors.quantity}>
              <Input value={quantity} onChange={(event) => setQuantity(event.target.value)} inputMode="decimal" placeholder="可留空" disabled={readOnly || saving} />
            </Field>
            <Field label="单位">
              <Select value={quantityUnit} onChange={(event) => setQuantityUnit(event.target.value)} disabled={readOnly || saving}>
                <option value="head">只</option>
                <option value="kg">公斤</option>
                <option value="jin">斤</option>
                <option value="g">克</option>
                <option value="other">其他</option>
              </Select>
            </Field>
            <Field label="单价（元）" error={fieldErrors.unit_price}>
              <Input value={unitPrice} onChange={(event) => setUnitPrice(event.target.value)} inputMode="decimal" placeholder="可留空" disabled={readOnly || saving} />
            </Field>
          </div>

          <Field label="摘要">
            <Input value={description} onChange={(event) => setDescription(event.target.value)} placeholder={type === "expense" ? "例如：育肥羊精饲料" : "例如：出售育肥羊"} maxLength={255} disabled={readOnly || saving} />
          </Field>

          {type === "expense" ? (
            <Field label="供应商">
              <Input value={supplier} onChange={(event) => setSupplier(event.target.value)} placeholder="可留空" disabled={readOnly || saving} />
            </Field>
          ) : (
            <Field label="买方">
              <Input value={buyer} onChange={(event) => setBuyer(event.target.value)} placeholder="可留空" disabled={readOnly || saving} />
            </Field>
          )}
          <Field label="业务单据 / 采购记录号">
            <Input value={documentRef} onChange={(event) => setDocumentRef(event.target.value)} placeholder="可留空" disabled={readOnly || saving} />
          </Field>
        </Card>

        <Card className="space-y-4">
          <CardTitle>业务归属与成本分摊</CardTitle>
          {type === "expense" && (
            <div className="grid grid-cols-3 gap-2 rounded-2xl bg-stone-100 p-1">
              {(["direct", "auto", "manual"] as const).map((mode) => (
                <button
                  key={mode}
                  type="button"
                  disabled={readOnly || saving}
                  onClick={() => setAllocationMode(mode)}
                  className={`h-9 rounded-xl text-xs font-medium transition ${allocationMode === mode ? "bg-white text-brand-700 shadow-sm" : "text-stone-500"}`}
                >
                  {mode === "direct" ? "直接归属" : mode === "auto" ? "按成员均摊" : "手动分摊"}
                </button>
              ))}
            </div>
          )}

          {(type === "revenue" || allocationMode === "direct") && (
            <div className="space-y-3">
              <Field label="归属对象">
                <Select
                  value={targetType}
                  onChange={(event) => setTargetType(event.target.value as typeof targetType)}
                  disabled={readOnly || saving}
                >
                  <option value="none">不指定（经营公共口径）</option>
                  <option value="sheep">指定羊只</option>
                  <option value="flock">指定羊群</option>
                  <option value="batch">指定养殖批次</option>
                </Select>
              </Field>
              {targetType === "sheep" && (
                <Field label="选择羊只" required error={fieldErrors.sheep_id}>
                  <Select value={sheepId} onChange={(event) => setSheepId(event.target.value)} disabled={readOnly || saving}>
                    <option value="">请选择</option>
                    {sheepOptions.map((item) => (
                      <option key={item.id} value={item.id}>{item.sheep_code} {item.name || ""}</option>
                    ))}
                  </Select>
                </Field>
              )}
              {targetType === "flock" && (
                <Field label="选择羊群" required error={fieldErrors.flock_id}>
                  <Select value={flockId} onChange={(event) => setFlockId(event.target.value)} disabled={readOnly || saving}>
                    <option value="">请选择</option>
                    {flockOptions.map((item) => (
                      <option key={item.id} value={item.id}>{item.name}（{item.sheep_count} 只）</option>
                    ))}
                  </Select>
                </Field>
              )}
              {targetType === "batch" && (
                <Field label="选择养殖批次" required error={fieldErrors.batch_id}>
                  <Select value={batchId} onChange={(event) => setBatchId(event.target.value)} disabled={readOnly || saving}>
                    <option value="">请选择</option>
                    {batchOptions.map((item) => (
                      <option key={item.id} value={item.id}>{item.code} · {item.name}</option>
                    ))}
                  </Select>
                </Field>
              )}
            </div>
          )}

          {type === "expense" && allocationMode === "auto" && (
            <div className="space-y-3">
              <p className="text-xs leading-5 text-stone-500">按所选羊群或批次内的在养羊只平均分摊，分位差额按羊只顺序分配，合计始终等于支出金额。</p>
              <Field label="分摊范围">
                <Select value={autoTargetType} onChange={(event) => { setAutoTargetType(event.target.value as "flock" | "batch"); setAutoTargetId(""); }} disabled={readOnly || saving}>
                  <option value="flock">按羊群成员</option>
                  <option value="batch">按批次成员</option>
                </Select>
              </Field>
              <Field label={autoTargetType === "flock" ? "目标羊群" : "目标批次"} required error={fieldErrors["auto_allocate.target_id"]}>
                <Select value={autoTargetId} onChange={(event) => setAutoTargetId(event.target.value)} disabled={readOnly || saving}>
                  <option value="">请选择</option>
                  {autoTargetType === "flock"
                    ? flockOptions.map((item) => <option key={item.id} value={item.id}>{item.name}（{item.sheep_count} 只）</option>)
                    : batchOptions.map((item) => <option key={item.id} value={item.id}>{item.code} · {item.name}</option>)}
                </Select>
              </Field>
            </div>
          )}

          {type === "expense" && allocationMode === "manual" && (
            <div className="space-y-3">
              <p className="text-xs leading-5 text-stone-500">各行分摊金额合计必须等于支出总额。可分摊到羊只、羊群或批次。</p>
              {allocations.map((row, index) => (
                <div key={index} className="space-y-2 rounded-xl border border-stone-200 bg-stone-50/70 p-3">
                  <div className="flex items-center justify-between">
                    <span className="text-xs font-medium text-stone-500">分摊 {index + 1}</span>
                    <button type="button" className="rounded-lg p-1 text-rose-600 hover:bg-rose-50" onClick={() => setAllocations((rows) => rows.filter((_, i) => i !== index))} disabled={readOnly || saving} aria-label="删除分摊">
                      <Trash2 className="h-4 w-4" />
                    </button>
                  </div>
                  <div className="grid grid-cols-2 gap-2">
                    <Select value={row.target_type} onChange={(event) => updateAllocation(index, { target_type: event.target.value as AllocationRow["target_type"], target_id: "" })} disabled={readOnly || saving}>
                      <option value="sheep">羊只</option>
                      <option value="flock">羊群</option>
                      <option value="batch">批次</option>
                    </Select>
                    <Input value={row.amount} onChange={(event) => updateAllocation(index, { amount: event.target.value })} inputMode="decimal" placeholder="金额" disabled={readOnly || saving} />
                  </div>
                  <Select value={row.target_id} onChange={(event) => updateAllocation(index, { target_id: event.target.value })} disabled={readOnly || saving}>
                    <option value="">选择对象</option>
                    {row.target_type === "sheep" && sheepOptions.map((item) => <option key={item.id} value={item.id}>{item.sheep_code} {item.name || ""}</option>)}
                    {row.target_type === "flock" && flockOptions.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
                    {row.target_type === "batch" && batchOptions.map((item) => <option key={item.id} value={item.id}>{item.code} · {item.name}</option>)}
                  </Select>
                  <Input value={row.note} onChange={(event) => updateAllocation(index, { note: event.target.value })} placeholder="分摊备注（可选）" disabled={readOnly || saving} />
                </div>
              ))}
              {!readOnly && (
                <Button type="button" variant="secondary" size="sm" onClick={() => setAllocations((rows) => [...rows, { target_type: "sheep", target_id: "", amount: "", note: "" }])}>
                  <Plus className="h-4 w-4" /> 添加分摊行
                </Button>
              )}
              {Object.entries(fieldErrors)
                .filter(([key]) => key.startsWith("allocations"))
                .map(([key, message]) => (
                  <p key={key} className="text-xs font-medium text-rose-600" role="alert">{message}</p>
                ))}
            </div>
          )}
          {fieldErrors.target && <p className="text-xs font-medium text-rose-600" role="alert">{fieldErrors.target}</p>}
        </Card>

        <Card className="space-y-4">
          <CardTitle>收付、核算与周期</CardTitle>
          <div className="grid grid-cols-2 gap-3">
            <Field label="收付状态">
              <Select value={paymentStatus} onChange={(event) => setPaymentStatus(event.target.value)} disabled={readOnly || saving}>
                <option value="paid">已收付（现金口径）</option>
                <option value="unpaid">未收付（应收应付）</option>
              </Select>
            </Field>
            <Field label="收付日期" error={fieldErrors.payment_date}>
              <Input type="date" value={paymentDate} onChange={(event) => setPaymentDate(event.target.value)} disabled={readOnly || saving} />
            </Field>
          </div>
          <Field label="核算状态" hint="待入账记录保留在台账中，但不计入经营利润与资产累计。">
            <Select value={accountingStatus} onChange={(event) => setAccountingStatus(event.target.value)} disabled={readOnly || saving}>
              <option value="posted">已入账（权责发生制口径）</option>
              <option value="pending">待入账</option>
            </Select>
          </Field>
          {type === "expense" && (
            <div className="grid grid-cols-2 gap-3">
              <Field label="支出周期">
                <Select value={recurrence} onChange={(event) => setRecurrence(event.target.value)} disabled={readOnly || saving}>
                  <option value="one_time">一次性</option>
                  <option value="monthly">每月</option>
                  <option value="quarterly">每季度</option>
                  <option value="yearly">每年</option>
                </Select>
              </Field>
              {recurrence !== "one_time" && (
                <Field label="周期结束日期" required error={fieldErrors.recurrence_end_date}>
                  <Input type="date" value={recurrenceEndDate} min={date} onChange={(event) => setRecurrenceEndDate(event.target.value)} disabled={readOnly || saving} />
                </Field>
              )}
            </div>
          )}
          {editing && existing?.recurrence !== "one_time" && (
            <p className="text-xs leading-5 text-stone-500">该记录属于周期性台账，编辑只影响当前这一期，不会重新生成其他期。</p>
          )}
          <Field label="备注">
            <Textarea value={notes} onChange={(event) => setNotes(event.target.value)} disabled={readOnly || saving} />
          </Field>
        </Card>

        <ErrorNotice message={errorMessage} />
        {!readOnly && (
          <Button type="submit" className="w-full" loading={saving}>保存交易记录</Button>
        )}
      </form>
    </div>
  );
}
