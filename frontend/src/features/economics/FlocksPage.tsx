import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, Layers, Pencil, Plus } from "lucide-react";
import * as api from "../../lib/api/client";
import { ApiError } from "../../lib/api/client";
import type { Flock } from "../../lib/api/types";
import { Badge, Button, Card, ErrorNotice, ErrorState, Field, Input, LinkButton, Modal, PageHeader, PageLoading, Select, Textarea } from "../../components/ui";

export function FlocksPage() {
  const queryClient = useQueryClient();
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<Flock | null>(null);
  const [name, setName] = useState("");
  const [location, setLocation] = useState("");
  const [notes, setNotes] = useState("");
  const [active, setActive] = useState(true);
  const [formError, setFormError] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});

  const { data, isLoading, isError, error, refetch } = useQuery({ queryKey: ["economics", "flocks"], queryFn: api.listFlocks });

  const save = useMutation({
    mutationFn: () => {
      const input = { name: name.trim(), location: location.trim(), notes: notes.trim(), active };
      return editing ? api.updateFlock(editing.id, input) : api.createFlock(input);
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
    setName("");
    setLocation("");
    setNotes("");
    setActive(true);
    setFormError(null);
    setFieldErrors({});
    setOpen(true);
  }

  function openEdit(item: Flock) {
    setEditing(item);
    setName(item.name);
    setLocation(item.location ?? "");
    setNotes(item.notes ?? "");
    setActive(item.active);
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
        eyebrow="FLOCKS"
        title="羊群核算"
        subtitle="按羊群归集成本、收入与利润率"
        back={<Link to="/economics" className="-ml-2 rounded-full p-2 text-stone-500 hover:bg-white hover:text-stone-900" aria-label="返回经济概览"><ArrowLeft className="h-5 w-5" /></Link>}
        action={<Button size="sm" onClick={openCreate}><Plus className="h-4 w-4" /> 新建羊群</Button>}
      />
      <Card className="bg-white/65">
        <p className="text-xs leading-5 text-stone-500">在羊只档案中把羊只归入羊群后，直接归属羊只的收支与按羊群成员均摊的成本会自动计入对应羊群。</p>
      </Card>

      {isLoading ? (
        <PageLoading label="正在加载羊群" />
      ) : isError ? (
        <ErrorState title="羊群加载失败" description={error instanceof Error ? error.message : undefined} onRetry={() => void refetch()} />
      ) : items.length === 0 ? (
        <Card className="text-center py-8">
          <Layers className="mx-auto h-8 w-8 text-brand-500" />
          <p className="mt-2 text-sm text-stone-500">还没有羊群，先创建第一个羊群。</p>
          <Button size="sm" className="mt-4" onClick={openCreate}><Plus className="h-4 w-4" /> 新建羊群</Button>
        </Card>
      ) : (
        <div className="space-y-3">
          {items.map((item) => (
            <Card key={item.id}>
              <div className="flex items-start justify-between gap-3">
                <div className="min-w-0">
                  <div className="flex flex-wrap items-center gap-1.5">
                    <p className="text-base font-semibold text-stone-900">{item.name}</p>
                    <Badge tone={item.active ? "emerald" : "slate"}>{item.active ? "启用" : "停用"}</Badge>
                  </div>
                  <p className="mt-1 text-xs text-stone-500">{item.sheep_count} 只羊{item.location ? ` · ${item.location}` : ""}</p>
                  {item.notes && <p className="mt-1.5 text-xs leading-5 text-stone-500">{item.notes}</p>}
                </div>
                <button type="button" className="rounded-lg p-2 text-stone-500 hover:bg-stone-100" onClick={() => openEdit(item)} aria-label="编辑羊群">
                  <Pencil className="h-4 w-4" />
                </button>
              </div>
              <div className="mt-3 flex flex-wrap gap-2">
                <LinkButton to={`/economics/transactions?flock_id=${item.id}`} size="sm" variant="secondary">收支明细</LinkButton>
                <LinkButton to={`/economics/transactions/new?type=expense&flock_id=${item.id}`} size="sm" variant="secondary">记支出</LinkButton>
                <LinkButton to={`/economics/transactions/new?type=revenue&flock_id=${item.id}`} size="sm" variant="secondary">记收入</LinkButton>
              </div>
            </Card>
          ))}
        </div>
      )}

      <Modal
        open={open}
        title={editing ? "编辑羊群" : "新建羊群"}
        onClose={() => { if (!save.isPending) setOpen(false); }}
        dismissible={!save.isPending}
        footer={
          <>
            <Button variant="secondary" size="sm" onClick={() => setOpen(false)} disabled={save.isPending}>取消</Button>
            <Button size="sm" type="submit" form="flock-form" loading={save.isPending}>保存</Button>
          </>
        }
      >
        <form id="flock-form" onSubmit={submit} className="space-y-3">
          <Field label="羊群名称" required error={fieldErrors.name}>
            <Input value={name} onChange={(event) => setName(event.target.value)} maxLength={100} placeholder="例如：繁殖母羊群" disabled={save.isPending} />
          </Field>
          <Field label="位置 / 圈舍" error={fieldErrors.location}>
            <Input value={location} onChange={(event) => setLocation(event.target.value)} placeholder="可留空" disabled={save.isPending} />
          </Field>
          <Field label="状态">
            <Select value={active ? "active" : "inactive"} onChange={(event) => setActive(event.target.value === "active")} disabled={save.isPending}>
              <option value="active">启用</option>
              <option value="inactive">停用</option>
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
