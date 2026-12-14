import { useState } from "react";
import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { ArrowRight, BarChart3, CalendarClock, Layers, Package, Plus, Receipt, Scale, Tag, Wallet } from "lucide-react";
import * as api from "../../lib/api/client";
import { Badge, Card, CardTitle, EmptyState, ErrorState, Input, LinkButton, PageHeader, PageLoading, Select } from "../../components/ui";
import { costKindLabels, formatDate } from "../../lib/format";

export function EconomicsDashboardPage() {
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");
  const [flockId, setFlockId] = useState("");
  const [batchId, setBatchId] = useState("");
  const [breed, setBreed] = useState("");

  const { data: flockData } = useQuery({ queryKey: ["economics", "flocks"], queryFn: api.listFlocks });
  const { data: batchData } = useQuery({ queryKey: ["economics", "batches"], queryFn: api.listBatches });
  const { data: sheepPage } = useQuery({ queryKey: ["sheep", "economics-options"], queryFn: () => api.listSheep({ limit: 200 }) });

  const filters = { from, to, flock_id: flockId, batch_id: batchId, breed };
  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ["economics", "dashboard", filters],
    queryFn: () => api.economicsDashboard(filters),
  });

  const breeds = Array.from(new Set((sheepPage?.items ?? []).map((item) => item.breed ?? "").filter(Boolean))).sort();
  const hasFilters = Boolean(from || to || flockId || batchId || breed);

  if (isLoading) return <PageLoading label="正在核算经营数据" />;
  if (isError || !data) {
    return <ErrorState title="经济仪表盘加载失败" description={error instanceof Error ? error.message : "请稍后重试"} onRetry={() => void refetch()} />;
  }
  const { summary, current_assets: assets, monthly, cost_breakdown: breakdown, batches, flocks } = data;

  return (
    <div className="space-y-4">
      <PageHeader
        eyebrow="FARM ECONOMICS"
        title="经济核算"
        subtitle="自动汇总养殖成本、销售收入与生物资产价值"
        action={<LinkButton to="/economics/transactions/new?type=expense" size="sm"><Plus className="h-4 w-4" /> 记账</LinkButton>}
      />

      <div className="flex flex-wrap gap-2">
        <LinkButton to="/economics/transactions" size="sm" variant="secondary"><Receipt className="h-4 w-4" /> 收支台账</LinkButton>
        <LinkButton to="/economics/valuations" size="sm" variant="secondary"><Wallet className="h-4 w-4" /> 资产估值</LinkButton>
        <LinkButton to="/economics/flocks" size="sm" variant="secondary"><Layers className="h-4 w-4" /> 羊群核算</LinkButton>
        <LinkButton to="/economics/batches" size="sm" variant="secondary"><Package className="h-4 w-4" /> 批次核算</LinkButton>
        <LinkButton to="/economics/settings" size="sm" variant="secondary"><Tag className="h-4 w-4" /> 分类与期间</LinkButton>
      </div>

      <Card className="space-y-3">
        <div className="flex items-center gap-2">
          <BarChart3 className="h-4 w-4 text-brand-600" />
          <h2 className="text-sm font-semibold text-stone-900">筛选条件</h2>
        </div>
        <div className="grid grid-cols-2 gap-2 sm:grid-cols-3">
          <Input type="date" value={from} onChange={(event) => setFrom(event.target.value)} aria-label="开始日期" />
          <Input type="date" value={to} onChange={(event) => setTo(event.target.value)} aria-label="结束日期" />
          <Select value={flockId} onChange={(event) => setFlockId(event.target.value)} aria-label="羊群">
            <option value="">全部羊群</option>
            {(flockData?.items ?? []).map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
          </Select>
          <Select value={batchId} onChange={(event) => setBatchId(event.target.value)} aria-label="养殖批次">
            <option value="">全部批次</option>
            {(batchData?.items ?? []).map((item) => <option key={item.id} value={item.id}>{item.code} · {item.name}</option>)}
          </Select>
          <Select value={breed} onChange={(event) => setBreed(event.target.value)} aria-label="品种">
            <option value="">全部品种</option>
            {breeds.map((item) => <option key={item} value={item}>{item}</option>)}
          </Select>
          {hasFilters && (
            <button type="button" className="h-11 rounded-xl text-sm font-medium text-brand-700 hover:bg-brand-50" onClick={() => { setFrom(""); setTo(""); setFlockId(""); setBatchId(""); setBreed(""); }}>
              清空筛选
            </button>
          )}
        </div>
        <p className="text-xs text-stone-500">当前口径：已入账、未作废记录；冲销记录自动抵减。存栏资产账面价值与预计销售价值不计入经营收入。</p>
      </Card>

      <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <MetricCard label="总收入" value={summary.total_revenue} tone="brand" icon={Wallet} />
        <MetricCard label="总成本" value={summary.total_cost} tone="stone" icon={Receipt} />
        <MetricCard label="毛利润" value={summary.gross_profit} hint={`毛利率 ${summary.gross_margin}%`} tone="sky" icon={BarChart3} />
        <MetricCard label="净利润" value={summary.net_profit} hint={`净利率 ${summary.net_margin}%`} tone={Number(summary.net_profit) >= 0 ? "brand" : "rose"} icon={Scale} />
      </div>

      <Card>
        <CardTitle action={<span className="text-[11px] text-stone-400">权责发生制 vs 现金口径</span>}>关键经营指标</CardTitle>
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
        <p className="mt-3 text-xs leading-5 text-stone-500">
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
        <p className="mt-2 text-xs leading-5 text-stone-600">内部估值变动只影响资产价值，不直接计入经营收入。</p>
      </Card>

      <Card>
        <CardTitle action={<span className="text-[11px] text-stone-400">{monthly.length} 个月</span>}>月度收入、支出与利润趋势</CardTitle>
        {monthly.length === 0 ? (
          <EmptyState compact icon={BarChart3} title="暂无月度数据" />
        ) : (
          <div className="space-y-4">
            <div className="overflow-x-auto">
              <div className="flex min-w-[320px] items-end gap-3 border-b border-stone-200 pb-1" style={{ height: 170 }}>
                {monthly.map((item) => {
                  const max = Math.max(1, ...monthly.map((row) => Math.max(Math.abs(Number(row.revenue)), Math.abs(Number(row.cost)))));
                  const revHeight = Math.max(2, Math.round((Math.max(0, Number(item.revenue)) / max) * 120));
                  const costHeight = Math.max(2, Math.round((Math.max(0, Number(item.cost)) / max) * 120));
                  return (
                    <div key={item.month} className="flex min-w-12 flex-1 flex-col items-center gap-1">
                      <div className="flex h-32 items-end gap-1">
                        <div className="w-4 rounded-t bg-brand-600" style={{ height: revHeight }} title={`收入 ${item.revenue}`} />
                        <div className="w-4 rounded-t bg-amber-500" style={{ height: costHeight }} title={`成本 ${item.cost}`} />
                      </div>
                      <span className="text-[10px] tabular-nums text-stone-500">{item.month.slice(5)}月</span>
                    </div>
                  );
                })}
              </div>
            </div>
            <div className="flex items-center gap-4 text-xs text-stone-500">
              <span className="flex items-center gap-1.5"><span className="h-2.5 w-2.5 rounded-sm bg-brand-600" /> 收入</span>
              <span className="flex items-center gap-1.5"><span className="h-2.5 w-2.5 rounded-sm bg-amber-500" /> 成本</span>
            </div>
            <div className="overflow-x-auto">
              <table className="w-full min-w-[560px] text-left text-xs">
                <thead className="text-stone-500">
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
                <tbody className="divide-y divide-stone-100 tabular-nums text-stone-700">
                  {monthly.map((item) => (
                    <tr key={item.month}>
                      <td className="py-2 pr-2 font-medium text-stone-800">{item.month}</td>
                      <td className="py-2 pr-2">{item.revenue}</td>
                      <td className="py-2 pr-2">{item.cost}</td>
                      <td className={`py-2 pr-2 font-medium ${item.profit.startsWith("-") ? "text-rose-700" : "text-brand-700"}`}>{item.profit}</td>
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
          <EmptyState compact icon={Receipt} title="暂无成本数据" description="录入支出后这里会自动按分类归集。" action={<LinkButton to="/economics/transactions/new?type=expense" size="sm">记一笔支出</LinkButton>} />
        ) : (
          <ul className="space-y-3">
            {breakdown.map((item) => (
              <li key={item.category_id}>
                <div className="flex items-center justify-between gap-2 text-sm">
                  <span className="truncate font-medium text-stone-800">{item.name} <span className="text-xs font-normal text-stone-400">{costKindLabels[item.kind]}</span></span>
                  <span className="shrink-0 tabular-nums text-stone-700">{item.amount} 元 · {item.percent}%</span>
                </div>
                <div className="mt-1 h-2 overflow-hidden rounded-full bg-stone-100">
                  <div className="h-full rounded-full bg-brand-500" style={{ width: `${Math.min(100, Math.max(0, Number(item.percent)))}%` }} />
                </div>
              </li>
            ))}
          </ul>
        )}
      </Card>

      <Card>
        <CardTitle action={<Link to="/economics/batches" className="flex items-center gap-1 text-xs font-medium text-brand-700">管理批次 <ArrowRight className="h-3.5 w-3.5" /></Link>}>养殖批次利润对比</CardTitle>
        {batches.length === 0 ? (
          <EmptyState compact icon={Package} title="还没有养殖批次" description="创建批次后可核算投入产出与 ROI。" action={<LinkButton to="/economics/batches" size="sm" variant="secondary">创建批次</LinkButton>} />
        ) : (
          <div className="space-y-3">
            {batches.map((item) => (
              <div key={item.batch_id} className="rounded-xl border border-stone-200/80 p-3">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="min-w-0">
                    <p className="truncate text-sm font-semibold text-stone-900">{item.code} · {item.name}</p>
                    <p className="text-xs text-stone-500">开始 {formatDate(item.start_date)}{item.end_date ? ` · 结束 ${formatDate(item.end_date)}` : ""} · {item.sheep_count} 只</p>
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
                  <Link to={`/economics/transactions/new?type=expense&batch_id=${item.batch_id}`} className="text-stone-600 hover:underline">记支出</Link>
                  <Link to={`/economics/transactions/new?type=revenue&batch_id=${item.batch_id}`} className="text-stone-600 hover:underline">记收入</Link>
                </div>
              </div>
            ))}
          </div>
        )}
      </Card>

      <Card>
        <CardTitle action={<Link to="/economics/flocks" className="flex items-center gap-1 text-xs font-medium text-brand-700">管理羊群 <ArrowRight className="h-3.5 w-3.5" /></Link>}>羊群盈利能力对比</CardTitle>
        {flocks.length === 0 ? (
          <EmptyState compact icon={Layers} title="还没有羊群" description="创建羊群后可按羊群核算成本与利润。" action={<LinkButton to="/economics/flocks" size="sm" variant="secondary">创建羊群</LinkButton>} />
        ) : (
          <ul className="divide-y divide-stone-100">
            {flocks.map((item) => (
              <li key={item.flock_id} className="py-3 first:pt-0 last:pb-0">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div>
                    <p className="text-sm font-semibold text-stone-900">{item.name}</p>
                    <p className="text-xs text-stone-500">{item.sheep_count} 只 · 收入 {item.revenue} · 成本 {item.cost}</p>
                  </div>
                  <div className="text-right">
                    <p className={`text-sm font-semibold tabular-nums ${item.profit.startsWith("-") ? "text-rose-700" : "text-brand-700"}`}>{item.profit} 元</p>
                    <p className="text-xs text-stone-500">利润率 {item.margin}%</p>
                  </div>
                </div>
                <div className="mt-1.5 flex flex-wrap gap-3 text-xs font-medium">
                  <Link to={`/economics/transactions?flock_id=${item.flock_id}`} className="text-brand-700 hover:underline">收支明细</Link>
                  <Link to={`/economics/transactions/new?type=expense&flock_id=${item.flock_id}`} className="text-stone-600 hover:underline">记支出</Link>
                  <Link to={`/economics/transactions/new?type=revenue&flock_id=${item.flock_id}`} className="text-stone-600 hover:underline">记收入</Link>
                </div>
              </li>
            ))}
          </ul>
        )}
      </Card>

      <Card className="bg-white/65">
        <CardTitle action={<CalendarClock className="h-4 w-4 text-stone-400" />}>核算口径说明</CardTitle>
        <ul className="space-y-1.5 text-xs leading-5 text-stone-500">
          <li>· 利润按“已入账”交易计算；待入账记录保留在台账但不参与利润。</li>
          <li>· 支出分摊到羊只时会自动累计该羊只的生物资产账面价值；羊只出售、死亡或淘汰时自动核销。</li>
          <li>· 资产估值增加不计入销售收入；实际销售需另外登记收入记录。</li>
        </ul>
      </Card>
    </div>
  );
}

function MetricCard({ label, value, hint, tone, icon: Icon }: { label: string; value: string; hint?: string; tone: "brand" | "stone" | "sky" | "rose"; icon: typeof Wallet }) {
  const tones = {
    brand: "bg-brand-50 text-brand-700 ring-brand-100",
    stone: "bg-stone-100 text-stone-600 ring-stone-200",
    sky: "bg-sky-50 text-sky-700 ring-sky-100",
    rose: "bg-rose-50 text-rose-700 ring-rose-100",
  }[tone];
  return (
    <Card className="flex flex-col">
      <div className="flex items-start justify-between gap-2">
        <p className="text-xs leading-5 text-stone-500">{label}</p>
        <span className={`flex h-8 w-8 shrink-0 items-center justify-center rounded-xl ring-1 ring-inset ${tones}`}><Icon className="h-4 w-4" /></span>
      </div>
      <p className="mt-1 text-[22px] font-bold leading-tight tabular-nums text-stone-900">{value}</p>
      <p className="mt-0.5 text-[11px] text-stone-400">元</p>
      {hint && <p className="mt-1 text-[11px] text-stone-500">{hint}</p>}
    </Card>
  );
}

function MiniStat({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-xl bg-stone-50/80 px-3 py-2.5">
      <p className="text-[11px] text-stone-500">{label}</p>
      <p className="mt-1 text-sm font-semibold tabular-nums text-stone-800">{value}</p>
    </div>
  );
}
