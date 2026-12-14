import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, Package, Pencil, Plus } from "lucide-react";
import * as api from "../../lib/api/client";
import { ApiError } from "../../lib/api/client";
import type { ProductionBatch } from "../../lib/api/types";
import { Badge, Button, Card, ErrorNotice, ErrorState, Field, Input, LinkButton, Modal, PageHeader, PageLoading, Select, Textarea } from "../../components/ui";
import { batchStatusLabels, formatDate, todayString } from "../../lib/format";

export function BatchesPage() {
  const queryClient = useQueryClient();
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<ProductionBatch | null>(null);
  const [code, setCode] = useState("");
  const [name, setName] = useState("");
  const [startDate, setStartDate] = useState(todayString());
  const [endDate, setEndDate] = useState("");
  const [status, setStatus] = useState<"active" | "closed">("active");
  const [notes, setNotes] = useState("");
  const [formError, setFormError] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});

  const { data, isLoading, isError, error, refetch } = useQuery({ queryKey: ["economics", "batches"], queryFn: api.listBatches });

  const save = useMutation({
    mutationFn: () => {
      const input = { code: code.trim(), name: name.trim(), start_date: startDate, end_date: endDate, status, notes: notes.trim() };
      return editing ? api.updateBatch(editing.id, input) : api.createBatch(input);
    },
    onSuccess: () => {
      setOpen(false);
      setEditing(null);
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

  function openCreate() {
    setEditing(null);
    setCode("");
    setName("");
    setStartDate(todayString());
    setEndDate("");
    setStatus("active");
    setNotes("");
    setFormError(null);
    setFieldErrors({});
    setOpen(true);
  }

  function openEdit(item: ProductionBatch) {
    setEditing(item);
    setCode(item.code);
    setName(item.name);
    setStartDate(item.start_date);
    setEndDate(item.end_date ?? "");
    setStatus(item.status);
    setNotes(item.notes ?? "");
    setFormError(null);
    setFieldErrors({});
    setOpen(true);
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    if (save.isPending) return;
    setFormError(null);
    setFieldErrors({});
    save.mutate();
  }

  const items = data?.items ?? [];
  return (
    <div className="space-y-4">
      <PageHeader
        eyebrow="PRODUCTION BATCHES"
        title="养殖批次核算"
        subtitle="按批次分析投入产出、利润与投资回报率 ROI"
        back={<Link to="/economics" className="-ml-2 rounded-full p-2 text-stone-500 hover:bg-white hover:text-stone-900" aria-label="返回经济概览"><ArrowLeft className="h-5 w-5" /></Link>}
        action={<Button size="sm" onClick={openCreate}><Plus className="h-4 w-4" /> 新建批次</Button>}
      />
      <Card className="bg-white/65">
        <p className="text-xs leading-5 text-stone-500">在羊只档案中将羊只归入养殖批次。批次 ROI = 净利润 ÷ 总成本 × 100%。</p>
      </Card>

      {isLoading ? (
        <PageLoading label="正在加载养殖批次" />
      ) : isError ? (
        <ErrorState title="批次加载失败" description={error instanceof Error ? error.message : undefined} onRetry={() => void refetch()} />
      ) : items.length === 0 ? (
        <Card className="text-center py-8">
          <Package className="mx-auto h-8 w-8 text-brand-500" />
          <p className="mt-2 text-sm text-stone-500">还没有养殖批次。</p>
          <Button size="sm" className="mt-4" onClick={openCreate}><Plus className="h-4 w-4" /> 新建批次</Button>
        </Card>
      ) : (
        <div className="space-y-3">
          {items.map((item) => (
            <Card key={item.id}>
              <div className="flex items-start justify-between gap-3">
                <div className="min-w-0">
                  <div className="flex flex-wrap items-center gap-1.5">
                    <p className="text-base font-semibold text-stone-900">{item.code} · {item.name}</p>
                    <Badge tone={item.status === "active" ? "emerald" : "slate"}>{batchStatusLabels[item.status]}</Badge>
                  </div>
                  <p className="mt-1 text-xs text-stone-500">
                    开始 {formatDate(item.start_date)}{item.end_date ? ` · 结束 ${formatDate(item.end_date)}` : ""} · {item.sheep_count} 只
                  </p>
                  {item.notes && <p className="mt-1.5 text-xs leading-5 text-stone-500">{item.notes}</p>}
                </div>
                <button type="button" className="rounded-lg p-2 text-stone-500 hover:bg-stone-100" onClick={() => openEdit(item)} aria-label="编辑批次">
                  <Pencil className="h-4 w-4" />
                </button>
              </div>
              <div className="mt-3 flex flex-wrap gap-2">
                <LinkButton to={`/economics/transactions?batch_id=${item.id}`} size="sm" variant="secondary">收支明细</LinkButton>
                <LinkButton to={`/economics/transactions/new?type=expense&batch_id=${item.id}`} size="sm" variant="secondary">记支出</LinkButton>
                <LinkButton to={`/economics/transactions/new?type=revenue&batch_id=${item.id}`} size="sm" variant="secondary">记收入</LinkButton>
              </div>
            </Card>
          ))}
        </div>
      )}

      <Modal
        open={open}
        title={editing ? "编辑养殖批次" : "新建养殖批次"}
        onClose={() => { if (!save.isPending) setOpen(false); }}
        dismissible={!save.isPending}
        footer={
          <>
            <Button variant="secondary" size="sm" onClick={() => setOpen(false)} disabled={save.isPending}>取消</Button>
            <Button size="sm" type="submit" form="batch-form" loading={save.isPending}>保存</Button>
          </>
        }
      >
        <form id="batch-form" onSubmit={submit} className="space-y-3">
          <Field label="批次编号" error={fieldErrors.code} hint="留空自动生成，创建后用于导入导出匹配">
            <Input value={code} onChange={(event) => setCode(event.target.value)} maxLength={50} placeholder="例如：B-2026-01" disabled={save.isPending || Boolean(editing)} />
          </Field>
          <Field label="批次名称" required error={fieldErrors.name}>
            <Input value={name} onChange={(event) => setName(event.target.value)} maxLength={100} placeholder="例如：春季育肥一批" disabled={save.isPending} />
          </Field>
          <div className="grid grid-cols-2 gap-3">
            <Field label="开始日期" required error={fieldErrors.start_date}>
              <Input type="date" value={startDate} onChange={(event) => setStartDate(event.target.value)} disabled={save.isPending} />
            </Field>
            <Field label="结束日期" error={fieldErrors.end_date}>
              <Input type="date" value={endDate} onChange={(event) => setEndDate(event.target.value)} disabled={save.isPending} />
            </Field>
          </div>
          <Field label="批次状态">
            <Select value={status} onChange={(event) => setStatus(event.target.value as "active" | "closed")} disabled={save.isPending}>
              <option value="active">进行中</option>
              <option value="closed">已结束</option>
            </Select>
          </Field>
          <Field label="备注">
            <Textarea value={notes} onChange={(event) => setNotes(event.target.value)} disabled={save.isPending} />
          </Field>
          <ErrorNotice message={formError} />
        </form>
      </Modal>
    </div>
  );
}
