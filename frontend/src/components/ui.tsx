import { cloneElement, isValidElement, useEffect, useId, useRef } from "react";
import { createPortal } from "react-dom";
import type { ReactElement } from "react";
import type {
  ButtonHTMLAttributes,
  InputHTMLAttributes,
  ReactNode,
  SelectHTMLAttributes,
  TextareaHTMLAttributes,
} from "react";
import { AlertCircle, CircleAlert, Inbox, X } from "lucide-react";
import type { LucideIcon } from "lucide-react";
import { Link } from "react-router-dom";
import type { LinkProps } from "react-router-dom";

export function cn(...values: Array<string | false | null | undefined>): string {
  return values.filter(Boolean).join(" ");
}

type ButtonVariant = "primary" | "secondary" | "danger" | "ghost";
type ButtonSize = "sm" | "md";

const buttonVariants: Record<ButtonVariant, string> = {
  primary:
    "bg-brand-700 text-white shadow-sm shadow-brand-900/15 hover:bg-brand-800 active:bg-brand-900 disabled:bg-brand-700/45 disabled:shadow-none",
  secondary:
    "border border-stone-200 bg-white text-stone-700 shadow-sm shadow-stone-900/5 hover:border-stone-300 hover:bg-stone-50 active:bg-stone-100 disabled:opacity-50",
  danger: "bg-rose-700 text-white shadow-sm shadow-rose-900/15 hover:bg-rose-800 active:bg-rose-900 disabled:opacity-50",
  ghost: "text-stone-600 hover:bg-stone-100 hover:text-stone-900 active:bg-stone-200 disabled:opacity-50",
};

const buttonSizes: Record<ButtonSize, string> = {
  sm: "h-9 rounded-lg px-3 text-sm",
  md: "h-11 rounded-xl px-4 text-[15px]",
};

const buttonBase =
  "inline-flex shrink-0 items-center justify-center gap-2 whitespace-nowrap font-medium transition-all duration-150 hover:-translate-y-px active:translate-y-0";

export function Button({
  variant = "primary",
  size = "md",
  loading = false,
  className,
  children,
  disabled,
  type = "button",
  ...rest
}: ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: ButtonVariant;
  size?: ButtonSize;
  loading?: boolean;
}) {
  return (
    <button
      type={type}
      className={cn(
        buttonBase,
        "disabled:cursor-not-allowed disabled:hover:translate-y-0",
        buttonVariants[variant],
        buttonSizes[size],
        className,
      )}
      disabled={disabled || loading}
      aria-busy={loading || undefined}
      {...rest}
    >
      {loading && <Spinner className="h-4 w-4" />}
      {children}
    </button>
  );
}

export function LinkButton({
  variant = "primary",
  size = "md",
  className,
  children,
  ...rest
}: LinkProps & {
  variant?: ButtonVariant;
  size?: ButtonSize;
}) {
  return (
    <Link className={cn(buttonBase, buttonVariants[variant], buttonSizes[size], className)} {...rest}>
      {children}
    </Link>
  );
}

const temporalInputTypes = new Set(["date", "time", "datetime-local", "month", "week"]);

export function Input({ className, type, ...rest }: InputHTMLAttributes<HTMLInputElement>) {
  if (type && temporalInputTypes.has(type)) {
    // Safari sizes a native date picker's padding and border outside its box, so
    // the field pokes out of its card no matter what width it is given. Draw the
    // frame on a plain wrapper instead and let the field fill it as a borderless,
    // padding-free box, which Safari cannot grow past the frame.
    return (
      <span
        className={cn(
          "relative block h-11 w-full rounded-xl border border-stone-200 bg-white px-3 shadow-sm shadow-stone-900/[0.02] transition hover:border-stone-300 focus-within:border-brand-500 focus-within:ring-4 focus-within:ring-brand-500/10 has-[:disabled]:bg-stone-100",
          className,
        )}
      >
        <input
          type={type}
          className="block h-full w-full min-w-0 border-0 bg-transparent p-0 text-base text-stone-900 outline-none disabled:text-stone-500"
          {...rest}
        />
      </span>
    );
  }
  return (
    <input
      type={type}
      className={cn(
        "h-11 w-full rounded-xl border border-stone-200 bg-white px-3 text-base text-stone-900 shadow-sm shadow-stone-900/[0.02] outline-none transition placeholder:text-stone-400 hover:border-stone-300 focus:border-brand-500 focus:ring-4 focus:ring-brand-500/10 disabled:bg-stone-100 disabled:text-stone-500",
        className,
      )}
      {...rest}
    />
  );
}

