import { useEffect, useRef, useState, type FormEvent } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { ArrowLeft, ArrowRight, CircleAlert } from "lucide-react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import * as api from "../../lib/api/client";
import { ApiError } from "../../lib/api/client";
import { Button, Card, ErrorNotice, ErrorState, Field, Input, LinkButton, PageHeader, PageLoading, Select, Textarea } from "../../components/ui";
import { addDays, formatDate, todayString } from "../../lib/format";

export function BreedingNewPage() {
  const [params] = useSearchParams();
  const presetSheep = params.get("sheep_id") ?? "";
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const sheep = useQuery({
    queryKey: ["sheep", { status: "active", sex: "female", limit: 200 }],
    queryFn: () => api.listSheep({ status: "active", sex: "female", limit: 200 }),
  });
  const preset = useQuery({
    queryKey: ["sheep", presetSheep],
    queryFn: () => api.getSheep(presetSheep),
    enabled: Boolean(presetSheep),
  });
  const settings = useQuery({ queryKey: ["settings"], queryFn: api.getSettings });

  const [sheepId, setSheepId] = useState(presetSheep);
  const [matingDate, setMatingDate] = useState(todayString());
  const [gestation, setGestation] = useState(147);
  const [notes, setNotes] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [fields, setFields] = useState<Record<string, string>>({});
  const [created, setCreated] = useState<{ id: string; sheepId: string; warnings: string[] } | null>(null);
  const [saving, setSaving] = useState(false);
  const gestationLoaded = useRef(false);

  useEffect(() => {
    if (!settings.data || gestationLoaded.current) return;
    gestationLoaded.current = true;
    setGestation(settings.data.default_gestation_days);
  }, [settings.data]);

  const dueDate = matingDate && gestation > 0 ? addDays(matingDate, gestation) : "";

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (saving) return;
    setError(null);
    setFields({});
    if (!sheepId) {
      setFields({ sheep_id: "请选择一只在养母羊" });
      return;
    }
    setSaving(true);
    try {
      const result = await api.createBreeding({
        sheep_id: sheepId,
        mating_date: matingDate,
        gestation_days: gestation,
        notes: notes.trim(),
      });
      void queryClient.invalidateQueries({ queryKey: ["breeding"] });
      void queryClient.invalidateQueries({ queryKey: ["dashboard"] });
      void queryClient.invalidateQueries({ queryKey: ["calendar"] });
      void queryClient.invalidateQueries({ queryKey: ["sheep"] });
      const warnings = result.warnings ?? [];
      if (warnings.length > 0) setCreated({ id: result.record.id, sheepId, warnings });
      else navigate(`/breeding/${result.record.id}`, { replace: true });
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

  if (sheep.isLoading || settings.isLoading || preset.isLoading) return <PageLoading label="正在准备配种登记" />;
  if (sheep.isError || settings.isError) {
    return <ErrorState title="暂时无法加载登记所需数据" description="请检查网络后重试，避免使用默认设置误保存。" onRetry={() => { void sheep.refetch(); void settings.refetch(); }} />;
  }

  if (created) {
    return (
      <div className="space-y-4">
        <PageHeader eyebrow="BREEDING RECORDS" title="配种记录已创建" subtitle="请检查以下提示" />
        <Card className="border-amber-200 bg-amber-50/70">
          <div className="flex items-start gap-3">
            <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-amber-100 text-amber-700"><CircleAlert className="h-5 w-5" /></span>
            <div>
              <h2 className="font-semibold text-amber-950">记录已保存，但需要留意</h2>
              <ul className="mt-2 list-disc space-y-1 pl-5 text-sm leading-6 text-amber-800">
                {created.warnings.map((warning) => <li key={warning}>{warning}</li>)}
              </ul>
            </div>
          </div>
          <div className="mt-5 flex flex-col gap-2 sm:flex-row">
            <LinkButton to={`/breeding/${created.id}`}>查看配种记录 <ArrowRight className="h-4 w-4" /></LinkButton>
            <LinkButton to={`/sheep/${created.sheepId}`} variant="secondary">查看母羊</LinkButton>
          </div>
        </Card>
      </div>
    );
  }

  const sheepItems = [...(sheep.data?.items ?? [])];
  if (preset.data && !sheepItems.some((item) => item.id === preset.data!.id)) sheepItems.unshift(preset.data);

  return (
    <div>
      <PageHeader
        eyebrow="NEW BREEDING"
        title="登记配种"
        subtitle="保存后自动计算预产期，并进入待确认状态"
        back={<Link to="/breeding" className="-ml-2 rounded-full p-2 text-stone-500 transition hover:bg-white hover:text-stone-900" aria-label="返回"><ArrowLeft className="h-5 w-5" /></Link>}
      />
      <form onSubmit={submit} className="space-y-4">
        <Card className="space-y-4">
          <Field label="母羊" required error={fields.sheep_id}>
            <Select value={sheepId} onChange={(event) => setSheepId(event.target.value)} required disabled={saving}>
              <option value="">请选择在养母羊</option>
              {sheepItems.map((item) => <option key={item.id} value={item.id}>{item.sheep_code} {item.name ? `· ${item.name}` : ""}</option>)}
            </Select>
          </Field>
          {sheep.data?.items.length === 0 && !preset.data && (
            <div className="rounded-xl bg-amber-50 px-3 py-2.5 text-sm text-amber-800">
              还没有在养母羊。<Link to="/sheep/new" className="font-medium underline">先添加一只母羊</Link>
            </div>
          )}
          <Field label="配种日期" required error={fields.mating_date}>
            <Input type="date" max={todayString()} value={matingDate} onChange={(event) => setMatingDate(event.target.value)} required disabled={saving} />
          </Field>
          <Field label="妊娠天数" required error={fields.gestation_days} hint="默认读取设置中的妊娠天数">
            <Input type="number" min={1} max={365} value={gestation} onChange={(event) => setGestation(Number(event.target.value))} required disabled={saving} />
          </Field>
          <div className="flex items-center justify-between rounded-xl bg-brand-50 px-3.5 py-3 text-sm ring-1 ring-inset ring-brand-100">
            <span className="text-brand-700">预计预产期</span>
            <span className="font-semibold text-brand-900">{dueDate ? formatDate(dueDate) : "—"}</span>
          </div>
          <Field label="备注">
            <Textarea value={notes} onChange={(event) => setNotes(event.target.value)} placeholder="配种方式、异常情况等" disabled={saving} />
          </Field>
        </Card>
        <ErrorNotice message={error} />
        <Button type="submit" className="w-full" loading={saving} disabled={!sheepId}>保存配种记录</Button>
        <p className="text-center text-[11px] text-stone-400">最终预产期由服务器按牧场设置计算</p>
      </form>
    </div>
  );
}
