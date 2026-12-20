import { useEffect, useRef, useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CheckCircle2, Laptop, LogOut, Monitor, Moon, Settings2, Smartphone, Sun } from "lucide-react";
import * as api from "../../lib/api/client";
import { ApiError } from "../../lib/api/client";
import type { Session } from "../../lib/api/types";
import { Badge, Button, Card, CardTitle, ErrorNotice, ErrorState, Field, Input, PageHeader, PageLoading, Skeleton } from "../../components/ui";
import { BackButton } from "../../components/BackButton";
import { ConfirmDialog } from "../../components/ConfirmDialog";
import { formatDateTime } from "../../lib/format";
import { useTheme, type ThemePreference } from "../../lib/theme";

const themeOptions: Array<{ value: ThemePreference; label: string; icon: typeof Sun }> = [
  { value: "system", label: "跟随系统", icon: Monitor },
  { value: "light", label: "浅色", icon: Sun },
  { value: "dark", label: "深色", icon: Moon },
];

function deviceLabel(session: Session): { label: string; mobile: boolean } {
  const agent = session.device_name ?? session.user_agent ?? "";
  if (/iPhone|Android.*Mobile|Mobile/i.test(agent)) return { label: "移动设备", mobile: true };
  if (/iPad|Tablet/i.test(agent)) return { label: "平板设备", mobile: true };
  if (/Windows/i.test(agent)) return { label: "Windows 电脑", mobile: false };
  if (/Macintosh|Mac OS/i.test(agent)) return { label: "Mac 电脑", mobile: false };
  if (/Linux/i.test(agent)) return { label: "Linux 电脑", mobile: false };
  return { label: session.device_name?.slice(0, 40) || "未知设备", mobile: false };
}

