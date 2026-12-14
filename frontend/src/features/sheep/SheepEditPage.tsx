import { useEffect, useRef, useState, type FormEvent } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { ArrowLeft } from "lucide-react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import * as api from "../../lib/api/client";
import { ApiError } from "../../lib/api/client";
import type { Sex } from "../../lib/api/types";
import { Button, Card, ErrorNotice, ErrorState, Field, Input, PageHeader, PageLoading, Select, Textarea } from "../../components/ui";
import { todayString } from "../../lib/format";

export function SheepEditPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const { data, isLoading, isError, error, refetch } = useQuery({ queryKey: ["sheep", id], queryFn: () => api.getSheep(id!), enabled: Boolean(id) });
  const [name, setName] = useState("");
  const [sex, setSex] = useState<Sex>("female");
  const [birthDate, setBirthDate] = useState("");
  const [notes, setNotes] = useState("");
  const [breed, setBreed] = useState("");
  const [flockId, setFlockId] = useState("");
  const [batchId, setBatchId] = useState("");
  const [birthWeight, setBirthWeight] = useState("");
  const [currentWeight, setCurrentWeight] = useState("");
  const { data: flockData } = useQuery({ queryKey: ["economics", "flocks"], queryFn: api.listFlocks });
  const { data: batchData } = useQuery({ queryKey: ["economics", "batches"], queryFn: api.listBatches });
  const [saveError, setSaveError] = useState<string | null>(null);
  const [fields, setFields] = useState<Record<string, string>>({});
  const [saving, setSaving] = useState(false);
  const loadedId = useRef<string | null>(null);

  useEffect(() => {
    if (!data || loadedId.current === data.id) return;
    loadedId.current = data.id;
    setName(data.name ?? "");
    setSex(data.sex);
    setBirthDate(data.birth_date ?? "");
    setNotes(data.notes ?? "");
    setBreed(data.breed ?? "");
    setFlockId(data.flock_id ?? "");
    setBatchId(data.batch_id ?? "");
    setBirthWeight(data.birth_weight_grams ? String(data.birth_weight_grams) : "");
    setCurrentWeight(data.current_weight_grams ? String(data.current_weight_grams) : "");
  }, [data]);

  const dirty = Boolean(data && (
    name !== (data.name ?? "") || sex !== data.sex || birthDate !== (data.birth_date ?? "") || notes !== (data.notes ?? "")
    || breed !== (data.breed ?? "") || flockId !== (data.flock_id ?? "") || batchId !== (data.batch_id ?? "")
    || birthWeight !== (data.birth_weight_grams ? String(data.birth_weight_grams) : "")
    || currentWeight !== (data.current_weight_grams ? String(data.current_weight_grams) : "")
  ));
  useEffect(() => {
    if (!dirty) return;
    function handleBeforeUnload(event: BeforeUnloadEvent) {
      event.preventDefault();
    }
    window.addEventListener("beforeunload", handleBeforeUnload);
    return () => window.removeEventListener("beforeunload", handleBeforeUnload);
  }, [dirty]);

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (saving) return;
    setSaveError(null);
    setFields({});
    setSaving(true);
    try {
      await api.updateSheep(id!, {
        name: name.trim(),
        sex,
        birth_date: birthDate || null,
        notes: notes.trim(),
        breed: breed.trim() || null,
        flock_id: flockId || null,
        batch_id: batchId || null,
        birth_weight_grams: birthWeight.trim() ? Math.round(Number(birthWeight)) : null,
        current_weight_grams: currentWeight.trim() ? Math.round(Number(currentWeight)) : null,
      });
      void queryClient.invalidateQueries({ queryKey: ["sheep"] });
      void queryClient.invalidateQueries({ queryKey: ["dashboard"] });
      navigate(`/sheep/${id}`, { replace: true });
    } catch (err) {
      if (err instanceof ApiError) {
        setSaveError(err.message);
        setFields(err.fields ?? {});
      } else {
        setSaveError("保存失败，请稍后重试");
      }
    } finally {
      setSaving(false);
    }
  }

  if (isLoading) return <PageLoading label="正在加载羊只档案" />;
  if (isError || !data) {
    return <ErrorState title="无法加载羊只档案" description={error instanceof Error ? error.message : undefined} onRetry={() => void refetch()} />;
  }

  return (
    <div>
      <PageHeader
        eyebrow="EDIT SHEEP"
        title="编辑羊只档案"
        subtitle={`${data.sheep_code} · 编号创建后不可修改`}
        back={<Link to={`/sheep/${id}`} className="-ml-2 rounded-full p-2 text-stone-500 transition hover:bg-white hover:text-stone-900" aria-label="返回"><ArrowLeft className="h-5 w-5" /></Link>}
      />
      <form onSubmit={submit} className="space-y-4">
        <Card className="space-y-4">
          <Field label="名称" error={fields.name} hint="可留空">
            <Input value={name} onChange={(event) => setName(event.target.value)} placeholder="例如：大花" maxLength={100} disabled={saving} />
          </Field>
          <Field label="性别" required error={fields.sex} hint="不影响已有繁殖记录">
            <Select value={sex} onChange={(event) => setSex(event.target.value as Sex)} disabled={saving}>
              <option value="female">母羊</option>
              <option value="male">公羊</option>
              <option value="unknown">未知</option>
            </Select>
          </Field>
          <Field label="出生日期" error={fields.birth_date}>
            <Input type="date" max={todayString()} value={birthDate} onChange={(event) => setBirthDate(event.target.value)} disabled={saving} />
          </Field>
          <Field label="品种" error={fields.breed} hint="用于经济分析按品种筛选">
            <Input value={breed} onChange={(event) => setBreed(event.target.value)} placeholder="例如：湖羊、小尾寒羊" maxLength={100} disabled={saving} />
          </Field>
          <div className="grid grid-cols-2 gap-3">
            <Field label="所属羊群" error={fields.flock_id}>
              <Select value={flockId} onChange={(event) => setFlockId(event.target.value)} disabled={saving}>
                <option value="">未分组</option>
                {(flockData?.items ?? []).map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
              </Select>
            </Field>
            <Field label="养殖批次" error={fields.batch_id}>
              <Select value={batchId} onChange={(event) => setBatchId(event.target.value)} disabled={saving}>
                <option value="">未分配</option>
                {(batchData?.items ?? []).map((item) => <option key={item.id} value={item.id}>{item.code} · {item.name}</option>)}
              </Select>
            </Field>
          </div>
          <div className="grid grid-cols-2 gap-3">
            <Field label="初生体重（克）" error={fields.birth_weight_grams}>
              <Input type="number" min={0} inputMode="numeric" value={birthWeight} onChange={(event) => setBirthWeight(event.target.value)} placeholder="可留空" disabled={saving} />
            </Field>
            <Field label="当前体重（克）" error={fields.current_weight_grams}>
              <Input type="number" min={0} inputMode="numeric" value={currentWeight} onChange={(event) => setCurrentWeight(event.target.value)} placeholder="可留空" disabled={saving} />
            </Field>
          </div>
          <Field label="备注">
            <Textarea value={notes} onChange={(event) => setNotes(event.target.value)} disabled={saving} />
          </Field>
        </Card>
        {dirty && <p className="text-center text-xs text-stone-400">有未保存的修改</p>}
        <ErrorNotice message={saveError} />
        <Button type="submit" className="w-full" loading={saving} disabled={!dirty}>保存修改</Button>
      </form>
    </div>
  );
}
