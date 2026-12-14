import { useEffect, useState, type ChangeEvent, type FormEvent } from "react";
import { useNavigate } from "react-router-dom";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowRight, Camera, CheckCircle2, ImagePlus, Trash2 } from "lucide-react";
import * as api from "../../lib/api/client";
import { ApiError } from "../../lib/api/client";
import type { Sex } from "../../lib/api/types";
import { Button, Card, ErrorNotice, Field, Input, LinkButton, PageHeader, Select, Textarea } from "../../components/ui";
import { todayString } from "../../lib/format";

export function SheepNewPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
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
  const [file, setFile] = useState<File | null>(null);
  const [preview, setPreview] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [warning, setWarning] = useState<string | null>(null);
  const [fields, setFields] = useState<Record<string, string>>({});
  const [saving, setSaving] = useState(false);
  const [uploading, setUploading] = useState(false);
  const [created, setCreated] = useState<{ id: string; code: string } | null>(null);

  useEffect(() => {
    return () => {
      if (preview) URL.revokeObjectURL(preview);
    };
  }, [preview]);

  function pickFile(event: ChangeEvent<HTMLInputElement>) {
    const selected = event.target.files?.[0] ?? null;
    setFile(selected);
    setPreview(selected ? URL.createObjectURL(selected) : null);
  }

  function removeFile() {
    setFile(null);
    setPreview(null);
  }

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (saving || uploading) return;
    setError(null);
    setWarning(null);
    setFields({});
    setSaving(true);
    try {
      const sheep = await api.createSheep({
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
      void queryClient.invalidateQueries({ queryKey: ["calendar"] });

      if (!file) {
        navigate(`/sheep/${sheep.id}`, { replace: true });
        return;
      }
      try {
        await api.uploadPhoto(sheep.id, file);
        navigate(`/sheep/${sheep.id}`, { replace: true });
      } catch {
        // The upload may have reached the server even though the response was
        // lost, so only report a failure when no photo was actually stored.
        if (await api.findUploadedPhoto(sheep.id, file)) {
          void queryClient.invalidateQueries({ queryKey: ["sheep"] });
          navigate(`/sheep/${sheep.id}`, { replace: true });
          return;
        }
        setCreated({ id: sheep.id, code: sheep.sheep_code });
        setWarning("档案已创建，照片上传失败。可重试或稍后在详情页补充。");
      }
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
        setFields(err.fields ?? {});
      } else {
        setError("保存失败，请稍后重试");
      }
    } finally {
      setSaving(false);
    }
  }

  async function retryUpload() {
    if (!created || !file || uploading) return;
    setUploading(true);
    setWarning(null);
    try {
      await api.uploadPhoto(created.id, file);
      navigate(`/sheep/${created.id}`, { replace: true });
    } catch {
      if (await api.findUploadedPhoto(created.id, file)) {
        navigate(`/sheep/${created.id}`, { replace: true });
        return;
      }
      setWarning("照片仍未上传成功，可稍后在详情页补充。");
    } finally {
      setUploading(false);
    }
  }

  if (created) {
    return (
      <div className="space-y-4">
        <PageHeader eyebrow="FLOCK ARCHIVE" title="羊只已建档" subtitle={`${created.code} 已加入羊群`} />
        <Card className="text-center">
          <span className="mx-auto flex h-14 w-14 items-center justify-center rounded-full bg-brand-50 text-brand-600 ring-1 ring-brand-100">
            <CheckCircle2 className="h-7 w-7" />
          </span>
          <h2 className="mt-4 text-lg font-semibold text-stone-900">档案创建成功</h2>
          <p className="mx-auto mt-2 max-w-sm text-sm leading-6 text-stone-500">{warning ?? "可继续完善照片和繁殖记录。"}</p>
          <div className="mt-5 flex flex-col justify-center gap-2 sm:flex-row">
            {file && warning && <Button variant="secondary" loading={uploading} onClick={() => void retryUpload()}>重试上传照片</Button>}
            <LinkButton to={`/sheep/${created.id}`}>前往羊只档案 <ArrowRight className="h-4 w-4" /></LinkButton>
          </div>
        </Card>
      </div>
    );
  }

  return (
    <div>
      <PageHeader eyebrow="NEW SHEEP" title="新增羊只" subtitle="保存后自动分配唯一编号" />
      <form onSubmit={submit} className="space-y-4">
        <Card className="space-y-5">
          <div className="flex items-center gap-4 rounded-2xl bg-stone-50/80 p-3.5">
            <div className="flex h-24 w-24 shrink-0 items-center justify-center overflow-hidden rounded-2xl bg-brand-100 text-3xl text-brand-700 ring-1 ring-inset ring-brand-200/60">
              {preview ? <img src={preview} alt="照片预览" className="h-full w-full object-cover" /> : <ImagePlus className="h-8 w-8" />}
            </div>
            <div className="min-w-0 flex-1">
              <label className="inline-flex h-10 cursor-pointer items-center gap-2 rounded-xl border border-stone-200 bg-white px-3 text-sm font-medium text-stone-700 shadow-sm transition hover:border-brand-200 hover:text-brand-700">
                <Camera className="h-4 w-4" />
                拍照或选择照片
                <input type="file" accept=".jpg,.jpeg,.heic,.heif,.png,.webp,.gif,.bmp,.tif,.tiff,image/jpeg,image/heic,image/heif,image/png,image/webp,image/gif,image/bmp,image/tiff" className="hidden" onChange={pickFile} disabled={saving} />
              </label>
              <p className="mt-2 text-[11px] leading-5 text-stone-500">可选。支持 JPG、HEIC、PNG、WebP，最大 8 MB。</p>
              {file && (
                <button type="button" className="mt-1.5 flex items-center gap-1 text-xs font-medium text-rose-600 hover:underline" onClick={removeFile} disabled={saving}>
                  <Trash2 className="h-3 w-3" /> 移除照片
                </button>
              )}
            </div>
          </div>

          <Field label="性别" required error={fields.sex}>
            <Select value={sex} onChange={(event) => setSex(event.target.value as Sex)} disabled={saving}>
              <option value="female">母羊</option>
              <option value="male">公羊</option>
              <option value="unknown">未知</option>
            </Select>
          </Field>
          <Field label="名称" error={fields.name} hint="可留空">
            <Input value={name} onChange={(event) => setName(event.target.value)} placeholder="例如：大花" maxLength={100} disabled={saving} />
          </Field>
          <Field label="出生日期" error={fields.birth_date} hint="可留空">
            <Input type="date" max={todayString()} value={birthDate} onChange={(event) => setBirthDate(event.target.value)} disabled={saving} />
          </Field>
          <Field label="品种" error={fields.breed} hint="可留空，用于经济分析按品种筛选">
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
            <Textarea value={notes} onChange={(event) => setNotes(event.target.value)} placeholder="个体特征、来源等" disabled={saving} />
          </Field>
        </Card>
        <ErrorNotice message={error} />
        <Button type="submit" className="w-full" loading={saving}>保存羊只</Button>
      </form>
    </div>
  );
}
