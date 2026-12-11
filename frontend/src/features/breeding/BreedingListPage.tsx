import { useInfiniteQuery } from "@tanstack/react-query";
import { Link, useSearchParams } from "react-router-dom";
import { ArrowRight, Plus, X } from "lucide-react";
import * as api from "../../lib/api/client";
import type { BreedingStatus } from "../../lib/api/types";
import { Button, EmptyState, ErrorNotice, ErrorState, LinkButton, PageHeader, Skeleton, cn } from "../../components/ui";
import { SheepPhoto } from "../../components/SheepPhoto";
import { BreedingBadge, DueBadge } from "../../components/StatusBadge";
import { formatDate } from "../../lib/format";

const tabs: Array<{ value: BreedingStatus | ""; label: string }> = [
  { value: "", label: "全部" },
  { value: "pending_confirmation", label: "待确认" },
  { value: "confirmed", label: "已确认" },
  { value: "birthed", label: "已生产" },
  { value: "not_pregnant", label: "未受孕" },
  { value: "cancelled", label: "已取消" },
];

export function BreedingListPage() {
  const [params, setParams] = useSearchParams();
  const status = (tabs.find((tab) => tab.value === params.get("status"))?.value ?? "") as BreedingStatus | "";
  const sheepId = params.get("sheep_id") ?? "";

  const { data, isLoading, isError, error, refetch, fetchNextPage, hasNextPage, isFetchingNextPage, isFetchNextPageError } =
    useInfiniteQuery({
      queryKey: ["breeding", { status, sheepId }],
      queryFn: ({ pageParam }) => api.listBreeding({ status, sheep_id: sheepId, limit: 20, offset: pageParam }),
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

  return (
    <div className="space-y-4">
      <PageHeader
        eyebrow="BREEDING RECORDS"
        title="配种记录"
        subtitle={data ? `共 ${total} 条记录` : "跟踪配种、确认与预产进度"}
        action={<LinkButton to={sheepId ? `/breeding/new?sheep_id=${sheepId}` : "/breeding/new"} size="sm"><Plus className="h-4 w-4" /> 登记</LinkButton>}
      />

      <div className="-mx-4 flex gap-2 overflow-x-auto px-4 pb-1 no-scrollbar sm:mx-0 sm:px-0">
        {tabs.map((tab) => (
          <button
            key={tab.value}
            type="button"
            onClick={() => updateParams((next) => tab.value ? next.set("status", tab.value) : next.delete("status"))}
            aria-pressed={status === tab.value}
            className={cn(
              "shrink-0 rounded-full px-3.5 py-2 text-[13px] font-medium transition-all",
              status === tab.value ? "bg-brand-700 text-white shadow-sm" : "bg-white text-stone-500 ring-1 ring-stone-200 hover:text-stone-900",
            )}
          >
            {tab.label}
          </button>
        ))}
      </div>

      {sheepId && (
        <div className="flex items-center justify-between rounded-xl bg-brand-50 px-3 py-2 text-xs text-brand-800 ring-1 ring-inset ring-brand-100">
          <span>仅显示指定羊只的配种记录</span>
          <button type="button" onClick={() => updateParams((next) => next.delete("sheep_id"))} className="flex items-center gap-1 font-medium hover:underline">
            查看全部 <X className="h-3 w-3" />
          </button>
        </div>
      )}

      {isLoading ? (
        <div className="space-y-2.5" role="status" aria-label="正在加载配种记录">
          {Array.from({ length: 4 }, (_, index) => <Skeleton key={index} className="h-24 rounded-2xl" />)}
        </div>
      ) : isError && !data ? (
        <ErrorState description={error instanceof Error ? error.message : undefined} onRetry={() => void refetch()} />
      ) : items.length === 0 ? (
        <EmptyState
          title={status || sheepId ? "没有符合条件的配种记录" : "还没有配种记录"}
          description={status || sheepId ? "调整筛选条件，查看其他繁殖记录。" : "选择一只在养母羊登记配种，系统会自动计算预产期。"}
          action={<LinkButton to={sheepId ? `/breeding/new?sheep_id=${sheepId}` : "/breeding/new"} size="sm"><Plus className="h-4 w-4" /> 登记配种</LinkButton>}
        />
      ) : (
        <>
          <div className="space-y-2.5">
            {items.map((record) => (
              <Link
                key={record.id}
                to={`/breeding/${record.id}`}
                className="group flex items-center gap-3.5 rounded-2xl border border-stone-200/85 bg-white p-3.5 shadow-card transition-all hover:-translate-y-0.5 hover:border-brand-200 hover:shadow-float sm:p-4"
              >
                <SheepPhoto photoId={record.sheep?.photo_id} className="h-16 w-16 shrink-0 rounded-2xl" />
                <div className="min-w-0 flex-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="font-mono text-[11px] font-semibold text-brand-700">{record.sheep?.sheep_code}</span>
                    <span className="truncate text-sm font-semibold text-stone-900">{record.sheep?.name || "未命名"}</span>
                    <BreedingBadge status={record.status} />
                  </div>
                  <p className="mt-1 text-xs text-stone-500">配种 {formatDate(record.mating_date)} · 预产 {formatDate(record.due_date)}</p>
                  {(record.status === "pending_confirmation" || record.status === "confirmed") && (
                    <div className="mt-2"><DueBadge bucket={record.bucket} daysUntil={record.days_until} /></div>
                  )}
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
