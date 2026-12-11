import { useEffect, type ReactNode } from "react";
import { CalendarClock, Database, ShieldCheck } from "lucide-react";
import { Brand, SheepMark } from "./Brand";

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
      <aside className="relative hidden overflow-hidden bg-brand-900 px-10 py-9 text-white lg:flex lg:flex-col xl:px-16 xl:py-12">
        <div className="soft-grid absolute inset-0 opacity-60" aria-hidden="true" />
        <div className="absolute -right-24 -top-24 h-80 w-80 rounded-full bg-brand-400/15 blur-3xl" aria-hidden="true" />
        <div className="absolute -bottom-32 -left-20 h-96 w-96 rounded-full bg-amber-200/10 blur-3xl" aria-hidden="true" />
        <SheepMark className="absolute -bottom-16 -right-10 h-[360px] w-[360px] rotate-[-8deg] text-white/[0.035]" />

        <div className="relative">
          <Brand light />
        </div>

        <div className="relative my-auto max-w-lg py-14">
          <p className="mb-4 text-[11px] font-semibold tracking-[0.24em] text-brand-200">A QUIETER WAY TO MANAGE YOUR FLOCK</p>
          <h2 className="text-[38px] font-bold leading-[1.3] tracking-tight xl:text-[44px]">
            把每一次产羔，
            <br />
            都照料得井井有条。
          </h2>
          <p className="mt-5 max-w-md text-[15px] leading-7 text-brand-100/70">
            从羊只档案到繁殖日历，把繁琐的牧场记录变成清晰、可靠的日常。
          </p>

          <div className="mt-10 space-y-5">
            {highlights.map(({ icon: Icon, title: itemTitle, description }) => (
              <div key={itemTitle} className="flex items-start gap-3.5">
                <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-white/[0.07] text-brand-100 ring-1 ring-white/10">
                  <Icon className="h-[18px] w-[18px]" />
                </span>
                <div>
                  <p className="text-sm font-medium text-white/90">{itemTitle}</p>
                  <p className="mt-1 text-xs text-brand-100/55">{description}</p>
                </div>
              </div>
            ))}
          </div>
        </div>

        <p className="relative text-[11px] tracking-wide text-brand-100/45">SHEEP MANAGER · 让牧场管理回归简单</p>
      </aside>

      <main className="flex min-h-[100dvh] flex-col px-5 py-7 sm:px-8 sm:py-10 lg:px-12">
        <div className="lg:hidden">
          <Brand />
        </div>
        <div className="flex flex-1 items-center justify-center py-9">
          <div className="w-full max-w-[400px]">
            <div className="mb-7">
              <p className="mb-2 text-[11px] font-semibold tracking-[0.18em] text-brand-600">WELCOME TO YOUR FARM</p>
              <h1 className="text-[28px] font-bold tracking-tight text-stone-900">{title}</h1>
              <p className="mt-2 text-sm leading-6 text-stone-500">{subtitle}</p>
            </div>
            <div className="rounded-[24px] border border-stone-200/80 bg-white p-5 shadow-card sm:p-7">{children}</div>
            <p className="mt-5 text-center text-xs leading-5 text-stone-400">{footer}</p>
          </div>
        </div>
      </main>
    </div>
  );
}
