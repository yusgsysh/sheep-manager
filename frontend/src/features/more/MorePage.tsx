import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { Archive, Baby, BarChart3, CalendarDays, ChevronRight, LogOut, Package, Receipt, Settings, Tag, Users, Wallet } from "lucide-react";
import type { AppMode } from "../../components/AppSwitcher";
import { useAuth } from "../../lib/auth";
import { Button, Card, PageHeader } from "../../components/ui";

const breedingLinks = [
  { to: "/breeding", label: "配种记录", description: "所有配种、确认与预产期调整", icon: Users },
  { to: "/births", label: "生产记录", description: "生产结果与羔羊明细", icon: Baby },
  { to: "/calendar", label: "繁殖日历", description: "按月份查看预产和生产", icon: CalendarDays },
  { to: "/archive", label: "历史档案", description: "已出售、死亡、淘汰的羊只", icon: Archive },
  { to: "/settings", label: "设置", description: "妊娠天数、提醒天数、时区", icon: Settings },
];

const economicsLinks = [
  { to: "/economics/statistics", label: "经济统计", description: "详细指标、月度趋势与成本构成分析", icon: BarChart3 },
  { to: "/economics/transactions", label: "收支台账", description: "成本收入记录、分摊、冲销与 CSV 导入导出", icon: Receipt },
  { to: "/economics/valuations", label: "资产估值", description: "羊只账面价值、预计销售价值与核销", icon: Wallet },
  { to: "/economics/batches", label: "批次核算", description: "养殖批次投入产出与 ROI 对比", icon: Package },
  { to: "/economics/settings", label: "分类与核算期间", description: "自定义收支分类与月度关账", icon: Tag },
  { to: "/settings", label: "设置", description: "提醒天数、时区与登录设备", icon: Settings },
];

export function MorePage({ app = "breeding" }: { app?: AppMode }) {
  const { signOut } = useAuth();
  const navigate = useNavigate();
  const [loading, setLoading] = useState(false);
  const links = app === "economics" ? economicsLinks : breedingLinks;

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
      <PageHeader
        eyebrow={app === "economics" ? "ECONOMICS & SETTINGS" : "MORE & SETTINGS"}
        title="更多"
        subtitle={app === "economics" ? "经济统计工具与账号设置" : "牧场管理工具与账号设置"}
      />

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

      <Button variant="secondary" className="w-full" loading={loading} onClick={() => void logout()}>
        {!loading && <LogOut className="h-4 w-4" />} 退出登录
      </Button>
    </div>
  );
}
