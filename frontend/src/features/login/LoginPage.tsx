import { useState, type FormEvent } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { ArrowRight, Eye, EyeOff, LockKeyhole, UserRound } from "lucide-react";
import { useAuth } from "../../lib/auth";
import { ApiError } from "../../lib/api/client";
import { Button, ErrorNotice, Field, Input } from "../../components/ui";
import { AuthShell } from "../../components/AuthShell";

export function LoginPage() {
  const { signIn } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const locationState = location.state as { from?: string; notice?: string } | null;
  const from = locationState?.from ?? "/";
  const notice = locationState?.notice;
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (loading) return;
    setError(null);
    setLoading(true);
    try {
      await signIn(username.trim(), password);
      navigate(from, { replace: true });
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "登录失败，请稍后重试");
    } finally {
      setLoading(false);
    }
  }

  return (
    <AuthShell
      title="欢迎回来"
      subtitle="登录你的牧场工作台，继续今天的照料。"
      footer="自托管 · 数据保存在你自己的服务器上"
    >
      <form onSubmit={submit} className="space-y-4">
        <Field label="用户名" required>
          <div className="relative">
            <UserRound className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-stone-400" />
            <Input
              value={username}
              onChange={(event) => {
                setUsername(event.target.value);
                if (error) setError(null);
              }}
              className="pl-10"
              autoComplete="username"
              aria-label="用户名"
              placeholder="请输入用户名"
              required
              autoFocus
            />
          </div>
        </Field>
        <Field label="密码" required>
          <div className="relative">
            <LockKeyhole className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-stone-400" />
            <Input
              type={showPassword ? "text" : "password"}
              value={password}
              onChange={(event) => {
                setPassword(event.target.value);
                if (error) setError(null);
              }}
              className="px-10"
              autoComplete="current-password"
              aria-label="密码"
              placeholder="请输入密码"
              required
            />
            <button
              type="button"
              onClick={() => setShowPassword((visible) => !visible)}
              className="absolute right-2 top-1/2 flex h-8 w-8 -translate-y-1/2 items-center justify-center rounded-lg text-stone-400 transition hover:bg-stone-100 hover:text-stone-700"
              aria-label={showPassword ? "隐藏密码" : "显示密码"}
            >
              {showPassword ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
            </button>
          </div>
        </Field>
        <ErrorNotice message={error ?? notice} />
        <Button type="submit" className="mt-1 w-full" loading={loading}>
          {!loading && <ArrowRight className="h-4 w-4" />}
          {loading ? "正在登录…" : "登录工作台"}
        </Button>
      </form>
    </AuthShell>
  );
}
