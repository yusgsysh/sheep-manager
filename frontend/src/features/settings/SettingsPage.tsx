import { useEffect, useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import * as api from "../../lib/api/client";
import { ApiError } from "../../lib/api/client";
import { Button, Card, CardTitle, ErrorNotice, Field, Input, PageHeader, Spinner } from "../../components/ui";
import { formatDateTime } from "../../lib/format";

export function SettingsPage() {
  const queryClient = useQueryClient();
  const settings = useQuery({ queryKey: ["settings"], queryFn: api.getSettings });
  const sessions = useQuery({ queryKey: ["sessions"], queryFn: api.listSessions });

  const [gestation, setGestation] = useState(147);
  const [reminder, setReminder] = useState(5);
  const [timezone, setTimezone] = useState("Asia/Shanghai");
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!settings.data) return;
    setGestation(settings.data.default_gestation_days);
    setReminder(settings.data.reminder_days_before);
    setTimezone(settings.data.timezone);
  }, [settings.data]);

  const save = useMutation({
    mutationFn: () =>
      api.updateSettings({
        default_gestation_days: gestation,
        reminder_days_before: reminder,
        timezone,
      }),
    onSuccess: () => {
      setError(null);
      setMessage("设置已保存");
      void queryClient.invalidateQueries({ queryKey: ["settings"] });
      void queryClient.invalidateQueries({ queryKey: ["dashboard"] });
      void queryClient.invalidateQueries({ queryKey: ["calendar"] });
      window.setTimeout(() => setMessage(null), 2500);
    },
    onError: (err) => {
      setMessage(null);
      setError(err instanceof ApiError ? err.message : "保存失败");
    },
  });

  const revoke = useMutation({
    mutationFn: (id: string) => api.revokeSession(id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["sessions"] });
    },
  });

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError(null);
    save.mutate();
  }

  if (settings.isLoading) {
    return (
      <div className="flex justify-center py-16 text-emerald-700">
        <Spinner className="h-8 w-8" />
      </div>
    );
  }

  return (
    <div className="space-y-4">
      <PageHeader title="设置" subtitle="这些参数会应用到新建记录和首页提醒" />

      <form onSubmit={submit}>
        <Card className="space-y-4">
          <Field label="默认妊娠天数" required hint="新建配种记录时预填，不回写历史记录">
            <Input
              type="number"
              min={1}
              max={365}
              value={gestation}
              onChange={(event) => setGestation(Number(event.target.value))}
            />
          </Field>
          <Field label="提前提醒天数" required hint="首页显示未来多少天内的预产记录">
            <Input
              type="number"
              min={0}
              max={60}
              value={reminder}
              onChange={(event) => setReminder(Number(event.target.value))}
            />
          </Field>
          <Field label="应用时区" required hint="用于判断“今天”和日期边界，例如 Asia/Shanghai">
            <Input value={timezone} onChange={(event) => setTimezone(event.target.value)} />
          </Field>
          <ErrorNotice message={error} />
          {message && <p className="rounded-xl bg-emerald-50 px-3 py-2 text-sm text-emerald-800">{message}</p>}
          <Button type="submit" className="w-full" loading={save.isPending}>
            保存设置
          </Button>
        </Card>
      </form>

      <Card>
        <CardTitle>登录设备</CardTitle>
        {sessions.isLoading ? (
          <Spinner />
        ) : (
          <ul className="divide-y divide-slate-100">
            {sessions.data?.items.map((session) => (
              <li key={session.id} className="flex items-center justify-between gap-2 py-2.5">
                <div className="min-w-0">
                  <p className="text-sm font-medium text-slate-800">
                    {session.device_name ? session.device_name.slice(0, 60) : "未知设备"}
                    {session.current && <span className="ml-2 rounded-full bg-emerald-50 px-1.5 py-0.5 text-[10px] text-emerald-700">当前</span>}
                  </p>
                  <p className="truncate text-xs text-slate-500">
                    最近使用 {formatDateTime(session.last_used_at)} · {session.ip_address || "未知 IP"}
                  </p>
                </div>
                {!session.current && !session.revoked_at && (
                  <Button size="sm" variant="ghost" loading={revoke.isPending && revoke.variables === session.id} onClick={() => revoke.mutate(session.id)}>
                    退出
                  </Button>
                )}
              </li>
            ))}
          </ul>
        )}
      </Card>

      <p className="text-center text-xs text-slate-400">
        修改默认妊娠天数只影响新建记录；已有记录的预产期保持不变。
      </p>
    </div>
  );
}
