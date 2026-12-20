import { useEffect, type ReactNode } from "react";
import { CalendarClock, Database, ShieldCheck } from "lucide-react";
import { Brand, SheepMark } from "./Brand";
import { ThemeToggle } from "./ThemeToggle";

const highlights = [
  { icon: CalendarClock, title: "预产提醒，不错过关键日子", description: "配种、预产与生产记录自动串联" },
  { icon: ShieldCheck, title: "羊群档案，随时可查", description: "照片、状态与历史记录集中管理" },
  { icon: Database, title: "数据掌握在自己手里", description: "自托管部署，私有数据本地保存" },
];

export function AuthShell({
  title,
  subtitle,
  children,
  footer,
}: {
  title: string;
  subtitle: string;
  children: ReactNode;
  footer: string;
}) {
  useEffect(() => {
    document.title = `${title} · 牧记`;
  }, [title]);

  return (
    <div className="grid min-h-[100dvh] bg-canvas lg:grid-cols-[1.02fr_1fr]">
      <aside className="relative hidden overflow-hidden bg-hero px-10 py-9 text-white lg:flex lg:flex-col xl:px-16 xl:py-12">
        <div className="soft-grid absolute inset-0 opacity-70" aria-hidden="true" />
        <SheepMark className="absolute -bottom-16 -right-10 h-[360px] w-[360px] rotate-[-8deg] text-white/[0.04]" />

        <div className="relative">
          <Brand light />
        </div>

        <div className="relative my-auto max-w-lg py-14">
          <p className="mb-4 flex items-center gap-2.5 text-[11px] font-semibold tracking-[0.24em] text-white/55">
            <span className="h-px w-5 bg-white/35" aria-hidden="true" />
            A QUIETER WAY TO MANAGE YOUR FLOCK
          </p>
          <h2 className="text-[38px] font-bold leading-[1.3] tracking-tight xl:text-[44px]">
            把每一次产羔，
            <br />
            都照料得井井有条。
          </h2>
          <p className="mt-5 max-w-md text-[15px] leading-7 text-white/65">
            从羊只档案到繁殖日历，把繁琐的牧场记录变成清晰、可靠的日常。
          </p>

          <div className="mt-10 space-y-5">
            {highlights.map(({ icon: Icon, title: itemTitle, description }) => (
              <div key={itemTitle} className="flex items-start gap-3.5">
                <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-white/[0.07] text-white/85 ring-1 ring-white/10">
                  <Icon className="h-[18px] w-[18px]" />
                </span>
                <div>
                  <p className="text-sm font-medium text-white/90">{itemTitle}</p>
                  <p className="mt-1 text-xs text-white/50">{description}</p>
                </div>
              </div>
            ))}
          </div>
        </div>

        <p className="relative text-[11px] tracking-wide text-white/40">SHEEP MANAGER · 让牧场管理回归简单</p>
      </aside>

      <main className="flex min-h-[100dvh] flex-col px-5 py-6 sm:px-8 sm:py-10 lg:px-12">
        <div className="flex items-center justify-between gap-3">
          <div className="lg:hidden">
            <Brand />
          </div>
          <div className="ml-auto">
            <ThemeToggle />
          </div>
        </div>
        <div className="flex flex-1 items-center justify-center py-8 sm:py-9">
          <div className="w-full max-w-[400px]">
            <div className="mb-7">
              <p className="mb-2 flex items-center gap-2 text-[11px] font-semibold tracking-[0.18em] text-muted">
                <span className="h-px w-4 bg-primary/60" aria-hidden="true" />
                {title === "初始化你的牧场" ? "SET UP YOUR FARM" : "WELCOME TO YOUR FARM"}
              </p>
              <h1 className="text-[28px] font-bold tracking-tight text-ink">{title}</h1>
              <p className="mt-2 text-sm leading-6 text-muted">{subtitle}</p>
            </div>
            <div className="rounded-[20px] border border-line bg-surface p-5 shadow-card sm:p-7">{children}</div>
            <p className="mt-5 text-center text-xs leading-5 text-faint">{footer}</p>
          </div>
        </div>
      </main>
    </div>
  );
}