export function SettingsPage({ section = "general" }: { section?: "general" | "breeding" }) {
  const breedingSection = section === "breeding";
  const queryClient = useQueryClient();
  const theme = useTheme();
  const settings = useQuery({ queryKey: ["settings"], queryFn: api.getSettings });
  const sessions = useQuery({ queryKey: ["sessions"], queryFn: api.listSessions, enabled: !breedingSection });

  const [gestation, setGestation] = useState(147);
  const [reminder, setReminder] = useState(5);
  const [timezone, setTimezone] = useState("Asia/Shanghai");
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [revokeTarget, setRevokeTarget] = useState<Session | null>(null);
  const [revokeError, setRevokeError] = useState<string | null>(null);
  const loaded = useRef(false);
  const messageTimer = useRef<number | null>(null);

  useEffect(() => {
    if (!settings.data || loaded.current) return;
    loaded.current = true;
    setGestation(settings.data.default_gestation_days);
    setReminder(settings.data.reminder_days_before);
    setTimezone(settings.data.timezone);
  }, [settings.data]);

  useEffect(() => () => {
    if (messageTimer.current) window.clearTimeout(messageTimer.current);
  }, []);

  const dirty = Boolean(settings.data && (
    gestation !== settings.data.default_gestation_days ||
    reminder !== settings.data.reminder_days_before ||
    timezone !== settings.data.timezone
  ));

  useEffect(() => {
    if (!dirty) return;
    function handleBeforeUnload(event: BeforeUnloadEvent) {
      event.preventDefault();
    }
    window.addEventListener("beforeunload", handleBeforeUnload);
    return () => window.removeEventListener("beforeunload", handleBeforeUnload);
  }, [dirty]);

  function showMessage(text: string) {
    setMessage(text);
    if (messageTimer.current) window.clearTimeout(messageTimer.current);
    messageTimer.current = window.setTimeout(() => setMessage(null), 3000);
  }

  const save = useMutation({
    mutationFn: () => api.updateSettings({ default_gestation_days: gestation, reminder_days_before: reminder, timezone }),
    onSuccess: () => {
      setError(null);
      showMessage("设置已保存");
      void queryClient.invalidateQueries({ queryKey: ["settings"] });
      void queryClient.invalidateQueries({ queryKey: ["dashboard"] });
      void queryClient.invalidateQueries({ queryKey: ["calendar"] });
    },
    onError: (err) => {
      setMessage(null);
      setError(err instanceof ApiError ? err.message : "保存失败");
    },
  });

  const revoke = useMutation({
    mutationFn: (id: string) => api.revokeSession(id),
    onSuccess: () => {
      setRevokeTarget(null);
      setRevokeError(null);
      setError(null);
      showMessage("该设备已退出登录");
      void queryClient.invalidateQueries({ queryKey: ["sessions"] });
    },
    onError: (err) => setRevokeError(err instanceof ApiError ? err.message : "退出设备失败"),
  });

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (save.isPending) return;
    setError(null);
    setMessage(null);
    if (!Number.isInteger(gestation) || gestation < 1 || gestation > 365) {
      setError("妊娠天数需要在 1–365 之间");
      return;
    }
    if (!Number.isInteger(reminder) || reminder < 0 || reminder > 60) {
      setError("提前提醒天数需要在 0–60 之间");
      return;
    }
    try {
      new Intl.DateTimeFormat("zh-CN", { timeZone: timezone }).format();
    } catch {
      setError("请输入有效的 IANA 时区，如 Asia/Shanghai");
      return;
    }
    save.mutate();
  }

  if (settings.isLoading) return <PageLoading label="正在加载设置" />;
  if (settings.isError) return <ErrorState title="设置加载失败" description="请检查网络后重试。" onRetry={() => void settings.refetch()} />;

  return (
    <div className="space-y-4">
      <PageHeader
        eyebrow={breedingSection ? "BREEDING PREFERENCES" : "SYSTEM PREFERENCES"}
        title={breedingSection ? "繁殖设置" : "系统设置"}
        subtitle={breedingSection ? "新建配种与提醒默认值" : "时区与登录设备"}
        back={<BackButton fallback={breedingSection ? "/more" : "/"} label="返回" />}
      />

      <form onSubmit={submit}>
        <Card className="space-y-4">
          <div className="flex items-center gap-2 border-b border-line-subtle pb-3">
            <Settings2 className="h-4 w-4 text-brand-600" />
            <h2 className="text-[15px] font-semibold text-ink">{breedingSection ? "繁殖规则" : "通用设置"}</h2>
          </div>
          {breedingSection ? (
            <>
              <Field label="默认妊娠天数" required hint="仅用于新建配种">
                <Input type="number" min={1} max={365} value={gestation} onChange={(event) => setGestation(Number(event.target.value))} disabled={save.isPending} />
              </Field>
              <Field label="提前提醒天数" required hint="预产提醒范围">
                <Input type="number" min={0} max={60} value={reminder} onChange={(event) => setReminder(Number(event.target.value))} disabled={save.isPending} />
              </Field>
            </>
          ) : (
            <Field label="应用时区" required hint="如 Asia/Shanghai">
              <Input value={timezone} onChange={(event) => setTimezone(event.target.value)} list="timezone-options" disabled={save.isPending} />
              <datalist id="timezone-options">
                <option value="Asia/Shanghai" />
                <option value="Asia/Hong_Kong" />
                <option value="Asia/Tokyo" />
                <option value="UTC" />
              </datalist>
            </Field>
          )}
          <ErrorNotice message={error} />
          {message && <p role="status" className="flex items-center gap-2 rounded-xl bg-brand-50 px-3 py-2.5 text-sm text-brand-800"><CheckCircle2 className="h-4 w-4" /> {message}</p>}
          <Button type="submit" className="w-full" loading={save.isPending} disabled={!dirty}>保存设置</Button>
        </Card>
      </form>

      {!breedingSection && (
        <>
          <Card>
            <CardTitle>外观</CardTitle>
            <div role="group" aria-label="外观主题" className="grid grid-cols-3 gap-2">
              {themeOptions.map(({ value, label, icon: Icon }) => {
                const selected = theme.preference === value;
                return (
                  <button
                    key={value}
                    type="button"
                    aria-pressed={selected}
                    onClick={() => theme.setPreference(value)}
                    className={`flex min-h-16 flex-col items-center justify-center gap-1.5 rounded-xl border px-2 py-2.5 text-xs font-medium transition-colors ${
                      selected
                        ? "border-primary bg-brand-50 text-brand-800"
                        : "border-line bg-surface text-ink-soft hover:border-line-strong hover:bg-subtle"
                    }`}
                  >
                    <Icon className="h-4 w-4" />
                    {label}
                  </button>
                );
              })}
            </div>
            <p className="mt-2.5 text-xs text-muted">主题偏好仅保存在此设备。</p>
          </Card>

          <Card>
            <CardTitle action={<Badge tone="slate">{sessions.data?.items.filter((session) => !session.revoked_at).length ?? 0} 个活跃设备</Badge>}>登录设备</CardTitle>
            {sessions.isLoading ? (
              <div className="space-y-3">{Array.from({ length: 2 }, (_, index) => <Skeleton key={index} className="h-16" />)}</div>
            ) : sessions.isError ? (
              <ErrorState title="设备列表加载失败" onRetry={() => void sessions.refetch()} />
            ) : (
              <ul className="divide-y divide-line-subtle">
                {sessions.data?.items.map((session) => {
                  const device = deviceLabel(session);
                  return (
                    <li key={session.id} className="flex items-center gap-3 py-3 first:pt-0 last:pb-0">
                      <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-subtle text-muted ring-1 ring-line-subtle">
                        {device.mobile ? <Smartphone className="h-[18px] w-[18px]" /> : <Laptop className="h-[18px] w-[18px]" />}
                      </span>
                      <div className="min-w-0 flex-1">
                        <p className="flex flex-wrap items-center gap-1.5 text-sm font-medium text-ink">
                          {device.label}
                          {session.current && <Badge tone="brand">当前设备</Badge>}
                          {session.revoked_at && <Badge tone="slate">已退出</Badge>}
                        </p>
                        <p className="mt-0.5 truncate text-[11px] text-muted">最近使用 {formatDateTime(session.last_used_at)} · {session.ip_address || "未知 IP"}</p>
                      </div>
                      {!session.current && !session.revoked_at && (
                        <Button size="sm" variant="ghost" onClick={() => { setRevokeError(null); setRevokeTarget(session); }} aria-label={`退出${device.label}`}><LogOut className="h-4 w-4" /></Button>
                      )}
                    </li>
                  );
                })}
              </ul>
            )}
          </Card>

          <ConfirmDialog
            open={revokeTarget !== null}
            title="退出这台设备"
            confirmText="确认退出"
            destructive
            loading={revoke.isPending}
            error={revokeError ?? undefined}
            onClose={() => { if (!revoke.isPending) setRevokeTarget(null); }}
            onConfirm={() => revokeTarget && revoke.mutate(revokeTarget.id)}
          >
            退出后该设备需重新登录。
          </ConfirmDialog>
        </>
      )}
    </div>
  );
}
