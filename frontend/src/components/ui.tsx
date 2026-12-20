import { cloneElement, isValidElement, useEffect, useId, useRef } from "react";
import { createPortal } from "react-dom";
import type { ReactElement, ReactNode } from "react";
import type {
  ButtonHTMLAttributes,
  InputHTMLAttributes,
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
    "bg-primary text-on-primary shadow-sm hover:bg-primary-hover active:bg-primary-active disabled:bg-primary/45 disabled:shadow-none",
  secondary:
    "border border-line bg-surface text-ink-soft hover:border-line-strong hover:bg-subtle active:bg-sunken disabled:opacity-50",
  danger:
    "bg-danger-solid text-white shadow-sm hover:bg-danger-solid-hover active:opacity-90 disabled:opacity-50",
  ghost: "text-muted hover:bg-subtle hover:text-ink active:bg-sunken disabled:opacity-50",
};

const buttonSizes: Record<ButtonSize, string> = {
  sm: "h-9 rounded-lg px-3 text-[13px]",
  md: "h-11 rounded-xl px-4 text-[15px]",
};

const buttonBase =
  "inline-flex shrink-0 items-center justify-center gap-2 whitespace-nowrap font-medium transition-colors duration-150 disabled:cursor-not-allowed";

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
      className={cn(buttonBase, buttonVariants[variant], buttonSizes[size], className)}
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

export function IconButton({
  label,
  icon: Icon,
  variant = "ghost",
  size = "md",
  className,
  type = "button",
  ...rest
}: Omit<ButtonHTMLAttributes<HTMLButtonElement>, "aria-label"> & {
  label: string;
  icon: LucideIcon;
  variant?: ButtonVariant;
  size?: ButtonSize;
}) {
  return (
    <button
      type={type}
      aria-label={label}
      title={rest.title ?? label}
      className={cn(
        buttonBase,
        buttonVariants[variant],
        size === "sm" ? "h-9 w-9 rounded-lg" : "h-11 w-11 rounded-xl",
        className,
      )}
      {...rest}
    >
      <Icon className={size === "sm" ? "h-4 w-4" : "h-[18px] w-[18px]"} />
    </button>
  );
}

const fieldBase =
  "h-11 w-full rounded-xl border border-line bg-surface text-base text-ink outline-none transition-colors placeholder:text-faint hover:border-line-strong focus:border-primary focus:ring-4 focus:ring-primary/15 disabled:bg-subtle disabled:text-muted aria-invalid:border-danger-solid aria-invalid:ring-danger-solid/10";

const temporalInputTypes = new Set(["date", "time", "datetime-local", "month", "week"]);

export function Input({
  className,
  type,
  leadingIcon: LeadingIcon,
  trailing,
  ...rest
}: InputHTMLAttributes<HTMLInputElement> & {
  leadingIcon?: LucideIcon;
  trailing?: ReactNode;
}) {
  if (type && temporalInputTypes.has(type)) {
    // Safari sizes a native date picker's padding and border outside its box, so
    // the field pokes out of its card no matter what width it is given. Draw the
    // frame on a plain wrapper instead and let the field fill it as a borderless,
    // padding-free box, which Safari cannot grow past the frame.
    return (
      <span
        className={cn(
          "relative block h-11 w-full rounded-xl border border-line bg-surface px-3 transition-colors hover:border-line-strong focus-within:border-primary focus-within:ring-4 focus-within:ring-primary/15 has-[:disabled]:bg-subtle has-[input[aria-invalid=true]]:border-danger-solid has-[input[aria-invalid=true]]:ring-4 has-[input[aria-invalid=true]]:ring-danger-solid/10",
          className,
        )}
      >
        <input
          type={type}
          className="block h-full w-full min-w-0 border-0 bg-transparent p-0 text-base text-ink outline-none disabled:text-muted"
          {...rest}
        />
      </span>
    );
  }

  const input = (
    <input
      type={type}
      className={cn(
        fieldBase,
        "px-3",
        LeadingIcon && "pl-10",
        trailing ? "pr-11" : null,
        className,
      )}
      {...rest}
    />
  );

  if (!LeadingIcon && !trailing) return input;

  return (
    <div className="relative">
      {LeadingIcon && (
        <LeadingIcon
          className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-faint"
          aria-hidden="true"
        />
      )}
      {input}
      {trailing ? (
        <span className="absolute right-1.5 top-1/2 flex -translate-y-1/2 items-center">{trailing}</span>
      ) : null}
    </div>
  );
}

export function Textarea({ className, ...rest }: TextareaHTMLAttributes<HTMLTextAreaElement>) {
  return (
    <textarea
      className={cn(fieldBase, "min-h-24 px-3 py-2.5 leading-6", className)}
      {...rest}
    />
  );
}

