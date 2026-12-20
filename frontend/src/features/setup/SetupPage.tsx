import { useState, type FormEvent } from "react";
import { useNavigate } from "react-router-dom";
import { ArrowRight, Eye, EyeOff, LockKeyhole, UserRound } from "lucide-react";
import { useAuth } from "../../lib/auth";
import { ApiError } from "../../lib/api/client";
import { Button, ErrorNotice, Field, Input } from "../../components/ui";
import { AuthShell } from "../../components/AuthShell";

interface FieldErrors {
  username?: string;
  password?: string;
  confirm?: string;
}

const strengthLabels = ["很弱", "较弱", "一般", "良好"];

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
      subtitle="创建管理员账号"
      footer="仅可初始化一次"
    >
      <form onSubmit={submit} className="space-y-4" noValidate>
        <Field label="用户名" required error={fieldErrors.username} hint="创建后不可更改">
          <Input
            leadingIcon={UserRound}
            value={username}
            onChange={(event) => {
              setUsername(event.target.value);
              setFieldErrors((current) => ({ ...current, username: undefined }));
            }}
            autoComplete="username"
            maxLength={100}
            placeholder="请输入用户名"
            required
            autoFocus
            disabled={loading}
          />
        </Field>
        <Field label="密码" required error={fieldErrors.password} hint="至少 8 位，建议字母+数字">
          <Input
            type={showPassword ? "text" : "password"}
            leadingIcon={LockKeyhole}
            value={password}
            onChange={(event) => {
              setPassword(event.target.value);
              setFieldErrors((current) => ({ ...current, password: undefined }));
            }}
            autoComplete="new-password"
            placeholder="设置登录密码"
            required
            disabled={loading}
            trailing={
              <button
                type="button"
                onClick={() => setShowPassword((visible) => !visible)}
                className="flex h-8 w-8 items-center justify-center rounded-lg text-muted transition-colors hover:bg-subtle hover:text-ink"
                aria-label={showPassword ? "隐藏密码" : "显示密码"}
              >
                {showPassword ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
              </button>
            }
          />
        </Field>
        {password && (
          <div className="-mt-2 flex items-center gap-2">
            <div className="flex flex-1 gap-1" aria-label={`密码强度：${strengthLabels[strength]}`}>
              {[0, 1, 2].map((index) => (
                <span
                  key={index}
                  className={`h-1 flex-1 rounded-full transition-colors ${
                    index < strength
                      ? strength < 2
                        ? "bg-danger-solid"
                        : strength === 2
                          ? "bg-warn-solid"
                          : "bg-brand-500"
                      : "bg-sunken"
                  }`}
                />
              ))}
            </div>
            <span className="text-[11px] text-muted">{strengthLabels[strength]}</span>
          </div>
        )}
        <Field label="确认密码" required error={fieldErrors.confirm}>
          <Input
            type={showPassword ? "text" : "password"}
            leadingIcon={LockKeyhole}
            value={confirm}
            onChange={(event) => {
              setConfirm(event.target.value);
              setFieldErrors((current) => ({ ...current, confirm: undefined }));
            }}
            autoComplete="new-password"
            placeholder="再次输入密码"
            required
            disabled={loading}
          />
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
