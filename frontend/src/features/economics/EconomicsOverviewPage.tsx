import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { ArrowRight, BarChart3, Package, Plus, Receipt, Tag, Wallet } from "lucide-react";
import * as api from "../../lib/api/client";
import { Card, CardTitle, EmptyState, ErrorState, LinkButton, PageHeader, PageLoading } from "../../components/ui";
import { formatDate, todayString, transactionTypeLabels } from "../../lib/format";

export function EconomicsOverviewPage() {
  const year = todayString().slice(0, 4);
  const dashboard = useQuery({
    queryKey: ["economics", "overview", year],
    queryFn: () => api.economicsDashboard({ from: `${year}-01-01`, to: `${year}-12-31` }),
  });
  const recent = useQuery({
    queryKey: ["economics", "transactions", "recent"],
    queryFn: () => api.listTransactions({ limit: 5, offset: 0 }),
  });

  if (dashboard.isLoading) return <PageLoading label="正在整理经济概览" />;
  if (dashboard.isError || !dashboard.data) {
    return (
      <ErrorState
        title="经济概览加载失败"
        description={dashboard.error instanceof Error ? dashboard.error.message : "请稍后重试"}
        onRetry={() => void dashboard.refetch()}
      />
    );
  }

  const { summary, current_assets: assets, batches } = dashboard.data;
  const profitNegative = summary.net_profit.startsWith("-");
  const activeBatches = batches.filter((batch) => batch.status === "active").length;
  const transactions = recent.data?.items ?? [];
  const transactionTotal = recent.data?.total ?? 0;

  const shortcuts = [
    { to: "/economics/transactions", label: "收支台账", hint: `${transactionTotal} 笔记录`, icon: Receipt },
    { to: "/economics/valuations", label: "资产估值", hint: `在养 ${assets.active_sheep} 只`, icon: Wallet },
    { to: "/economics/batches", label: "批次核算", hint: activeBatches > 0 ? `${activeBatches} 个进行中` : "投入产出与 ROI", icon: Package },
    { to: "/economics/settings", label: "分类与期间", hint: "分类管理与月度关账", icon: Tag },
  ];

  return (
    <div className="space-y-4">
      <PageHeader
        eyebrow="ECONOMICS OVERVIEW"
        title="经济概览"
        subtitle={`快速了解 ${year} 年经营情况，直接进入常用功能`}
        action={
          <LinkButton to="/economics/statistics" size="sm" variant="secondary">
            <BarChart3 className="h-4 w-4" /> 详细统计
          </LinkButton>
        }
      />

      <Card className="border-brand-200/80 bg-brand-50/40">
        <div className="flex items-start justify-between gap-3">
          <div className="min-w-0">
            <p className="text-xs font-medium text-stone-500">{year} 年净利润</p>
            <p className={`mt-1 text-[30px] font-bold leading-none tabular-nums ${profitNegative ? "text-rose-700" : "text-brand-700"}`}>
              {summary.net_profit}
              <span className="ml-1 text-base font-semibold text-stone-500">元</span>
            </p>
            <p className="mt-2 text-xs text-stone-500">净利率 {summary.net_margin}% · {year} 年已入账记录口径</p>
          </div>
        </div>
        <div className="mt-4 grid grid-cols-2 gap-2">
          <div className="rounded-xl bg-white/85 px-3 py-2.5 ring-1 ring-stone-100">
            <p className="text-[11px] text-stone-500">{year} 年总收入</p>
            <p className="mt-1 text-base font-semibold tabular-nums text-stone-900">{summary.total_revenue} 元</p>
          </div>
          <div className="rounded-xl bg-white/85 px-3 py-2.5 ring-1 ring-stone-100">
            <p className="text-[11px] text-stone-500">{year} 年总成本</p>
            <p className="mt-1 text-base font-semibold tabular-nums text-stone-900">{summary.total_cost} 元</p>
          </div>
        </div>
      </Card>

      <div className="grid grid-cols-2 gap-2">
        <LinkButton to="/economics/transactions/new?type=expense" variant="secondary" className="w-full">
          <Plus className="h-4 w-4" /> 记支出
        </LinkButton>
        <LinkButton to="/economics/transactions/new?type=revenue" variant="secondary" className="w-full">
          <Plus className="h-4 w-4" /> 记收入
        </LinkButton>
      </div>

      <div className="grid grid-cols-2 gap-2.5">
        {shortcuts.map(({ to, label, hint, icon: Icon }) => (
          <Link
            key={to}
            to={to}
            className="group flex items-center gap-3 rounded-2xl border border-stone-200/85 bg-white px-3 py-3 shadow-card transition-all hover:-translate-y-0.5 hover:border-brand-200 hover:shadow-float"
          >
            <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-brand-50 text-brand-700 ring-1 ring-inset ring-brand-100 transition group-hover:bg-brand-100">
              <Icon className="h-4 w-4" />
            </span>
            <span className="min-w-0">
              <span className="block truncate text-sm font-semibold text-stone-800">{label}</span>
              <span className="mt-0.5 block truncate text-[11px] text-stone-500">{hint}</span>
            </span>
          </Link>
        ))}
      </div>

      <Card>
        <CardTitle action={<Link to="/economics/valuations" className="flex items-center gap-1 text-xs font-medium text-brand-700 hover:underline">查看估值 <ArrowRight className="h-3.5 w-3.5" /></Link>}>
          当前存栏资产
        </CardTitle>
        <div className="grid grid-cols-3 gap-2">
          <div className="rounded-xl bg-stone-50/80 px-3 py-2.5">
            <p className="text-[11px] text-stone-500">在养存栏</p>
            <p className="mt-1 text-sm font-semibold tabular-nums text-stone-800">{assets.active_sheep} 只</p>
          </div>
          <div className="rounded-xl bg-stone-50/80 px-3 py-2.5">
            <p className="text-[11px] text-stone-500">账面价值</p>
            <p className="mt-1 text-sm font-semibold tabular-nums text-stone-800">{assets.book_value} 元</p>
          </div>
          <div className="rounded-xl bg-stone-50/80 px-3 py-2.5">
            <p className="text-[11px] text-stone-500">预计销售</p>
            <p className="mt-1 text-sm font-semibold tabular-nums text-stone-800">{assets.estimated_sale_value} 元</p>
          </div>
        </div>
      </Card>

      <Card>
        <CardTitle action={<Link to="/economics/transactions" className="flex items-center gap-1 text-xs font-medium text-brand-700 hover:underline">全部台账 <ArrowRight className="h-3.5 w-3.5" /></Link>}>
          最近收支
        </CardTitle>
        {recent.isLoading ? (
          <p className="py-3 text-sm text-stone-500">正在加载最近收支…</p>
        ) : recent.isError ? (
          <p className="py-3 text-sm text-stone-500">最近收支加载失败，请稍后重试。</p>
        ) : transactions.length === 0 ? (
          <EmptyState
            compact
            icon={Receipt}
            title="还没有收支记录"
            description="记录第一笔收入或支出后，这里会显示最近动态。"
            action={<LinkButton to="/economics/transactions/new?type=expense" size="sm">记第一笔支出</LinkButton>}
          />
        ) : (
          <ul className="divide-y divide-stone-100">
            {transactions.map((item) => {
              const category = item.cost_category ?? item.revenue_category;
              const isRevenue = item.type === "revenue";
              return (
                <li key={item.id}>
                  <Link to={`/economics/transactions/${item.id}/edit`} className="flex items-center gap-3 py-3 first:pt-0 last:pb-0">
                    <span className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-xl ring-1 ring-inset ${isRevenue ? "bg-brand-50 text-brand-700 ring-brand-100" : "bg-amber-50 text-amber-700 ring-amber-100"}`}>
                      <Receipt className="h-4 w-4" />
                    </span>
                    <span className="min-w-0 flex-1">
                      <span className="block truncate text-sm font-medium text-stone-900">{item.description || category?.name || "未填写摘要"}</span>
                      <span className="mt-0.5 block truncate text-[11px] text-stone-500">
                        {formatDate(item.transaction_date)} · {category?.name ?? transactionTypeLabels[item.type]}
                      </span>
                    </span>
                    <span className={`shrink-0 text-sm font-semibold tabular-nums ${isRevenue ? "text-brand-700" : "text-stone-900"}`}>
                      {item.amount} 元
                    </span>
                  </Link>
                </li>
              );
            })}
          </ul>
        )}
      </Card>
    </div>
  );
}
