import { useEffect, useRef, useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowRight, Download, Pencil, RotateCcw, Search, Upload, X } from "lucide-react";
import * as api from "../../lib/api/client";
import { ApiError } from "../../lib/api/client";
import type { CSVImportResult, EconomicTransaction, TransactionType } from "../../lib/api/types";
import { Badge, Button, Card, ErrorNotice, ErrorState, Field, Input, LinkButton, Modal, PageHeader, PageLoading, Select, Textarea } from "../../components/ui";
import { BackButton } from "../../components/BackButton";
import { accountingStatusLabels, formatDate, paymentStatusLabels, quantityUnitLabels, todayString, transactionStatusLabels, transactionTypeLabels } from "../../lib/format";
import { useDebouncedValue } from "../../lib/useDebouncedValue";

const PAGE_SIZE = 30;

export function TransactionsPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const queryClient = useQueryClient();
  const fileInput = useRef<HTMLInputElement>(null);
  const typeParam = searchParams.get("type");
  const type: TransactionType | "" = typeParam === "expense" || typeParam === "revenue" ? typeParam : "";
  const from = searchParams.get("from") ?? "";
  const to = searchParams.get("to") ?? "";
  const categoryId = searchParams.get("category_id") ?? "";
  const batchId = searchParams.get("batch_id") ?? "";
  const sheepId = searchParams.get("sheep_id") ?? "";
  const qParam = searchParams.get("q") ?? "";
  const [q, setQ] = useState(qParam);
  const debouncedQ = useDebouncedValue(q.trim(), 300);
  const skipNextSearchSync = useRef(false);
  const [offset, setOffset] = useState(0);
  const [exporting, setExporting] = useState(false);
  const [exportError, setExportError] = useState<string | null>(null);
  const [importOpen, setImportOpen] = useState(false);
  const [importText, setImportText] = useState("");
  const [importFileName, setImportFileName] = useState<string | null>(null);
  const [importResult, setImportResult] = useState<CSVImportResult | null>(null);
  const [importError, setImportError] = useState<string | null>(null);
  const [reverseTarget, setReverseTarget] = useState<EconomicTransaction | null>(null);
  const [reverseDate, setReverseDate] = useState(todayString());
  const [reverseReason, setReverseReason] = useState("");
  const [reverseError, setReverseError] = useState<string | null>(null);

  const { data: categoryData } = useQuery({ queryKey: ["economics", "categories"], queryFn: api.getEconomicsCategories });
  const { data: batchData } = useQuery({ queryKey: ["economics", "batches"], queryFn: api.listBatches });

  const filters = { type, from, to, category_id: categoryId, batch_id: batchId, sheep_id: sheepId, q };
  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ["economics", "transactions", filters, offset],
    queryFn: () => api.listTransactions({ ...filters, limit: PAGE_SIZE, offset }),
  });

  const reverse = useMutation({
    mutationFn: () => api.reverseTransaction(reverseTarget!.id, { date: reverseDate, reason: reverseReason.trim() }),
    onSuccess: () => {
      setReverseTarget(null);
      setReverseReason("");
      setReverseError(null);
      void queryClient.invalidateQueries({ queryKey: ["economics"] });
      void queryClient.invalidateQueries({ queryKey: ["sheep"] });
    },
    onError: (err) => setReverseError(err instanceof ApiError ? err.message : "冲销失败，请稍后重试"),
  });

  const importCSV = useMutation({
    mutationFn: () => api.importTransactionsCSV(importText),
    onSuccess: (result) => {
      setImportResult(result);
      setImportError(null);
      setImportText("");
      void queryClient.invalidateQueries({ queryKey: ["economics"] });
      void queryClient.invalidateQueries({ queryKey: ["sheep"] });
    },
    onError: (err) => setImportError(err instanceof ApiError ? err.message : "导入失败，请检查 CSV 内容"),
  });

  useEffect(() => {
    if (skipNextSearchSync.current) {
      skipNextSearchSync.current = false;
      return;
    }
    setQ(qParam);
  }, [qParam]);

  useEffect(() => {
    if (debouncedQ === qParam) return;
    skipNextSearchSync.current = true;
    setOffset(0);
    setSearchParams(
      (previous) => {
        const next = new URLSearchParams(previous);
        if (debouncedQ) next.set("q", debouncedQ);
        else next.delete("q");
        return next;
      },
      { replace: true },
    );
  }, [debouncedQ, qParam, setSearchParams]);

  function updateFilter(key: string, value: string) {
    setOffset(0);
    setSearchParams(
      (previous) => {
        const next = new URLSearchParams(previous);
        if (value) next.set(key, value);
        else next.delete(key);
        return next;
      },
      { replace: true },
    );
  }

  function updateSheepFilter(value: string) {
    updateFilter("sheep_id", value);
  }

  function clearFilters() {
    setQ("");
    setOffset(0);
    setSearchParams({}, { replace: true });
  }

  async function exportCSV() {
    if (exporting) return;
    setExporting(true);
    setExportError(null);
    try {
      const blob = await api.exportTransactionsCSV(filters);
      const url = URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download = `economics-transactions-${todayString()}.csv`;
      document.body.appendChild(link);
      link.click();
      link.remove();
      URL.revokeObjectURL(url);
    } catch (err) {
      setExportError(err instanceof ApiError ? err.message : "导出失败，请稍后重试");
    } finally {
      setExporting(false);
    }
  }

  async function pickCSV(file: File | undefined) {
    if (!file) return;
    setImportError(null);
    setImportResult(null);
    try {
      const text = await file.text();
      setImportText(text);
      setImportFileName(file.name);
    } catch {
      setImportText("");
      setImportFileName(null);
      setImportError("读取文件失败");
    }
  }

  const categories = [...(categoryData?.cost_categories ?? []).map((item) => ({ id: item.id, label: `支出 · ${item.name}` })), ...(categoryData?.revenue_categories ?? []).map((item) => ({ id: item.id, label: `收入 · ${item.name}` }))];
  const items = data?.items ?? [];
  const total = data?.total ?? 0;
  const hasFilters = Boolean(type || from || to || categoryId || batchId || sheepId || q);

  return (
    <div className="space-y-4">
      <PageHeader
        eyebrow="ECONOMICS LEDGER"
        title="收支台账"
        back={<BackButton fallback="/economics" label="返回经济概览" />}
      />

      <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
        <LinkButton to={`/economics/transactions/new?type=expense${sheepId ? `&sheep_id=${sheepId}` : ""}`} variant="secondary" size="sm" className="w-full">记支出</LinkButton>
        <LinkButton to={`/economics/transactions/new?type=revenue${sheepId ? `&sheep_id=${sheepId}` : ""}`} variant="secondary" size="sm" className="w-full">记收入</LinkButton>
        <Button variant="secondary" size="sm" loading={exporting} onClick={() => void exportCSV()}><Download className="h-4 w-4" /> 导出 CSV</Button>
        <Button variant="secondary" size="sm" onClick={() => { setImportOpen(true); setImportText(""); setImportFileName(null); setImportResult(null); setImportError(null); }}><Upload className="h-4 w-4" /> 导入 CSV</Button>
      </div>
      <ErrorNotice message={exportError} />

      <Card className="space-y-3">
        <div className="grid grid-cols-2 gap-2">
          <Select value={type} onChange={(event) => updateFilter("type", event.target.value)} aria-label="收支类型">
            <option value="">全部收支</option>
            <option value="expense">支出</option>
            <option value="revenue">收入</option>
          </Select>
          <Select value={categoryId} onChange={(event) => updateFilter("category_id", event.target.value)} aria-label="分类">
            <option value="">全部分类</option>
            {categories.map((item) => <option key={item.id} value={item.id}>{item.label}</option>)}
          </Select>
          <Input type="date" value={from} onChange={(event) => updateFilter("from", event.target.value)} aria-label="开始日期" />
          <Input type="date" value={to} onChange={(event) => updateFilter("to", event.target.value)} aria-label="结束日期" />
          <Select value={batchId} onChange={(event) => updateFilter("batch_id", event.target.value)} aria-label="养殖批次">
            <option value="">全部批次</option>
            {(batchData?.items ?? []).map((item) => <option key={item.id} value={item.id}>{item.code} · {item.name}</option>)}
          </Select>
        </div>
        <Input
          value={q}
          onChange={(event) => setQ(event.target.value)}
          leadingIcon={Search}
          aria-label="搜索收支记录"
          placeholder="搜索摘要、供应商、买方、单据号、备注"
          trailing={
            q ? (
              <button
                type="button"
                aria-label="清空搜索"
                onClick={() => { setQ(""); updateFilter("q", ""); }}
                className="flex h-8 w-8 items-center justify-center rounded-lg text-muted transition-colors hover:bg-subtle hover:text-ink"
              >
                <X className="h-4 w-4" />
              </button>
            ) : undefined
          }
        />
        {sheepId && (
          <div className="flex items-center justify-between rounded-xl bg-brand-50 px-3 py-2 text-xs text-brand-800 ring-1 ring-inset ring-brand-100">
            <span>仅显示指定羊只</span>
            <button type="button" className="font-medium hover:underline" onClick={() => updateSheepFilter("")}>
              查看全部
            </button>
          </div>
        )}
        {hasFilters && (
          <Button type="button" variant="secondary" size="sm" onClick={clearFilters}>
            清空筛选
          </Button>
        )}
      </Card>

      {isLoading ? (
        <PageLoading label="正在加载收支台账" />
      ) : isError ? (
        <ErrorState title="收支台账加载失败" description={error instanceof Error ? error.message : undefined} onRetry={() => void refetch()} />
      ) : items.length === 0 ? (
        <Card className="text-center">
          <p className="text-sm text-muted">还没有符合条件的收支记录。</p>
          <LinkButton to="/economics/transactions/new?type=expense" size="sm" className="mt-4">记第一笔支出</LinkButton>
        </Card>
      ) : (
        <div className="space-y-3">
          <p className="px-1 text-xs text-muted">共 {total} 条记录</p>
          {items.map((item) => (
            <TransactionCard key={item.id} item={item} onReverse={() => { setReverseTarget(item); setReverseDate(item.transaction_date); setReverseReason(""); setReverseError(null); }} />
          ))}
          <div className="flex items-center justify-between gap-2 pt-1">
            <Button variant="secondary" size="sm" disabled={offset === 0} onClick={() => setOffset(Math.max(0, offset - PAGE_SIZE))}>上一页</Button>
            <span className="text-xs text-muted">{offset + 1}–{Math.min(offset + PAGE_SIZE, total)} / {total}</span>
            <Button variant="secondary" size="sm" disabled={offset + PAGE_SIZE >= total} onClick={() => setOffset(offset + PAGE_SIZE)}>下一页 <ArrowRight className="h-3.5 w-3.5" /></Button>
          </div>
        </div>
      )}

      <Modal
        open={importOpen}
        title="导入 CSV 收支记录"
        onClose={() => { if (!importCSV.isPending) setImportOpen(false); }}
        dismissible={!importCSV.isPending}
        footer={
          <>
            <Button variant="secondary" size="sm" onClick={() => setImportOpen(false)} disabled={importCSV.isPending}>关闭</Button>
            <Button size="sm" loading={importCSV.isPending} disabled={!importText.trim()} onClick={() => importCSV.mutate()}>开始导入</Button>
          </>
        }
      >
        <div className="space-y-3">
          <p className="text-sm leading-6 text-ink-soft">
            可导入导出文件。必填列：<code className="rounded bg-sunken px-1">type, transaction_date, category_code, amount</code>。
          </p>
          <input ref={fileInput} type="file" accept=".csv,text/csv" className="hidden" onChange={(event) => { void pickCSV(event.target.files?.[0]); event.target.value = ""; }} />
          <Button variant="secondary" size="sm" onClick={() => fileInput.current?.click()} disabled={importCSV.isPending}>
            {importFileName ? "重新选择 CSV 文件" : "选择 CSV 文件"}
          </Button>
          {importFileName && <p className="truncate text-xs text-muted">已选择：{importFileName}</p>}
          <ErrorNotice message={importError} />
          {importResult && (
            <div className="rounded-xl bg-brand-50 p-3 text-sm text-brand-900">
              <p className="font-medium">成功导入 {importResult.imported} 条</p>
              {importResult.errors.length > 0 && (
                <div className="mt-2">
                  <p className="text-xs font-medium text-danger-ink">有 {importResult.errors.length} 行未导入：</p>
                  <ul className="mt-1 max-h-40 list-disc overflow-y-auto pl-5 text-xs text-danger-ink">
                    {importResult.errors.map((message, index) => <li key={index}>{message}</li>)}
                  </ul>
                </div>
              )}
            </div>
          )}
        </div>
      </Modal>

      <Modal
        open={reverseTarget !== null}
        title="冲销交易记录"
        onClose={() => { if (!reverse.isPending) setReverseTarget(null); }}
        dismissible={!reverse.isPending}
        footer={
          <>
            <Button variant="secondary" size="sm" onClick={() => setReverseTarget(null)} disabled={reverse.isPending}>取消</Button>
            <Button variant="danger" size="sm" loading={reverse.isPending} disabled={!reverseDate} onClick={() => reverse.mutate()}>确认冲销</Button>
          </>
        }
      >
        <div className="space-y-3">
          <p className="text-sm leading-6 text-ink-soft">
            生成等额负数冲销记录，原记录保留并标记为已冲销。
          </p>
          {reverseTarget && (
            <div className="rounded-xl bg-subtle px-3 py-2 text-sm text-ink-soft">
              {formatDate(reverseTarget.transaction_date)} · {reverseTarget.cost_category?.name ?? reverseTarget.revenue_category?.name} · {reverseTarget.amount} 元
            </div>
          )}
          <Field label="冲销日期" required>
            <Input type="date" value={reverseDate} onChange={(event) => setReverseDate(event.target.value)} disabled={reverse.isPending} />
          </Field>
          <Field label="冲销原因">
            <Textarea value={reverseReason} onChange={(event) => setReverseReason(event.target.value)} placeholder="例如：金额录错、重复录入" disabled={reverse.isPending} />
          </Field>
          <ErrorNotice message={reverseError} />
        </div>
      </Modal>
    </div>
  );
}

