import { useState } from "react";
import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { ArrowRight, BarChart3, Package, Plus, Receipt, Scale, Wallet } from "lucide-react";
import * as api from "../../lib/api/client";
import { Badge, Card, CardTitle, EmptyState, ErrorState, Input, LinkButton, PageHeader, PageLoading, Select } from "../../components/ui";
import { costKindLabels, formatDate } from "../../lib/format";

export function EconomicsDashboardPage() {
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");
  const [batchId, setBatchId] = useState("");
  const [breed, setBreed] = useState("");

  const { data: batchData } = useQuery({ queryKey: ["economics", "batches"], queryFn: api.listBatches });
  const { data: sheepPage } = useQuery({ queryKey: ["sheep", "economics-options"], queryFn: () => api.listSheep({ limit: 200 }) });

  const filters = { from, to, batch_id: batchId, breed };
  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ["economics", "dashboard", filters],
    queryFn: () => api.economicsDashboard(filters),
  });

  const breeds = Array.from(new Set((sheepPage?.items ?? []).map((item) => item.breed ?? "").filter(Boolean))).sort();
  const hasFilters = Boolean(from || to || batchId || breed);

  if (isLoading) return <PageLoading label="正在核算经营数据" />;
  if (isError || !data) {
    return <ErrorState title="经济仪表盘加载失败" description={error instanceof Error ? error.message : "请稍后重试"} onRetry={() => void refetch()} />;
  }
  const { summary, current_assets: assets, monthly, cost_breakdown: breakdown, batches } = data;
  const chartMax = Math.max(1, ...monthly.map((row) => Math.max(Math.abs(Number(row.revenue)), Math.abs(Number(row.cost)))));

  return (
    <div className="space-y-4">
      <PageHeader
        eyebrow="FARM ECONOMICS"
        title="经济统计"
        subtitle="成本、收入与生物资产分析"
        action={<LinkButton to="/economics/transactions/new?type=expense" size="sm"><Plus className="h-4 w-4" /> 记账</LinkButton>}
      />

      <Card className="space-y-3">
        <div className="flex items-center gap-2">
          <BarChart3 className="h-4 w-4 text-brand-600" />
          <h2 className="text-sm font-semibold text-ink">筛选条件</h2>
        </div>
        <div className="grid grid-cols-2 gap-2 sm:grid-cols-3">
          <Input type="date" value={from} onChange={(event) => setFrom(event.target.value)} aria-label="开始日期" />
          <Input type="date" value={to} onChange={(event) => setTo(event.target.value)} aria-label="结束日期" />
          <Select value={batchId} onChange={(event) => setBatchId(event.target.value)} aria-label="养殖批次">
            <option value="">全部批次</option>
            {(batchData?.items ?? []).map((item) => <option key={item.id} value={item.id}>{item.code} · {item.name}</option>)}
          </Select>
          <Select value={breed} onChange={(event) => setBreed(event.target.value)} aria-label="品种">
            <option value="">全部品种</option>
            {breeds.map((item) => <option key={item} value={item}>{item}</option>)}
          </Select>
          {hasFilters && (
            <button type="button" className="h-11 rounded-xl text-sm font-medium text-brand-700 hover:bg-brand-50" onClick={() => { setFrom(""); setTo(""); setBatchId(""); setBreed(""); }}>
              清空筛选
            </button>
          )}
        </div>
        <p className="text-xs text-muted">口径：已入账、未作废记录；冲销自动抵减；估值变动不计入收入。</p>
      </Card>

      <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <MetricCard label="总收入" value={summary.total_revenue} tone="brand" icon={Wallet} />
        <MetricCard label="总成本" value={summary.total_cost} tone="stone" icon={Receipt} />
        <MetricCard label="毛利润" value={summary.gross_profit} hint={`毛利率 ${summary.gross_margin}%`} tone="sky" icon={BarChart3} />
        <MetricCard label="净利润" value={summary.net_profit} hint={`净利率 ${summary.net_margin}%`} tone={Number(summary.net_profit) >= 0 ? "brand" : "rose"} icon={Scale} />
      </div>

      <Card>
        <CardTitle>关键经营指标</CardTitle>
        <div className="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-4">
          <MiniStat label="单只羊平均成本" value={`${summary.cost_per_sheep} 元`} />
          <MiniStat label="单只羊平均收益" value={`${summary.revenue_per_sheep} 元`} />
          <MiniStat label="每斤增重成本" value={summary.cost_per_jin_gain ? `${summary.cost_per_jin_gain} 元/斤` : "暂无体重数据"} />
          <MiniStat label="每斤销售收入" value={summary.revenue_per_jin ? `${summary.revenue_per_jin} 元/斤` : "暂无斤重销售数据"} />
          <MiniStat label="饲料成本占比" value={`${summary.feed_cost_ratio}%`} />
          <MiniStat label="直接成本" value={`${summary.direct_cost} 元`} />
          <MiniStat label="间接成本" value={`${summary.indirect_cost} 元`} />
          <MiniStat label="现金流入 / 流出" value={`${summary.cash_inflow} / ${summary.cash_outflow} 元`} />
        </div>
        <p className="mt-3 text-xs leading-5 text-muted">
          核算羊只 {summary.total_sheep} 只，其中在养 {summary.active_sheep} 只
          {summary.total_gain_jin ? ` · 已记录增重 ${summary.total_gain_jin} 斤` : ""}。
        </p>
      </Card>

      <Card className="border-brand-200 bg-brand-50/40">
        <CardTitle>当前存栏资产估值</CardTitle>
        <div className="grid grid-cols-3 gap-2">
          <MiniStat label="在养存栏" value={`${assets.active_sheep} 只`} />
          <MiniStat label="资产账面价值" value={`${assets.book_value} 元`} />
          <MiniStat label="预计销售价值" value={`${assets.estimated_sale_value} 元`} />
        </div>
      </Card>

      <Card>
        <CardTitle action={<span className="text-[11px] text-faint">{monthly.length} 个月</span>}>月度收入、支出与利润趋势</CardTitle>
        {monthly.length === 0 ? (
          <EmptyState compact icon={BarChart3} title="暂无月度数据" />
        ) : (
          <div className="space-y-4">
            <div className="overflow-x-auto">
              <div
                role="img"
                aria-label={`月度收支柱状图，共 ${monthly.length} 个月，完整数据见下方表格`}
                className="flex min-w-[360px] items-end gap-3 border-b border-line pb-1"
              >
                {monthly.map((item) => {
                  const revHeight = Math.max(2, Math.round((Math.max(0, Number(item.revenue)) / chartMax) * 120));
                  const costHeight = Math.max(2, Math.round((Math.max(0, Number(item.cost)) / chartMax) * 120));
                  return (
                    <div key={item.month} className="flex min-w-12 flex-1 flex-col items-center gap-1">
                      <div className="flex h-32 items-end gap-1.5">
                        <div className="w-4 rounded-t-md bg-brand-600" style={{ height: revHeight }} title={`${item.month} 收入 ${item.revenue}`} />
                        <div className="w-4 rounded-t-md bg-warn-solid" style={{ height: costHeight }} title={`${item.month} 成本 ${item.cost}`} />
                      </div>
                      <span className="text-[10px] tabular-nums text-muted">{Number(item.month.slice(5))}月</span>
                    </div>
                  );
                })}
              </div>
            </div>
            <div className="flex items-center gap-4 text-xs text-muted">
              <span className="flex items-center gap-1.5"><span className="h-2.5 w-2.5 rounded-sm bg-brand-600" /> 收入</span>
              <span className="flex items-center gap-1.5"><span className="h-2.5 w-2.5 rounded-sm bg-warn-solid" /> 成本</span>
            </div>
            <div className="overflow-x-auto">
              <table className="w-full min-w-[560px] text-left text-xs">
                <thead className="text-muted">
                  <tr>
                    <th className="py-2 pr-2 font-medium">月份</th>
                    <th className="py-2 pr-2 font-medium">收入</th>
                    <th className="py-2 pr-2 font-medium">成本</th>
                    <th className="py-2 pr-2 font-medium">利润</th>
                    <th className="py-2 pr-2 font-medium">净利率</th>
                    <th className="py-2 pr-2 font-medium">单只成本</th>
                    <th className="py-2 pr-2 font-medium">销售均价</th>
                    <th className="py-2 pr-2 font-medium">每斤收入</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-line-subtle tabular-nums text-ink-soft">
                  {monthly.map((item) => (
                    <tr key={item.month}>
                      <td className="py-2 pr-2 font-medium text-ink">{item.month}</td>
                      <td className="py-2 pr-2">{item.revenue}</td>
                      <td className="py-2 pr-2">{item.cost}</td>
                      <td className={`py-2 pr-2 font-medium ${item.profit.startsWith("-") ? "text-danger-ink" : "text-brand-700"}`}>{item.profit}</td>
                      <td className="py-2 pr-2">{item.net_margin}%</td>
                      <td className="py-2 pr-2">{item.avg_cost_per_sheep}</td>
                      <td className="py-2 pr-2">{item.avg_sale_price ?? "—"}</td>
                      <td className="py-2 pr-2">{item.revenue_per_jin ?? "—"}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        )}
      </Card>

      <Card>
        <CardTitle>成本分类占比</CardTitle>
        {breakdown.length === 0 ? (
          <EmptyState compact icon={Receipt} title="暂无成本数据" action={<LinkButton to="/economics/transactions/new?type=expense" size="sm">记一笔支出</LinkButton>} />
        ) : (
          <ul className="space-y-3">
            {breakdown.map((item) => (
              <li key={item.category_id}>
                <div className="flex items-center justify-between gap-2 text-sm">
                  <span className="truncate font-medium text-ink">{item.name} <span className="text-xs font-normal text-faint">{costKindLabels[item.kind]}</span></span>
                  <span className="shrink-0 tabular-nums text-ink-soft">{item.amount} 元 · {item.percent}%</span>
                </div>
                <div
                  className="mt-1 h-2 overflow-hidden rounded-full bg-sunken"
                  role="progressbar"
                  aria-label={`${item.name} 成本占比`}
                  aria-valuemin={0}
                  aria-valuemax={100}
                  aria-valuenow={Number(item.percent)}
                >
                  <div className="h-full rounded-full bg-brand-500" style={{ width: `${Math.min(100, Math.max(0, Number(item.percent)))}%` }} />
                </div>
              </li>
            ))}
          </ul>
        )}
      </Card>

      <Card>
        <CardTitle action={<Link to="/economics/batches" className="flex items-center gap-1 text-xs font-medium text-brand-700 hover:underline">管理批次 <ArrowRight className="h-3.5 w-3.5" /></Link>}>养殖批次利润对比</CardTitle>
        {batches.length === 0 ? (
          <EmptyState compact icon={Package} title="还没有养殖批次" action={<LinkButton to="/economics/batches" size="sm" variant="secondary">创建批次</LinkButton>} />
        ) : (
          <div className="space-y-3">
            {batches.map((item) => (
              <div key={item.batch_id} className="rounded-xl border border-line/80 p-3">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="min-w-0">
                    <p className="truncate text-sm font-semibold text-ink">{item.code} · {item.name}</p>
                    <p className="text-xs text-muted">开始 {formatDate(item.start_date)}{item.end_date ? ` · 结束 ${formatDate(item.end_date)}` : ""} · {item.sheep_count} 只</p>
                  </div>
                  <Badge tone={item.status === "active" ? "emerald" : "slate"}>{item.status === "active" ? "进行中" : "已结束"}</Badge>
                </div>
                <div className="mt-3 grid grid-cols-2 gap-2 text-xs sm:grid-cols-4">
                  <MiniStat label="收入" value={`${item.revenue} 元`} />
                  <MiniStat label="成本" value={`${item.cost} 元`} />
                  <MiniStat label="利润" value={`${item.profit} 元`} />
                  <MiniStat label="ROI" value={`${item.roi}%`} />
                </div>
                <div className="mt-2 flex flex-wrap gap-3 text-xs font-medium">
                  <Link to={`/economics/transactions?batch_id=${item.batch_id}`} className="text-brand-700 hover:underline">收支明细</Link>
                  <Link to={`/economics/transactions/new?type=expense&batch_id=${item.batch_id}`} className="text-ink-soft hover:underline">记支出</Link>
                  <Link to={`/economics/transactions/new?type=revenue&batch_id=${item.batch_id}`} className="text-ink-soft hover:underline">记收入</Link>
                </div>
              </div>
            ))}
          </div>
        )}
      </Card>

    </div>
  );
}

function MetricCard({ label, value, hint, tone, icon: Icon }: { label: string; value: string; hint?: string; tone: "brand" | "stone" | "sky" | "rose"; icon: typeof Wallet }) {
  const tones = {
    brand: "bg-brand-50 text-brand-700 ring-brand-100",
    stone: "bg-sunken text-ink-soft ring-line",
    sky: "bg-info-soft text-info-ink ring-info-line",
    rose: "bg-danger-soft text-danger-ink ring-danger-line",
  }[tone];
  return (
    <Card className="flex flex-col">
      <div className="flex items-start justify-between gap-2">
        <p className="text-xs leading-5 text-muted">{label}</p>
        <span className={`flex h-8 w-8 shrink-0 items-center justify-center rounded-xl ring-1 ring-inset ${tones}`}><Icon className="h-4 w-4" /></span>
      </div>
      <p className="mt-1 text-[22px] font-bold leading-tight tabular-nums text-ink">{value}</p>
      <p className="mt-0.5 text-[11px] text-faint">元</p>
      {hint && <p className="mt-1 text-[11px] text-muted">{hint}</p>}
    </Card>
  );
}

function MiniStat({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-xl bg-subtle/80 px-3 py-2.5">
      <p className="text-[11px] text-muted">{label}</p>
      <p className="mt-1 text-sm font-semibold tabular-nums text-ink">{value}</p>
    </div>
  );
}
