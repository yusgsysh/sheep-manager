import { useState, type FormEvent } from "react";
import { useNavigate } from "react-router-dom";
import { useAuth } from "../../lib/auth";
import { ApiError } from "../../lib/api/client";
import { Button, Card, ErrorNotice, Field, Input } from "../../components/ui";

export function SetupPage() {
  const { completeSetup } = useAuth();
  const navigate = useNavigate();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError(null);
    if (username.trim() === "") {
      setError("请输入用户名");
      return;
    }
    if (password.length < 8) {
      setError("密码至少需要 8 个字符");
      return;
    }
    if (password !== confirm) {
      setError("两次输入的密码不一致");
      return;
    }
    setLoading(true);
    try {
      await completeSetup(username.trim(), password);
      navigate("/", { replace: true });
    } catch (err) {
      if (err instanceof ApiError && err.code === "already_initialized") {
        navigate("/login", { replace: true });
        return;
      }
      const fieldMessage = err instanceof ApiError ? Object.values(err.fields ?? {})[0] : undefined;
      setError(fieldMessage ?? (err instanceof ApiError ? err.message : "初始化失败，请稍后重试"));
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-gradient-to-b from-emerald-800 to-emerald-950 px-4 py-8">
      <div className="w-full max-w-sm">
        <div className="mb-6 text-center text-emerald-50">
          <div className="mx-auto mb-3 flex h-16 w-16 items-center justify-center rounded-2xl bg-white/10 text-4xl">🐑</div>
          <h1 className="text-2xl font-bold">初始化 Sheep Manager</h1>
          <p className="mt-1 text-sm text-emerald-100/80">首次使用，请设置管理员账号和密码</p>
        </div>
        <Card>
          <form onSubmit={submit} className="space-y-4">
            <Field label="用户名" required hint="用于登录，创建后不可更改">
              <Input
                value={username}
                onChange={(event) => setUsername(event.target.value)}
                autoComplete="username"
                maxLength={100}
                required
                autoFocus
              />
            </Field>
            <Field label="密码" required hint="至少 8 个字符">
              <Input
                type="password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                autoComplete="new-password"
                required
              />
            </Field>
            <Field label="确认密码" required>
              <Input
                type="password"
                value={confirm}
                onChange={(event) => setConfirm(event.target.value)}
                autoComplete="new-password"
                required
              />
            </Field>
            <ErrorNotice message={error} />
            <Button type="submit" className="w-full" loading={loading}>
              创建并登录
            </Button>
          </form>
        </Card>
        <p className="mt-4 text-center text-xs text-emerald-100/60">初始化完成后，此页面将不可再访问</p>
      </div>
    </div>
  );
}