export function Textarea({ className, ...rest }: TextareaHTMLAttributes<HTMLTextAreaElement>) {
  return (
    <textarea
      className={cn(
        "min-h-24 w-full rounded-xl border border-stone-200 bg-white px-3 py-2.5 text-base leading-6 text-stone-900 shadow-sm shadow-stone-900/[0.02] outline-none transition placeholder:text-stone-400 hover:border-stone-300 focus:border-brand-500 focus:ring-4 focus:ring-brand-500/10 disabled:bg-stone-100",
        className,
      )}
      {...rest}
    />
  );
}

export function Select({ className, children, ...rest }: SelectHTMLAttributes<HTMLSelectElement>) {
  return (
    <select
      className={cn(
        "h-11 w-full appearance-auto rounded-xl border border-stone-200 bg-white px-3 pr-8 text-base text-stone-900 shadow-sm shadow-stone-900/[0.02] outline-none transition hover:border-stone-300 focus:border-brand-500 focus:ring-4 focus:ring-brand-500/10 disabled:bg-stone-100",
        className,
      )}
      {...rest}
    >
      {children}
    </select>
  );
}

export function Field({
  label,
  required,
  error,
  hint,
  children,
}: {
  label: string;
  required?: boolean;
  error?: string;
  hint?: string;
  children: ReactNode;
}) {
  const generatedId = useId();
  const providedId = isValidElement(children) ? (children as ReactElement<{ id?: string }>).props.id : undefined;
  const controlId = providedId ?? generatedId;
  const control = isValidElement(children)
    ? cloneElement(children as ReactElement<{ id?: string }>, { id: controlId })
    : children;

  return (
    <div className="block space-y-1.5">
      <label htmlFor={controlId} className="flex items-center gap-1 text-sm font-medium text-stone-700">
        {label}
        {required && <span className="text-rose-600" aria-hidden="true">*</span>}
      </label>
      {control}
      {hint && !error && <span className="block text-xs leading-5 text-stone-500">{hint}</span>}
      {error && (
        <span className="flex items-center gap-1 text-xs font-medium text-rose-600" role="alert">
          <AlertCircle className="h-3.5 w-3.5 shrink-0" />
          {error}
        </span>
      )}
    </div>
  );
}

export function Card({ className, children }: { className?: string; children: ReactNode }) {
  return (
    <div className={cn("rounded-2xl border border-stone-200/85 bg-white p-4 shadow-card sm:p-5", className)}>
      {children}
    </div>
  );
}

export function CardTitle({ children, action }: { children: ReactNode; action?: ReactNode }) {
  return (
    <div className="mb-3 flex items-center justify-between gap-3">
      <h2 className="min-w-0 text-[15px] font-semibold tracking-tight text-stone-900">{children}</h2>
      {action && <div className="shrink-0">{action}</div>}
    </div>
  );
}

type Tone = "emerald" | "amber" | "sky" | "rose" | "slate" | "violet" | "brand";

