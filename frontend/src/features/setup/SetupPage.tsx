import { useState, type FormEvent } from "react";
import { useNavigate } from "react-router-dom";
import { ArrowRight, Check, Eye, EyeOff, LockKeyhole, UserRound } from "lucide-react";
import { useAuth } from "../../lib/auth";
import { ApiError } from "../../lib/api/client";
import { Button, ErrorNotice, Field, Input } from "../../components/ui";
import { AuthShell } from "../../components/AuthShell";

interface FieldErrors {
  username?: string;
  password?: string;
  confirm?: string;
}

export function SetupPage() {
  const { completeSetup } = useAuth();
  const navigate = useNavigate();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [fieldErrors, setFieldErrors] = useState<FieldErrors>({});
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const passwordChecks = [password.length >= 8, /[A-Za-z]/.test(password), /[0-9]/.test(password)];
  const strength = passwordChecks.filter(Boolean).length;

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (loading) return;
    const errors: FieldErrors = {};
    if (!username.trim()) errors.username = "请输入用户名";
    if (password.length < 8) errors.password = "密码至少需要 8 个字符";
    if (password !== confirm) errors.confirm = "两次输入的密码不一致";
    setFieldErrors(errors);
    setError(null);
    if (Object.keys(errors).length > 0) return;

    setLoading(true);
    try {
      await completeSetup(username.trim(), password);
      navigate("/", { replace: true });
    } catch (err) {
      if (err instanceof ApiError && err.code === "already_initialized") {
        navigate("/login", { replace: true });
        return;
      }
      if (err instanceof ApiError) {
        const nextErrors: FieldErrors = {};
        for (const [field, message] of Object.entries(err.fields ?? {})) {
          if (field === "username" || field === "password") nextErrors[field] = message;
        }
        setFieldErrors(nextErrors);
      }
      setError(err instanceof ApiError ? err.message : "初始化失败，请稍后重试");
    } finally {
      setLoading(false);
    }
  }

  return (
    <AuthShell
      title="初始化你的牧场"
      subtitle="首次使用，设置一个管理员账号即可开始。"
      footer="初始化完成后，此页面将不可再访问"
    >
      <form onSubmit={submit} className="space-y-4" noValidate>
        <Field label="用户名" required error={fieldErrors.username} hint="用于登录，创建后不可更改">
          <div className="relative">
            <UserRound className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-stone-400" />
            <Input
              value={username}
              onChange={(event) => {
                setUsername(event.target.value);
                setFieldErrors((current) => ({ ...current, username: undefined }));
              }}
              className="pl-10"
              autoComplete="username"
              aria-label="用户名"
              maxLength={100}
              placeholder="请输入用户名"
              required
              autoFocus
              aria-invalid={Boolean(fieldErrors.username)}
            />
          </div>
        </Field>
        <Field label="密码" required error={fieldErrors.password} hint="至少 8 个字符，建议包含字母和数字">
          <div className="relative">
            <LockKeyhole className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-stone-400" />
            <Input
              type={showPassword ? "text" : "password"}
              value={password}
              onChange={(event) => {
                setPassword(event.target.value);
                setFieldErrors((current) => ({ ...current, password: undefined }));
              }}
              className="px-10"
              autoComplete="new-password"
              aria-label="密码"
              placeholder="设置登录密码"
              required
              aria-invalid={Boolean(fieldErrors.password)}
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
          {password && (
            <div className="flex items-center gap-2 pt-1">
              <div className="flex flex-1 gap-1" aria-label={`密码强度：${["很弱", "较弱", "一般", "良好"][strength]}`}>
                {[0, 1, 2].map((index) => (
                  <span
                    key={index}
                    className={`h-1 flex-1 rounded-full transition-colors ${
                      index < strength ? (strength < 2 ? "bg-rose-400" : strength === 2 ? "bg-amber-400" : "bg-brand-500") : "bg-stone-200"
                    }`}
                  />
                ))}
              </div>
              <span className="text-[11px] text-stone-500">{["很弱", "较弱", "一般", "良好"][strength]}</span>
            </div>
          )}
        </Field>
        <Field label="确认密码" required error={fieldErrors.confirm}>
          <div className="relative">
            <Check className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-stone-400" />
            <Input
              type={showPassword ? "text" : "password"}
              value={confirm}
              onChange={(event) => {
                setConfirm(event.target.value);
                setFieldErrors((current) => ({ ...current, confirm: undefined }));
              }}
              className="pl-10"
              autoComplete="new-password"
              aria-label="确认密码"
              placeholder="再次输入密码"
              required
              aria-invalid={Boolean(fieldErrors.confirm)}
            />
          </div>
        </Field>
        <ErrorNotice message={error} />
        <Button type="submit" className="mt-1 w-full" loading={loading}>
          {!loading && <ArrowRight className="h-4 w-4" />}
          {loading ? "正在创建…" : "创建并进入工作台"}
        </Button>
      </form>
    </AuthShell>
  );
}
