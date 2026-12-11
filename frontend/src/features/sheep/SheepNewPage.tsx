import { useState, type ChangeEvent, type FormEvent } from "react";
import { useNavigate } from "react-router-dom";
import * as api from "../../lib/api/client";
import { ApiError } from "../../lib/api/client";
import { Button, Card, ErrorNotice, Field, Input, PageHeader, Select, Textarea } from "../../components/ui";
import { todayString } from "../../lib/format";

export function SheepNewPage() {
  const navigate = useNavigate();
  const [name, setName] = useState("");
  const [sex, setSex] = useState("female");
  const [birthDate, setBirthDate] = useState("");
  const [notes, setNotes] = useState("");
  const [file, setFile] = useState<File | null>(null);
  const [preview, setPreview] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [fields, setFields] = useState<Record<string, string>>({});
  const [saving, setSaving] = useState(false);

  function pickFile(event: ChangeEvent<HTMLInputElement>) {
    const selected = event.target.files?.[0] ?? null;
    setFile(selected);
    if (preview) URL.revokeObjectURL(preview);
    setPreview(selected ? URL.createObjectURL(selected) : null);
  }

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError(null);
    setFields({});
    setSaving(true);
    try {
      const created = await api.createSheep({
        name: name.trim(),
        sex,
        birth_date: birthDate || null,
        notes: notes.trim(),
      });
      if (file) {
        try {
          await api.uploadPhoto(created.id, file);
        } catch {
          // The sheep exists; the photo can be retried from the detail page.
        }
      }
      navigate(`/sheep/${created.id}`, { replace: true });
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

  return (
    <div>
      <PageHeader title="新增羊只" subtitle="系统会自动分配唯一编号" />
      <form onSubmit={submit} className="space-y-4">
        <Card className="space-y-4">
          <div className="flex items-center gap-4">
            <div className="flex h-24 w-24 items-center justify-center overflow-hidden rounded-2xl bg-emerald-50 text-3xl">
              {preview ? <img src={preview} alt="照片预览" className="h-full w-full object-cover" /> : "🐑"}
            </div>
            <div className="flex-1">
              <label className="inline-flex cursor-pointer items-center rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50">
                拍照或选择照片
                <input type="file" accept=".jpg,.jpeg,.heic,.heif,.png,.webp,.gif,.bmp,.tif,.tiff,image/jpeg,image/heic,image/heif,image/png,image/webp,image/gif,image/bmp,image/tiff" className="hidden" onChange={pickFile} />
              </label>
              <p className="mt-1 text-xs text-slate-500">可选。支持 JPG、HEIC、PNG、WebP、GIF、BMP、TIFF，最大 8 MB。</p>
              {file && (
                <button type="button" className="mt-1 text-xs text-rose-600" onClick={() => { setFile(null); setPreview(null); }}>
                  移除照片
                </button>
              )}
            </div>
          </div>

          <Field label="性别" required error={fields.sex}>
            <Select value={sex} onChange={(event) => setSex(event.target.value)}>
              <option value="female">母羊</option>
              <option value="male">公羊</option>
              <option value="unknown">未知</option>
            </Select>
          </Field>
          <Field label="名称" hint="可留空">
            <Input value={name} onChange={(event) => setName(event.target.value)} placeholder="例如：大花" />
          </Field>
          <Field label="出生日期" error={fields.birth_date} hint="不确定可以留空">
            <Input type="date" max={todayString()} value={birthDate} onChange={(event) => setBirthDate(event.target.value)} />
          </Field>
          <Field label="备注">
            <Textarea value={notes} onChange={(event) => setNotes(event.target.value)} placeholder="个体特征、来源等" />
          </Field>
        </Card>
        <ErrorNotice message={error} />
        <Button type="submit" className="w-full" loading={saving}>
          保存羊只
        </Button>
      </form>
    </div>
  );
}
