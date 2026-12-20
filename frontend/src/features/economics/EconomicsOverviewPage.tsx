import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { ArrowRight, BarChart3, Package, Plus, Receipt, Tag } from "lucide-react";
import * as api from "../../lib/api/client";
import { Button, Card, CardTitle, EmptyState, ErrorState, LinkButton, PageHeader, PageLoading, Skeleton } from "../../components/ui";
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

  const shortcuts = [
    { to: "/economics/batches", label: "批次核算", hint: activeBatches > 0 ? `${activeBatches} 个进行中` : "投入产出与 ROI", icon: Package },
    { to: "/economics/settings", label: "分类与期间", hint: "分类与月度关账", icon: Tag },
  ];

  return (
    <div className="space-y-5">
      <PageHeader
        eyebrow="ECONOMICS OVERVIEW"
        title="经济概览"
        action={
          <LinkButton to="/economics/statistics" size="sm" variant="secondary">
            <BarChart3 className="h-4 w-4" /> 详细统计
          </LinkButton>
        }
      />

      <Card className="border-brand-200/70 bg-brand-50/40">
        <div className="flex items-start justify-between gap-3">
          <div className="min-w-0">
            <p className="text-xs font-medium text-muted">{year} 年净利润</p>
            <p className={`mt-1 text-[30px] font-bold leading-none tabular-nums ${profitNegative ? "text-danger-ink" : "text-brand-700"}`}>
              {summary.net_profit}
              <span className="ml-1 text-base font-semibold text-muted">元</span>
            </p>
            <p className="mt-2 text-xs text-muted">净利率 {summary.net_margin}%</p>
          </div>
        </div>
        <div className="mt-4 grid grid-cols-2 gap-3">
          <div className="rounded-xl bg-surface/85 px-3 py-2.5 ring-1 ring-line-subtle">
            <p className="text-[11px] text-muted">{year} 年总收入</p>
            <p className="mt-1 text-base font-semibold tabular-nums text-ink">{summary.total_revenue} 元</p>
          </div>
          <div className="rounded-xl bg-surface/85 px-3 py-2.5 ring-1 ring-line-subtle">
            <p className="text-[11px] text-muted">{year} 年总成本</p>
            <p className="mt-1 text-base font-semibold tabular-nums text-ink">{summary.total_cost} 元</p>
          </div>
        </div>
      </Card>

      <div className="grid grid-cols-2 gap-3">
        <LinkButton to="/economics/transactions/new?type=expense" className="w-full">
          <Plus className="h-4 w-4" /> 记支出
        </LinkButton>
        <LinkButton to="/economics/transactions/new?type=revenue" variant="secondary" className="w-full">
          <Plus className="h-4 w-4" /> 记收入
        </LinkButton>
      </div>

      <div className="grid grid-cols-2 gap-3">
        {shortcuts.map(({ to, label, hint, icon: Icon }) => (
          <Link
            key={to}
            to={to}
            className="group flex flex-col gap-3 rounded-2xl border border-line bg-surface p-3.5 shadow-card transition-colors hover:border-line-strong hover:shadow-float sm:flex-row sm:items-center"
          >
            <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-brand-50 text-brand-700 ring-1 ring-inset ring-brand-100 transition group-hover:bg-brand-100 sm:h-9 sm:w-9">
              <Icon className="h-4 w-4" />
            </span>
            <span className="min-w-0 flex-1">
              <span className="block text-sm font-semibold leading-5 text-ink">{label}</span>
              <span className="mt-1 block text-[11px] leading-4 text-muted">{hint}</span>
            </span>
          </Link>
        ))}
      </div>

      <Card>
        <CardTitle action={<Link to="/economics/valuations" className="flex items-center gap-1 text-xs font-medium text-brand-700 hover:underline">查看估值 <ArrowRight className="h-3.5 w-3.5" /></Link>}>
          当前存栏资产
        </CardTitle>
        <div className="grid grid-cols-3 gap-2.5">
          <div className="rounded-xl bg-subtle/80 px-3 py-3">
            <p className="text-[11px] text-muted">在养存栏</p>
            <p className="mt-1.5 text-sm font-semibold tabular-nums text-ink">{assets.active_sheep} 只</p>
          </div>
          <div className="rounded-xl bg-subtle/80 px-3 py-3">
            <p className="text-[11px] text-muted">账面价值</p>
            <p className="mt-1.5 text-sm font-semibold tabular-nums text-ink">{assets.book_value} 元</p>
          </div>
          <div className="rounded-xl bg-subtle/80 px-3 py-3">
            <p className="text-[11px] text-muted">预计销售</p>
            <p className="mt-1.5 text-sm font-semibold tabular-nums text-ink">{assets.estimated_sale_value} 元</p>
          </div>
        </div>
      </Card>

      <Card>
        <CardTitle action={<Link to="/economics/transactions" className="flex items-center gap-1 text-xs font-medium text-brand-700 hover:underline">全部台账 <ArrowRight className="h-3.5 w-3.5" /></Link>}>
          最近收支
        </CardTitle>
        {recent.isLoading ? (
          <div className="space-y-3" role="status" aria-label="正在加载最近收支">
            {Array.from({ length: 3 }, (_, index) => <Skeleton key={index} className="h-14 w-full" />)}
          </div>
        ) : recent.isError ? (
          <div className="flex flex-wrap items-center justify-between gap-2 rounded-xl bg-subtle px-3.5 py-3">
            <p className="text-sm text-muted">最近收支加载失败。</p>
            <Button variant="secondary" size="sm" onClick={() => void recent.refetch()}>重试</Button>
          </div>
        ) : transactions.length === 0 ? (
          <EmptyState
            compact
            icon={Receipt}
            title="还没有收支记录"
            action={<LinkButton to="/economics/transactions/new?type=expense" size="sm">记第一笔支出</LinkButton>}
          />
        ) : (
          <ul className="divide-y divide-line-subtle">
            {transactions.map((item) => {
              const category = item.cost_category ?? item.revenue_category;
              const isRevenue = item.type === "revenue";
              return (
                <li key={item.id} className="py-3.5 first:pt-0 last:pb-0">
                  <Link to={`/economics/transactions/${item.id}/edit`} className="-mx-2 flex items-start gap-3.5 rounded-xl px-2 py-1 transition-colors hover:bg-subtle/70">
                    <span className={`flex h-10 w-10 shrink-0 items-center justify-center rounded-xl ring-1 ring-inset ${isRevenue ? "bg-brand-50 text-brand-700 ring-brand-100" : "bg-warn-soft text-warn-ink ring-warn-soft-strong"}`}>
                      <Receipt className="h-4 w-4" />
                    </span>
                    <span className="min-w-0 flex-1">
                      <span className="flex items-start justify-between gap-2">
                        <span className="line-clamp-2 min-w-0 text-sm font-medium leading-5 text-ink">
                          {item.description || category?.name || "未填写摘要"}
                        </span>
                        <span className={`shrink-0 whitespace-nowrap text-sm font-semibold leading-5 tabular-nums ${isRevenue ? "text-brand-700" : "text-ink"}`}>
                          {item.amount} 元
                        </span>
                      </span>
                      <span className="mt-1 block text-xs leading-5 text-muted">
                        {formatDate(item.transaction_date)} · {category?.name ?? transactionTypeLabels[item.type]}
                      </span>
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
