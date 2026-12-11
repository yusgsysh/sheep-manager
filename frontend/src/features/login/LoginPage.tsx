import { useState, type FormEvent } from "react";
import { useNavigate } from "react-router-dom";
import { useAuth } from "../../lib/auth";
import { ApiError } from "../../lib/api/client";
import { Button, Card, ErrorNotice, Field, Input } from "../../components/ui";

export function LoginPage() {
  const { signIn } = useAuth();
  const navigate = useNavigate();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError(null);
    setLoading(true);
    try {
      await signIn(username.trim(), password);
      navigate("/", { replace: true });
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "登录失败，请稍后重试");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-gradient-to-b from-emerald-800 to-emerald-950 px-4">
      <div className="w-full max-w-sm">
        <div className="mb-6 text-center text-emerald-50">
          <div className="mx-auto mb-3 flex h-16 w-16 items-center justify-center rounded-2xl bg-white/10 text-4xl">🐑</div>
          <h1 className="text-2xl font-bold">Sheep Manager</h1>
          <p className="mt-1 text-sm text-emerald-100/80">羊群档案 · 繁殖 · 预产提醒</p>
        </div>
        <Card>
          <form onSubmit={submit} className="space-y-4">
            <Field label="用户名" required>
              <Input
                value={username}
                onChange={(event) => setUsername(event.target.value)}
                autoComplete="username"
                required
                autoFocus
              />
            </Field>
            <Field label="密码" required>
              <Input
                type="password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                autoComplete="current-password"
                required
              />
            </Field>
            <ErrorNotice message={error} />
            <Button type="submit" className="w-full" loading={loading}>
              登录
            </Button>
          </form>
        </Card>
        <p className="mt-4 text-center text-xs text-emerald-100/60">自托管 · 数据保存在你自己的服务器上</p>
      </div>
    </div>
  );
}
