import { useInfiniteQuery } from "@tanstack/react-query";
import { useSearchParams } from "react-router-dom";
import { Archive as ArchiveIcon } from "lucide-react";
import * as api from "../../lib/api/client";
import type { SheepStatus } from "../../lib/api/types";
import { Button, EmptyState, ErrorNotice, ErrorState, LinkButton, PageHeader, Skeleton, cn } from "../../components/ui";
import { SheepCard } from "../../components/SheepCard";

const tabs: Array<{ value: Exclude<SheepStatus, "active">; label: string }> = [
  { value: "sold", label: "已出售" },
  { value: "deceased", label: "已死亡" },
  { value: "culled", label: "已淘汰" },
];

export function ArchivePage() {
  const [params, setParams] = useSearchParams();
  const status = tabs.find((tab) => tab.value === params.get("status"))?.value ?? "sold";
  const { data, isLoading, isError, error, refetch, fetchNextPage, hasNextPage, isFetchingNextPage, isFetchNextPageError } =
    useInfiniteQuery({
      queryKey: ["sheep", { archive: status }],
      queryFn: ({ pageParam }) => api.listSheep({ status, limit: 20, offset: pageParam }),
      initialPageParam: 0,
      getNextPageParam: (lastPage) => {
        const next = lastPage.offset + lastPage.items.length;
        return next < lastPage.total ? next : undefined;
      },
    });

  const items = data?.pages.flatMap((page) => page.items) ?? [];
  const total = data?.pages[0]?.total ?? 0;

  return (
    <div className="space-y-4">
      <PageHeader eyebrow="FLOCK ARCHIVE" title="历史档案" subtitle="已离开羊群的羊只，所有历史记录仍然保留" />

      <div className="flex gap-2">
        {tabs.map((tab) => (
          <button
            key={tab.value}
            type="button"
            onClick={() => setParams(tab.value === "sold" ? {} : { status: tab.value }, { replace: true })}
            aria-pressed={status === tab.value}
            className={cn("flex-1 rounded-xl px-3 py-2.5 text-[13px] font-medium transition-all sm:flex-none", status === tab.value ? "bg-brand-700 text-white shadow-sm" : "bg-white text-stone-500 ring-1 ring-stone-200 hover:text-stone-900")}
          >
            {tab.label}
          </button>
        ))}
      </div>

      {isLoading ? (
        <div className="space-y-2.5" role="status" aria-label="正在加载历史档案">
          {Array.from({ length: 4 }, (_, index) => <Skeleton key={index} className="h-[104px] rounded-2xl" />)}
        </div>
      ) : isError && !data ? (
        <ErrorState description={error instanceof Error ? error.message : undefined} onRetry={() => void refetch()} />
      ) : items.length === 0 ? (
        <EmptyState icon={ArchiveIcon} title="暂无此类历史档案" description="在羊只详情页标记出售、死亡或淘汰后，记录会出现在这里。" action={<LinkButton to="/sheep" variant="secondary" size="sm">返回羊群</LinkButton>} />
      ) : (
        <>
          <p className="px-1 text-xs text-stone-400">共 {total} 只羊</p>
          <div className="space-y-2.5">{items.map((sheep) => <SheepCard key={sheep.id} sheep={sheep} />)}</div>
          {isFetchNextPageError && <ErrorNotice message="更多档案加载失败，请重试。" />}
          <div className="flex justify-center pt-2">
            {hasNextPage ? <Button variant="secondary" loading={isFetchingNextPage} onClick={() => void fetchNextPage()}>加载更多</Button> : <p className="text-xs text-stone-400">已显示全部档案</p>}
          </div>
        </>
      )}
    </div>
  );
}