const toneClasses: Record<Tone, string> = {
  emerald: "bg-brand-50 text-brand-800 ring-brand-600/20",
  amber: "bg-amber-50 text-amber-800 ring-amber-600/20",
  sky: "bg-sky-50 text-sky-800 ring-sky-600/20",
  rose: "bg-rose-50 text-rose-800 ring-rose-600/20",
  slate: "bg-stone-100 text-stone-600 ring-stone-500/15",
  violet: "bg-violet-50 text-violet-800 ring-violet-600/20",
  brand: "bg-brand-50 text-brand-700 ring-brand-600/20",
};

export function Badge({
  tone = "slate",
  children,
  className,
  dot = false,
}: {
  tone?: Tone;
  children: ReactNode;
  className?: string;
  dot?: boolean;
}) {
  return (
    <span
      className={cn(
        "inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-full px-2.5 py-1 text-[11px] font-medium leading-none ring-1 ring-inset",
        toneClasses[tone],
        className,
      )}
    >
      {dot && <span className="h-1.5 w-1.5 rounded-full bg-current opacity-70" aria-hidden="true" />}
      {children}
    </span>
  );
}

export function Spinner({ className }: { className?: string }) {
  return (
    <svg
      className={cn("animate-spin text-current", className ?? "h-5 w-5")}
      viewBox="0 0 24 24"
      fill="none"
      role="status"
      aria-label="加载中"
    >
      <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="3" />
      <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v4a4 4 0 00-4 4H4z" />
    </svg>
  );
}

export function Skeleton({ className }: { className?: string }) {
  return <div className={cn("skeleton rounded-xl", className)} aria-hidden="true" />;
}

export function PageLoading({ label = "正在加载" }: { label?: string }) {
  return (
    <div className="space-y-4 py-2" role="status" aria-label={label}>
      <Skeleton className="h-20 w-full rounded-2xl" />
      <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
        {Array.from({ length: 4 }, (_, index) => (
          <Skeleton key={index} className="h-24" />
        ))}
      </div>
      <Skeleton className="h-52 w-full rounded-2xl" />
      <span className="sr-only">{label}</span>
    </div>
  );
}

export function EmptyState({
  title,
  description,
  action,
  icon: Icon = Inbox,
  compact = false,
}: {
  title: string;
  description?: string;
  action?: ReactNode;
  icon?: LucideIcon;
  compact?: boolean;
}) {
  return (
    <div
      className={cn(
        "rounded-2xl border border-dashed border-stone-300 bg-white/65 px-5 text-center",
        compact ? "py-6" : "py-10",
      )}
    >
      <span className="mx-auto mb-3 flex h-11 w-11 items-center justify-center rounded-2xl bg-brand-50 text-brand-600 ring-1 ring-brand-100">
        <Icon className="h-5 w-5" />
      </span>
      <p className="text-[15px] font-semibold text-stone-800">{title}</p>
      {description && <p className="mx-auto mt-1.5 max-w-sm text-sm leading-6 text-stone-500">{description}</p>}
      {action && <div className="mt-4 flex justify-center">{action}</div>}
    </div>
  );
}

export function ErrorState({
  title = "数据加载失败",
  description = "请检查网络连接后重试。",
  onRetry,
}: {
  title?: string;
  description?: string;
  onRetry?: () => void;
}) {
  return (
    <EmptyState
      icon={CircleAlert}
      title={title}
      description={description}
      action={onRetry ? <Button variant="secondary" onClick={onRetry}>重新加载</Button> : undefined}
    />
  );
}

export function PageHeader({
  title,
  subtitle,
  action,
  back,
  eyebrow,
}: {
  title: string;
  subtitle?: string;
  action?: ReactNode;
  back?: ReactNode;
  eyebrow?: string;
}) {
  return (
    <div className="mb-5 flex items-start justify-between gap-3">
      <div className="flex min-w-0 items-start gap-2">
        {back}
        <div className="min-w-0">
          {eyebrow && <p className="mb-1 text-[10px] font-semibold uppercase tracking-[0.18em] text-brand-600">{eyebrow}</p>}
          <h1 className="text-[22px] font-bold leading-tight tracking-tight text-stone-900 sm:text-2xl">{title}</h1>
          {subtitle && <p className="mt-1 text-[13px] leading-5 text-stone-500">{subtitle}</p>}
        </div>
      </div>
      {action && <div className="shrink-0">{action}</div>}
    </div>
  );
}

