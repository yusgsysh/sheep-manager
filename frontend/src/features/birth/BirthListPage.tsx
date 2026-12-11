import { useInfiniteQuery } from "@tanstack/react-query";
import { Link, useSearchParams } from "react-router-dom";
import { ArrowRight, Baby, CalendarRange, Plus, X } from "lucide-react";
import * as api from "../../lib/api/client";
import { Badge, Button, EmptyState, ErrorNotice, ErrorState, Input, LinkButton, PageHeader, Skeleton } from "../../components/ui";
import { SheepPhoto } from "../../components/SheepPhoto";
import { formatDate } from "../../lib/format";

export function BirthListPage() {
  const [params, setParams] = useSearchParams();
  const sheepId = params.get("sheep_id") ?? "";
  const from = params.get("from") ?? "";
  const to = params.get("to") ?? "";

  const { data, isLoading, isError, error, refetch, fetchNextPage, hasNextPage, isFetchingNextPage, isFetchNextPageError } =
    useInfiniteQuery({
      queryKey: ["birth", { sheepId, from, to }],
      queryFn: ({ pageParam }) => api.listBirths({ sheep_id: sheepId, from, to, limit: 20, offset: pageParam }),
      initialPageParam: 0,
      getNextPageParam: (lastPage) => {
        const next = lastPage.offset + lastPage.items.length;
        return next < lastPage.total ? next : undefined;
      },
    });

  function updateParams(update: (next: URLSearchParams) => void) {
    setParams(
      (previous) => {
        const next = new URLSearchParams(previous);
        update(next);
        return next;
      },
      { replace: true },
    );
  }

  const items = data?.pages.flatMap((page) => page.items) ?? [];
  const total = data?.pages[0]?.total ?? 0;
  const hasFilters = Boolean(sheepId || from || to);

  return (
    <div className="space-y-4">
      <PageHeader
        eyebrow="BIRTH RECORDS"
        title="生产记录"
        subtitle={data ? `共 ${total} 胎生产记录` : "记录每胎羔羊与存活情况"}
        action={<LinkButton to="/birth/new" size="sm"><Plus className="h-4 w-4" /> 登记</LinkButton>}
      />

      <div className="rounded-2xl border border-stone-200/85 bg-white p-3.5 shadow-card">
        <div className="mb-2.5 flex items-center justify-between">
          <p className="flex items-center gap-1.5 text-xs font-medium text-stone-600"><CalendarRange className="h-3.5 w-3.5" /> 按生产日期筛选</p>
          {hasFilters && (
            <button type="button" onClick={() => setParams({}, { replace: true })} className="flex items-center gap-1 text-[11px] text-stone-400 hover:text-brand-700">
              清除 <X className="h-3 w-3" />
            </button>
          )}
        </div>
        <div className="grid gap-2 sm:grid-cols-2">
          <label className="block min-w-0">
            <span className="mb-1 block text-[11px] text-stone-400">开始日期</span>
            <Input type="date" className="min-w-0" value={from} max={to || undefined} onChange={(event) => updateParams((next) => event.target.value ? next.set("from", event.target.value) : next.delete("from"))} />
          </label>
          <label className="block min-w-0">
            <span className="mb-1 block text-[11px] text-stone-400">结束日期</span>
            <Input type="date" className="min-w-0" value={to} min={from || undefined} onChange={(event) => updateParams((next) => event.target.value ? next.set("to", event.target.value) : next.delete("to"))} />
          </label>
        </div>
        {sheepId && (
          <div className="mt-2.5 flex items-center justify-between rounded-xl bg-brand-50 px-3 py-2 text-xs text-brand-800">
            <span>仅显示指定母羊的生产记录</span>
            <button type="button" onClick={() => updateParams((next) => next.delete("sheep_id"))} className="font-medium hover:underline">查看全部</button>
          </div>
        )}
      </div>

      {isLoading ? (
        <div className="space-y-2.5" role="status" aria-label="正在加载生产记录">
          {Array.from({ length: 4 }, (_, index) => <Skeleton key={index} className="h-28 rounded-2xl" />)}
        </div>
      ) : isError && !data ? (
        <ErrorState description={error instanceof Error ? error.message : undefined} onRetry={() => void refetch()} />
      ) : items.length === 0 ? (
        <EmptyState
          icon={Baby}
          title={hasFilters ? "没有符合条件的生产记录" : "还没有生产记录"}
          description={hasFilters ? "调整日期范围，查看其他生产记录。" : "从预产提醒或配种详情登记生产，系统会自动整理羔羊明细。"}
          action={<LinkButton to="/birth/new" size="sm"><Plus className="h-4 w-4" /> 登记生产</LinkButton>}
        />
      ) : (
        <>
          <div className="space-y-2.5">
            {items.map((record) => (
              <Link
                key={record.id}
                to={`/births/${record.id}`}
                className="group flex items-center gap-3.5 rounded-2xl border border-stone-200/85 bg-white p-3.5 shadow-card transition-all hover:-translate-y-0.5 hover:border-brand-200 hover:shadow-float sm:p-4"
              >
                <SheepPhoto photoId={record.sheep?.photo_id} className="h-16 w-16 shrink-0 rounded-2xl" />
                <div className="min-w-0 flex-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="font-mono text-[11px] font-semibold text-brand-700">{record.sheep?.sheep_code}</span>
                    <span className="truncate text-sm font-semibold text-stone-900">{record.sheep?.name || "未命名"}</span>
                  </div>
                  <p className="mt-1 text-xs text-stone-500">生产 {formatDate(record.actual_birth_date)} · 共 {record.total_lambs} 只</p>
                  <div className="mt-2 flex gap-1.5">
                    <Badge tone="brand">存活 {record.live_lambs}</Badge>
                    {record.dead_lambs > 0 && <Badge tone="rose">死胎 {record.dead_lambs}</Badge>}
                  </div>
                </div>
                <ArrowRight className="h-4 w-4 shrink-0 text-stone-300 transition group-hover:text-brand-500" />
              </Link>
            ))}
          </div>
          {isFetchNextPageError && <ErrorNotice message="更多记录加载失败，请重试。" />}
          <div className="flex justify-center pt-2">
            {hasNextPage ? (
              <Button variant="secondary" loading={isFetchingNextPage} onClick={() => void fetchNextPage()}>
                {isFetchingNextPage ? "正在加载…" : "加载更多"}
              </Button>
            ) : (
              <p className="text-xs text-stone-400">已显示全部 {total} 条记录</p>
            )}
          </div>
        </>
      )}
    </div>
  );
}
