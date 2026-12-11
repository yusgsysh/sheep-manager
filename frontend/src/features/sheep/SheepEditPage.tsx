import { useEffect, useState, type FormEvent } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { ArrowLeft } from "lucide-react";
import { useQuery } from "@tanstack/react-query";
import * as api from "../../lib/api/client";
import { ApiError } from "../../lib/api/client";
import { Button, Card, ErrorNotice, Field, Input, PageHeader, Select, Spinner, Textarea } from "../../components/ui";
import { todayString } from "../../lib/format";

export function SheepEditPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { data, isLoading } = useQuery({ queryKey: ["sheep", id], queryFn: () => api.getSheep(id!), enabled: Boolean(id) });
  const [name, setName] = useState("");
  const [sex, setSex] = useState("female");
  const [birthDate, setBirthDate] = useState("");
  const [notes, setNotes] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [fields, setFields] = useState<Record<string, string>>({});
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (!data) return;
    setName(data.name ?? "");
    setSex(data.sex);
    setBirthDate(data.birth_date ?? "");
    setNotes(data.notes ?? "");
  }, [data]);

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError(null);
    setFields({});
    setSaving(true);
    try {
      await api.updateSheep(id!, {
        name: name.trim(),
        sex,
        birth_date: birthDate || null,
        notes: notes.trim(),
      });
      navigate(`/sheep/${id}`, { replace: true });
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

  if (isLoading) {
    return (
      <div className="flex justify-center py-16 text-emerald-700">
        <Spinner className="h-8 w-8" />
      </div>
    );
  }

  return (
    <div>
      <PageHeader
        title="编辑羊只档案"
        subtitle={data?.sheep_code}
        back={
          <Link to={`/sheep/${id}`} className="rounded-full p-2 text-slate-500 hover:bg-slate-100" aria-label="返回">
            <ArrowLeft className="h-5 w-5" />
          </Link>
        }
      />
      <form onSubmit={submit} className="space-y-4">
        <Card className="space-y-4">
          <Field label="名称" hint="可留空">
            <Input value={name} onChange={(event) => setName(event.target.value)} placeholder="例如：大花" />
          </Field>
          <Field label="性别" required error={fields.sex} hint="修改性别不会改变已有繁殖记录">
            <Select value={sex} onChange={(event) => setSex(event.target.value)}>
              <option value="female">母羊</option>
              <option value="male">公羊</option>
              <option value="unknown">未知</option>
            </Select>
          </Field>
          <Field label="出生日期" error={fields.birth_date}>
            <Input type="date" max={todayString()} value={birthDate} onChange={(event) => setBirthDate(event.target.value)} />
          </Field>
          <Field label="备注">
            <Textarea value={notes} onChange={(event) => setNotes(event.target.value)} />
          </Field>
        </Card>
        <p className="text-xs text-slate-500">羊只编号由系统生成，创建后不可修改。</p>
        <ErrorNotice message={error} />
        <Button type="submit" className="w-full" loading={saving}>
          保存修改
        </Button>
      </form>
    </div>
  );
}
