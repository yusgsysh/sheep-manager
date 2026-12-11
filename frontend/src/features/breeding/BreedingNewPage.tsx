import { useEffect, useState, type FormEvent } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { ArrowLeft } from "lucide-react";
import { useQuery } from "@tanstack/react-query";
import * as api from "../../lib/api/client";
import { ApiError } from "../../lib/api/client";
import { Button, Card, ErrorNotice, Field, Input, PageHeader, Select, Spinner, Textarea } from "../../components/ui";
import { addDays, todayString } from "../../lib/format";

export function BreedingNewPage() {
  const [params] = useSearchParams();
  const presetSheep = params.get("sheep_id") ?? "";
  const navigate = useNavigate();
  const sheep = useQuery({
    queryKey: ["sheep", { status: "active", sex: "female", limit: 200 }],
    queryFn: () => api.listSheep({ status: "active", sex: "female", limit: 200 }),
  });
  const settings = useQuery({ queryKey: ["settings"], queryFn: api.getSettings });

  const [sheepId, setSheepId] = useState(presetSheep);
  const [matingDate, setMatingDate] = useState(todayString());
  const [gestation, setGestation] = useState(147);
  const [notes, setNotes] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [fields, setFields] = useState<Record<string, string>>({});
  const [warnings, setWarnings] = useState<string[]>([]);
  const [createdId, setCreatedId] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (settings.data) setGestation(settings.data.default_gestation_days);
  }, [settings.data]);

  const dueDate = matingDate && gestation > 0 ? addDays(matingDate, gestation) : "";

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError(null);
    setFields({});
    setWarnings([]);
    setSaving(true);
    try {
      const result = await api.createBreeding({
        sheep_id: sheepId,
        mating_date: matingDate,
        gestation_days: gestation,
        notes: notes.trim(),
      });
      const createdWarnings = result.warnings ?? [];
      if (createdWarnings.length > 0) {
        setWarnings(createdWarnings);
        setCreatedId(result.record.id);
      } else {
        navigate(`/breeding/${result.record.id}`, { replace: true });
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

  if (sheep.isLoading || settings.isLoading) {
    return (
      <div className="flex justify-center py-16 text-emerald-700">
        <Spinner className="h-8 w-8" />
      </div>
    );
  }

  return (
    <div>
      <PageHeader
        title="登记配种"
        subtitle="保存后自动计算预产期并进入待确认状态"
        back={
          <Link to="/breeding" className="rounded-full p-2 text-slate-500 hover:bg-slate-100" aria-label="返回">
            <ArrowLeft className="h-5 w-5" />
          </Link>
        }
      />
      <form onSubmit={submit} className="space-y-4">
        <Card className="space-y-4">
          <Field label="母羊" required error={fields.sheep_id}>
            <Select value={sheepId} onChange={(event) => setSheepId(event.target.value)} required>
              <option value="">请选择在养母羊</option>
              {sheep.data?.items.map((item) => (
                <option key={item.id} value={item.id}>
                  {item.sheep_code} {item.name ? `· ${item.name}` : ""}
                </option>
              ))}
            </Select>
          </Field>
          {sheep.data && sheep.data.items.length === 0 && (
            <p className="text-sm text-amber-700">还没有在养母羊。请先在羊群档案中添加母羊。</p>
          )}
          <Field label="配种日期" required error={fields.mating_date}>
            <Input
              type="date"
              max={todayString()}
              value={matingDate}
              onChange={(event) => setMatingDate(event.target.value)}
              required
            />
          </Field>
          <Field label="妊娠天数" required error={fields.gestation_days} hint="默认读取设置中的妊娠天数">
            <Input
              type="number"
              min={1}
              max={365}
              value={gestation}
              onChange={(event) => setGestation(Number(event.target.value))}
              required
            />
          </Field>
          <div className="rounded-xl bg-emerald-50 px-3 py-2 text-sm text-emerald-900">
            预计预产期：<span className="font-semibold">{dueDate || "—"}</span>
            <span className="ml-2 text-xs text-emerald-700">（以服务器计算为准）</span>
          </div>
          <Field label="备注">
            <Textarea value={notes} onChange={(event) => setNotes(event.target.value)} />
          </Field>
        </Card>

        {warnings.length > 0 && (
          <Card className="border-amber-300 bg-amber-50">
            <p className="text-sm font-medium text-amber-900">记录已创建，但请检查：</p>
            <ul className="mt-1 list-disc pl-5 text-sm text-amber-800">
              {warnings.map((warning) => (
                <li key={warning}>{warning}</li>
              ))}
            </ul>
            <div className="mt-3 flex gap-2">
              <Button type="button" size="sm" onClick={() => navigate(`/breeding/${createdId}`)}>
                查看记录
              </Button>
              <Link to={`/sheep/${sheepId}`}>
                <Button type="button" size="sm" variant="secondary">查看母羊</Button>
              </Link>
            </div>
          </Card>
        )}

        <ErrorNotice message={error} />
        <Button type="submit" className="w-full" loading={saving} disabled={warnings.length > 0}>
          保存配种记录
        </Button>
      </form>
    </div>
  );
}