function TransactionCard({ item, onReverse }: { item: EconomicTransaction; onReverse: () => void }) {
  const category = item.cost_category ?? item.revenue_category;
  const target = item.sheep
    ? `${item.sheep.sheep_code}${item.sheep.name ? ` ${item.sheep.name}` : ""}`
    : item.batch
        ? `批次：${item.batch.code} ${item.batch.name}`
        : "经营公共";
  const negative = item.amount.startsWith("-");
  const editable = item.status === "active" && !item.reversal_of_id;
  return (
    <Card className={item.status === "active" ? "" : "bg-subtle/70"}>
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-center gap-1.5">
            <Badge tone={item.type === "revenue" ? "emerald" : "amber"}>{transactionTypeLabels[item.type]}</Badge>
            <span className="text-xs text-muted">{formatDate(item.transaction_date)}</span>
            {item.status !== "active" && <Badge tone={item.status === "reversed" ? "violet" : "slate"}>{transactionStatusLabels[item.status]}</Badge>}
            {item.reversal_of_id && <Badge tone="violet">冲销记录</Badge>}
            {item.accounting_status === "pending" && <Badge tone="amber">{accountingStatusLabels.pending}</Badge>}
            {item.payment_status === "unpaid" && <Badge tone="sky">{paymentStatusLabels.unpaid}</Badge>}
          </div>
          <p className="mt-2 text-sm font-semibold text-ink">{item.description || category?.name || "未填写摘要"}</p>
          <p className="mt-0.5 text-xs text-muted">
            {category?.name} · {target}
            {item.quantity && item.quantity !== "0" ? ` · ${item.quantity} ${quantityUnitLabels[item.quantity_unit ?? ""] ?? item.quantity_unit ?? ""}` : ""}
            {item.supplier ? ` · 供应商：${item.supplier}` : ""}
            {item.buyer ? ` · 买方：${item.buyer}` : ""}
            {item.document_ref ? ` · 单据：${item.document_ref}` : ""}
          </p>
          {item.allocations.length > 0 && (
            <div className="mt-2 rounded-xl bg-subtle px-3 py-2 text-xs leading-5 text-ink-soft">
              <span className="font-medium text-ink-soft">成本分摊：</span>
              {item.allocations.map((alloc) => (
                <span key={alloc.id} className="mr-2 inline-block">
                  {alloc.sheep_code || alloc.batch_code || "对象"} {alloc.amount}
                </span>
              ))}
            </div>
          )}
          {item.notes && <p className="mt-1.5 text-xs leading-5 text-muted">{item.notes}</p>}
        </div>
        <div className="shrink-0 text-right">
          <p className={`text-lg font-bold tabular-nums ${item.type === "revenue" ? "text-brand-700" : "text-ink"} ${negative ? "line-through decoration-faint" : ""}`}>
            {item.amount}
          </p>
          <p className="text-[10px] text-faint">元</p>
          <div className="mt-2 flex flex-col items-end gap-1">
            {editable && (
              <Link to={`/economics/transactions/${item.id}/edit`} className="inline-flex min-h-8 items-center gap-1 rounded-md px-1 text-xs font-medium text-brand-700 hover:bg-brand-50">
                <Pencil className="h-3.5 w-3.5" /> 编辑
              </Link>
            )}
            {!editable && item.status !== "active" && (
              <Link to={`/economics/transactions/${item.id}/edit`} className="inline-flex items-center gap-1 text-xs font-medium text-muted hover:underline">
                查看
              </Link>
            )}
            {item.status === "active" && !item.reversal_of_id && (
              <button type="button" onClick={onReverse} className="inline-flex min-h-8 items-center gap-1 rounded-md px-1 text-xs font-medium text-danger-ink hover:bg-danger-soft">
                <RotateCcw className="h-3.5 w-3.5" /> 冲销
              </button>
            )}
          </div>
        </div>
      </div>
    </Card>
  );
}