export function Modal({
  open,
  title,
  onClose,
  children,
  footer,
  dismissible = true,
}: {
  open: boolean;
  title: string;
  onClose: () => void;
  children: ReactNode;
  footer?: ReactNode;
  dismissible?: boolean;
}) {
  const titleId = useId();
  const dialogRef = useRef<HTMLDivElement>(null);
  const closeRef = useRef<HTMLButtonElement>(null);
  const onCloseRef = useRef(onClose);
  const dismissibleRef = useRef(dismissible);
  onCloseRef.current = onClose;
  dismissibleRef.current = dismissible;

  useEffect(() => {
    if (!open) return;
    const previousFocus = document.activeElement as HTMLElement | null;
    const previousOverflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    closeRef.current?.focus();

    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape" && dismissibleRef.current) {
        event.preventDefault();
        onCloseRef.current();
        return;
      }
      if (event.key !== "Tab" || !dialogRef.current) return;
      const focusable = Array.from(
        dialogRef.current.querySelectorAll<HTMLElement>(
          'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])',
        ),
      );
      if (focusable.length === 0) return;
      const first = focusable[0];
      const last = focusable[focusable.length - 1];
      if (event.shiftKey && document.activeElement === first) {
        event.preventDefault();
        last.focus();
      } else if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault();
        first.focus();
      }
    }

    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("keydown", handleKeyDown);
      document.body.style.overflow = previousOverflow;
      previousFocus?.focus();
    };
  }, [open]);

  if (!open) return null;
  return createPortal(
    <div
      className="fixed inset-0 z-50 flex items-end justify-center bg-stone-950/45 p-0 backdrop-blur-[2px] sm:items-center sm:p-4"
      role="dialog"
      aria-modal="true"
      aria-labelledby={titleId}
      onClick={(event) => {
        if (dismissible && event.target === event.currentTarget) onClose();
      }}
    >
      <div
        ref={dialogRef}
        className="flex max-h-[92dvh] w-full flex-col overflow-hidden rounded-t-[26px] bg-white shadow-2xl sm:max-w-md sm:rounded-2xl"
      >
        <div className="flex shrink-0 items-center justify-between border-b border-stone-100 px-5 py-4">
          <h2 id={titleId} className="text-base font-semibold text-stone-900">{title}</h2>
          <button
            ref={closeRef}
            type="button"
            onClick={onClose}
            disabled={!dismissible}
            className="-mr-1 rounded-full p-1.5 text-stone-400 transition hover:bg-stone-100 hover:text-stone-700 disabled:opacity-40"
            aria-label="关闭"
          >
            <X className="h-5 w-5" />
          </button>
        </div>
        <div className="min-h-0 flex-1 overflow-y-auto overscroll-contain px-5 py-4">{children}</div>
        {footer && <div className="flex shrink-0 justify-end gap-2 border-t border-stone-100 bg-stone-50/60 px-5 pt-3.5 pb-[calc(0.875rem+env(safe-area-inset-bottom))]">{footer}</div>}
      </div>
    </div>,
    document.body,
  );
}

export function ErrorNotice({ message, className }: { message?: string | null; className?: string }) {
  if (!message) return null;
  return (
    <p
      role="alert"
      className={cn("flex items-start gap-2 rounded-xl bg-rose-50 px-3 py-2.5 text-sm leading-5 text-rose-700 ring-1 ring-inset ring-rose-100", className)}
    >
      <AlertCircle className="mt-0.5 h-4 w-4 shrink-0" />
      <span>{message}</span>
    </p>
  );
}
