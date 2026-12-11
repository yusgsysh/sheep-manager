import { Link, useNavigate } from "react-router-dom";
import { Baby, CalendarDays, ChevronRight, LogOut, Settings, Sheet, Archive, Users } from "lucide-react";
import { useAuth } from "../../lib/auth";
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

  async function logout() {
    await signOut();
    navigate("/login", { replace: true });
  }

  return (
    <div className="space-y-4">
      <PageHeader title="更多" subtitle={user ? `当前账号：${user.username}` : undefined} />

      <Card className="space-y-1 p-2">
        {links.map(({ to, label, description, icon: Icon }) => (
          <Link key={to} to={to} className="flex items-center gap-3 rounded-xl px-3 py-3 hover:bg-slate-50">
            <span className="flex h-9 w-9 items-center justify-center rounded-lg bg-emerald-50 text-emerald-700">
              <Icon className="h-5 w-5" />
            </span>
            <div className="min-w-0 flex-1">
              <p className="text-sm font-medium text-slate-900">{label}</p>
              <p className="text-xs text-slate-500">{description}</p>
            </div>
            <ChevronRight className="h-4 w-4 text-slate-300" />
          </Link>
        ))}
      </Card>

      <Card className="flex items-center gap-3">
        <Sheet className="h-5 w-5 text-slate-400" />
        <div className="flex-1 text-sm text-slate-600">
          <p className="font-medium text-slate-800">Sheep Manager V0.1</p>
          <p className="text-xs">自托管 · SQLite · 照片保存在服务器本地</p>
        </div>
      </Card>

      <Button variant="secondary" className="w-full" onClick={logout}>
        <LogOut className="h-4 w-4" /> 退出登录
      </Button>
    </div>
  );
}
