import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { Archive, Baby, CalendarDays, ChevronRight, Heart, Info, LogOut, Settings, Users } from "lucide-react";
import { useAuth } from "../../lib/auth";
import { Brand, SheepMark } from "../../components/Brand";
import { Button, Card, PageHeader } from "../../components/ui";

const links = [
  { to: "/breeding", label: "配种记录", description: "所有配种、确认与预产期调整", icon: Users },
  { to: "/births", label: "生产记录", description: "生产结果与羔羊明细", icon: Baby },
  { to: "/calendar", label: "繁殖日历", description: "按月份查看预产和生产", icon: CalendarDays },
  { to: "/archive", label: "历史档案", description: "已出售、死亡、淘汰的羊只", icon: Archive },
  { to: "/settings", label: "设置", description: "妊娠天数、提醒天数、时区", icon: Settings },
];

export function MorePage() {
  const { user, signOut } = useAuth();
  const navigate = useNavigate();
  const [loading, setLoading] = useState(false);

  async function logout() {
    if (loading) return;
    setLoading(true);
    try {
      await signOut();
      navigate("/login", { replace: true });
    } catch {
      navigate("/login", { replace: true, state: { notice: "网络连接异常，已清除本地登录状态。请重新登录。" } });
    }
  }

  return (
    <div className="space-y-4">
      <PageHeader eyebrow="MORE & SETTINGS" title="更多" subtitle="牧场管理工具与账号设置" />

      <Card className="relative overflow-hidden bg-brand-800 text-white">
        <div className="soft-grid absolute inset-0 opacity-60" aria-hidden="true" />
        <SheepMark className="absolute -bottom-8 -right-4 h-32 w-32 rotate-[-8deg] text-white/[0.05]" />
        <div className="relative flex items-center gap-3.5">
          <span className="flex h-12 w-12 items-center justify-center rounded-2xl bg-white/10 text-lg font-semibold ring-1 ring-white/15">{(user?.username ?? "管").slice(0, 1)}</span>
          <div className="min-w-0">
            <p className="truncate text-lg font-semibold">{user?.username ?? "管理员"}</p>
            <p className="mt-0.5 text-xs text-brand-100/60">牧场管理员 · 数据私有存储</p>
          </div>
          <Heart className="ml-auto h-5 w-5 text-brand-200/60" />
        </div>
      </Card>

      <Card className="space-y-1 p-2">
        {links.map(({ to, label, description, icon: Icon }) => (
          <Link key={to} to={to} className="group flex items-center gap-3 rounded-xl px-3 py-3 transition hover:bg-stone-50">
            <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-brand-50 text-brand-700 ring-1 ring-inset ring-brand-100 transition group-hover:bg-brand-100"><Icon className="h-[18px] w-[18px]" /></span>
            <div className="min-w-0 flex-1">
              <p className="text-sm font-medium text-stone-900">{label}</p>
              <p className="mt-0.5 text-xs text-stone-500">{description}</p>
            </div>
            <ChevronRight className="h-4 w-4 text-stone-300 transition group-hover:translate-x-0.5 group-hover:text-brand-500" />
          </Link>
        ))}
      </Card>

      <Card className="flex items-center gap-3 bg-white/60">
        <Info className="h-5 w-5 shrink-0 text-stone-400" />
        <div className="flex-1 text-sm text-stone-600">
          <p className="font-medium text-stone-800">牧记 · Sheep Manager V0.1</p>
          <p className="mt-0.5 text-xs">自托管 · SQLite · 照片保存在服务器本地</p>
        </div>
        <Brand compact />
      </Card>

      <Button variant="secondary" className="w-full text-rose-700 hover:border-rose-200 hover:bg-rose-50" loading={loading} onClick={() => void logout()}>
        {!loading && <LogOut className="h-4 w-4" />} 退出登录
      </Button>
    </div>
  );
}
