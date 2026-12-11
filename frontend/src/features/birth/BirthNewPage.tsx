import { useMemo, useState, type FormEvent } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { ArrowLeft, Plus, Trash2 } from "lucide-react";
import { useQuery } from "@tanstack/react-query";
import * as api from "../../lib/api/client";
import { ApiError } from "../../lib/api/client";
import { Button, Card, CardTitle, ErrorNotice, Field, Input, PageHeader, Select, Spinner, Textarea } from "../../components/ui";
import { BreedingBadge } from "../../components/StatusBadge";
import { formatDate, todayString } from "../../lib/format";

interface LambRow {
  key: number;
  sex: string;
  outcome: string;
  createProfile: boolean;
  name: string;
}

let nextKey = 1;

function emptyLamb(): LambRow {
  return { key: nextKey++, sex: "unknown", outcome: "live", createProfile: true, name: "" };
}

export function BirthNewPage() {
  const [params] = useSearchParams();
  const preset = params.get("breeding_id") ?? "";
  const navigate = useNavigate();
  const breeding = useQuery({
    queryKey: ["breeding", { scope: "active", limit: 200 }],
    queryFn: () => api.listBreeding({ scope: "active", limit: 200 }),
  });

  const [breedingId, setBreedingId] = useState(preset);
  const [birthDate, setBirthDate] = useState(todayString());
  const [notes, setNotes] = useState("");
  const [lambs, setLambs] = useState<LambRow[]>([emptyLamb()]);
  const [error, setError] = useState<string | null>(null);
  const [fields, setFields] = useState<Record<string, string>>({});
  const [saving, setSaving] = useState(false);

  const selected = breeding.data?.items.find((record) => record.id === breedingId) ?? null;
  const counts = useMemo(() => {
    const live = lambs.filter((lamb) => lamb.outcome === "live").length;
    return { total: lambs.length, live, dead: lambs.length - live, profiles: lambs.filter((l) => l.outcome === "live" && l.createProfile).length };
  }, [lambs]);

  function updateLamb(key: number, patch: Partial<LambRow>) {
    setLambs((rows) => rows.map((row) => (row.key === key ? { ...row, ...patch } : row)));
  }

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError(null);
    setFields({});
    if (!breedingId) {
      setError("请选择本次生产对应的配种记录");
      return;
    }
    if (lambs.length === 0) {
      setError("至少需要登记一只羔羊");
      return;
    }
    setSaving(true);
    try {
      const created = await api.createBirth({
        breeding_record_id: breedingId,
        actual_birth_date: birthDate,
        notes: notes.trim(),
        lambs: lambs.map((lamb) => ({
          sex: lamb.sex,
          outcome: lamb.outcome,
          create_profile: lamb.outcome === "live" && lamb.createProfile,
          name: lamb.outcome === "live" ? lamb.name.trim() : "",
        })),
      });
      navigate(`/births/${created.id}`, { replace: true });
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
        setFields(err.fields ?? {});
      } else {
        setError("登记失败，请稍后重试");
      }
    } finally {
      setSaving(false);
    }
  }

  if (breeding.isLoading) {
    return (
      <div className="flex justify-center py-16 text-emerald-700">
        <Spinner className="h-8 w-8" />
      </div>
    );
  }

  return (
    <div>
      <PageHeader
        title="登记生产"
        subtitle="保存后会自动创建存活小羊档案并完成配种记录"
        back={
          <Link to={breedingId ? `/breeding/${breedingId}` : "/"} className="rounded-full p-2 text-slate-500 hover:bg-slate-100" aria-label="返回">
            <ArrowLeft className="h-5 w-5" />
          </Link>
        }
      />
      <form onSubmit={submit} className="space-y-4">
        <Card className="space-y-4">
          <Field label="对应配种记录" required error={fields.breeding_record_id}>
            <Select value={breedingId} onChange={(event) => setBreedingId(event.target.value)} required>
              <option value="">请选择待生产的配种记录</option>
              {breeding.data?.items.map((record) => (
                <option key={record.id} value={record.id}>
                  {record.sheep?.sheep_code} {record.sheep?.name ? `· ${record.sheep.name}` : ""} · 预产 {record.due_date}
                </option>
              ))}
            </Select>
          </Field>
          {breeding.data && breeding.data.items.length === 0 && (
            <p className="text-sm text-amber-700">没有待确认或已确认怀孕的配种记录。</p>
          )}
          {selected && (
            <div className="rounded-xl bg-slate-50 px-3 py-2 text-sm text-slate-700">
              <div className="flex flex-wrap items-center gap-2">
                <BreedingBadge status={selected.status} />
                <span>预产 {formatDate(selected.due_date)}</span>
              </div>
              <Link to={`/sheep/${selected.sheep_id}`} className="mt-1 inline-block text-xs text-emerald-700 underline">
                查看母羊档案
              </Link>
            </div>
          )}
          <Field label="实际生产日期" required error={fields.actual_birth_date}>
            <Input type="date" max={todayString()} value={birthDate} onChange={(event) => setBirthDate(event.target.value)} required />
          </Field>
        </Card>

        <Card>
          <CardTitle
            action={
              <Button type="button" size="sm" variant="secondary" onClick={() => setLambs((rows) => [...rows, emptyLamb()])}>
                <Plus className="h-4 w-4" /> 添加羔羊
              </Button>
            }
          >
            羔羊明细
          </CardTitle>
          <div className="space-y-3">
            {lambs.map((lamb, index) => (
              <div key={lamb.key} className="rounded-xl border border-slate-200 p-3">
                <div className="mb-2 flex items-center justify-between">
                  <span className="text-sm font-medium text-slate-700">羔羊 {index + 1}</span>
                  {lambs.length > 1 && (
                    <button
                      type="button"
                      className="rounded-lg p-1 text-rose-600 hover:bg-rose-50"
                      onClick={() => setLambs((rows) => rows.filter((row) => row.key !== lamb.key))}
                      aria-label="移除羔羊"
                    >
                      <Trash2 className="h-4 w-4" />
                    </button>
                  )}
                </div>
                <div className="grid grid-cols-2 gap-2">
                  <Field label="性别">
                    <Select value={lamb.sex} onChange={(event) => updateLamb(lamb.key, { sex: event.target.value })}>
                      <option value="unknown">未知</option>
                      <option value="female">母</option>
                      <option value="male">公</option>
                    </Select>
                  </Field>
                  <Field label="出生结果">
                    <Select
                      value={lamb.outcome}
                      onChange={(event) => updateLamb(lamb.key, { outcome: event.target.value })}
                    >
                      <option value="live">存活</option>
                      <option value="stillborn">死胎</option>
                    </Select>
                  </Field>
                </div>
                {lamb.outcome === "live" && (
                  <div className="mt-2 space-y-2">
                    <label className="flex items-center gap-2 text-sm text-slate-700">
                      <input
                        type="checkbox"
                        checked={lamb.createProfile}
                        onChange={(event) => updateLamb(lamb.key, { createProfile: event.target.checked })}
                      />
                      立即建立小羊档案
                    </label>
                    {lamb.createProfile && (
                      <Field label="小羊名称" hint="可留空，编号由系统分配">
                        <Input value={lamb.name} onChange={(event) => updateLamb(lamb.key, { name: event.target.value })} />
                      </Field>
                    )}
                  </div>
                )}
              </div>
            ))}
          </div>
        </Card>

        <Card className="space-y-3">
          <Field label="生产备注">
            <Textarea value={notes} onChange={(event) => setNotes(event.target.value)} placeholder="难产、特殊情况等" />
          </Field>
          <div className="grid grid-cols-4 gap-2 text-center text-sm">
            <div className="rounded-lg bg-slate-50 py-2">
              <p className="text-xs text-slate-500">总数</p>
              <p className="font-semibold">{counts.total}</p>
            </div>
            <div className="rounded-lg bg-emerald-50 py-2">
              <p className="text-xs text-emerald-700">存活</p>
              <p className="font-semibold text-emerald-800">{counts.live}</p>
            </div>
            <div className="rounded-lg bg-rose-50 py-2">
              <p className="text-xs text-rose-700">死胎</p>
              <p className="font-semibold text-rose-800">{counts.dead}</p>
            </div>
            <div className="rounded-lg bg-sky-50 py-2">
              <p className="text-xs text-sky-700">建档</p>
              <p className="font-semibold text-sky-800">{counts.profiles}</p>
            </div>
          </div>
          {fields.lambs && <p className="text-xs text-rose-600">{fields.lambs}</p>}
        </Card>

        <ErrorNotice message={error} />
        <Button type="submit" className="w-full" loading={saving}>
          完成生产登记
        </Button>
      </form>
    </div>
  );
}