export function Select({ className, children, ...rest }: SelectHTMLAttributes<HTMLSelectElement>) {
  return (
    <select
      className={cn(fieldBase, "appearance-auto px-3 pr-8", className)}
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
  const providedId = isValidElement(children)
    ? (children as ReactElement<{ id?: string }>).props.id
    : undefined;
  const controlId = providedId ?? generatedId;
  const messageId = `${controlId}-message`;
  const hasMessage = Boolean(error || hint);

  let control = children;
  if (isValidElement(children)) {
    try {
      control = cloneElement(children as ReactElement<Record<string, unknown>>, {
        id: controlId,
        "aria-invalid": error ? true : undefined,
        "aria-describedby": hasMessage ? messageId : undefined,
      });
    } catch {
      control = children;
    }
  }

  return (
    <div className="block space-y-1.5">
      <label htmlFor={controlId} className="flex items-center gap-1 text-sm font-medium text-ink-soft">
        {label}
        {required && <span className="text-danger-ink" aria-hidden="true">*</span>}
      </label>
      {control}
      {hint && !error && (
        <span id={messageId} className="block text-xs leading-5 text-muted">{hint}</span>
      )}
      {error && (
        <span id={messageId} className="flex items-center gap-1 text-xs font-medium text-danger-ink" role="alert">
          <AlertCircle className="h-3.5 w-3.5 shrink-0" />
          {error}
        </span>
      )}
    </div>
  );
}

export function Card({ className, children }: { className?: string; children: ReactNode }) {
  return (
    <div className={cn("rounded-2xl border border-line bg-surface p-4 shadow-card sm:p-5", className)}>
      {children}
    </div>
  );
}

export function CardTitle({ children, action }: { children: ReactNode; action?: ReactNode }) {
  return (
    <div className="mb-3.5 flex items-center justify-between gap-3">
      <h2 className="min-w-0 text-[15px] font-semibold tracking-tight text-ink">{children}</h2>
      {action && <div className="shrink-0">{action}</div>}
    </div>
  );
}

type Tone = "emerald" | "amber" | "sky" | "rose" | "slate" | "violet" | "brand";

const toneClasses: Record<Tone, string> = {
  emerald: "bg-brand-50 text-brand-800 ring-brand-600/20",
  amber: "bg-warn-soft text-warn-ink ring-warn-line",
  sky: "bg-info-soft text-info-ink ring-info-line",
  rose: "bg-danger-soft text-danger-ink ring-danger-line",
  slate: "bg-sunken text-muted ring-line",
  violet: "bg-violet-soft text-violet-ink ring-violet-line",
  brand: "bg-brand-50 text-brand-700 ring-brand-200/70",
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
        "rounded-2xl border border-dashed border-line-strong bg-surface px-5 text-center",
        compact ? "py-6" : "py-10",
      )}
    >
      <span className="mx-auto mb-3 flex h-11 w-11 items-center justify-center rounded-2xl bg-brand-50 text-brand-700 ring-1 ring-brand-100">
        <Icon className="h-5 w-5" />
      </span>
      <p className="text-[15px] font-semibold text-ink">{title}</p>
      {description && <p className="mx-auto mt-1.5 max-w-sm text-sm leading-6 text-muted">{description}</p>}
      {action && <div className="mt-4 flex justify-center">{action}</div>}
    </div>
  );
}

export function ErrorState({
  title = "数据加载失败",
  description = "请检查网络后重试。",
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
    <div className="mb-5 flex items-start justify-between gap-3 sm:mb-6">
      <div className="flex min-w-0 items-start gap-2">
        {back}
        <div className="min-w-0">
          {eyebrow && (
            <p className="mb-1.5 flex items-center gap-2 text-[10px] font-semibold uppercase tracking-[0.18em] text-muted">
              <span className="h-px w-4 bg-primary/60" aria-hidden="true" />
              {eyebrow}
            </p>
          )}
          <h1 className="text-[24px] font-bold leading-tight tracking-[-0.02em] text-ink sm:text-[28px]">{title}</h1>
          {subtitle && <p className="mt-1.5 max-w-2xl text-sm leading-6 text-muted">{subtitle}</p>}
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
    const firstField = dialogRef.current?.querySelector<HTMLElement>(
      'input:not([disabled]), select:not([disabled]), textarea:not([disabled])',
    );
    (firstField ?? closeRef.current)?.focus();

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
      className="fixed inset-0 z-50 flex items-end justify-center bg-overlay p-0 backdrop-blur-[2px] sm:items-center sm:p-4"
      role="dialog"
      aria-modal="true"
      aria-labelledby={titleId}
      onClick={(event) => {
        if (dismissible && event.target === event.currentTarget) onClose();
      }}
    >
      <div
        ref={dialogRef}
        className="flex max-h-[92dvh] w-full flex-col overflow-hidden rounded-t-[24px] border border-line bg-surface shadow-float sm:max-w-md sm:rounded-2xl"
      >
        <div className="flex shrink-0 items-center justify-between border-b border-line-subtle px-5 py-4">
          <h2 id={titleId} className="text-base font-semibold text-ink">{title}</h2>
          <button
            ref={closeRef}
            type="button"
            onClick={onClose}
            disabled={!dismissible}
            className="-mr-1 flex h-9 w-9 items-center justify-center rounded-lg text-muted transition-colors hover:bg-subtle hover:text-ink disabled:opacity-40"
            aria-label="关闭"
          >
            <X className="h-5 w-5" />
          </button>
        </div>
        <div className="min-h-0 flex-1 overflow-y-auto overscroll-contain px-5 py-4">{children}</div>
        {footer && (
          <div className="flex shrink-0 justify-end gap-2 border-t border-line-subtle bg-subtle/60 px-5 pt-3.5 pb-[calc(0.875rem+env(safe-area-inset-bottom))]">
            {footer}
          </div>
        )}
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
      className={cn(
        "flex items-start gap-2 rounded-xl bg-danger-soft px-3 py-2.5 text-sm leading-5 text-danger-ink ring-1 ring-inset ring-danger-line",
        className,
      )}
    >
      <AlertCircle className="mt-0.5 h-4 w-4 shrink-0" />
      <span>{message}</span>
    </p>
  );
}
