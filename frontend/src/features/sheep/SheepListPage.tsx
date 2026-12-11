import { useEffect, useRef, useState } from "react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useSearchParams } from "react-router-dom";
import { Plus, Search } from "lucide-react";
import * as api from "../../lib/api/client";
import type { Sex, SheepStatus } from "../../lib/api/types";
import { Button, EmptyState, ErrorNotice, ErrorState, Input, LinkButton, PageHeader, Select, Skeleton, cn } from "../../components/ui";
import { SheepCard } from "../../components/SheepCard";
import { useDebouncedValue } from "../../lib/useDebouncedValue";

const statusTabs: Array<{ value: SheepStatus | ""; label: string }> = [
  { value: "", label: "全部" },
  { value: "active", label: "在养" },
  { value: "sold", label: "已出售" },
  { value: "deceased", label: "已死亡" },
  { value: "culled", label: "已淘汰" },
];

const sexOptions: Array<{ value: Sex | ""; label: string }> = [
  { value: "", label: "性别" },
  { value: "female", label: "母羊" },
  { value: "male", label: "公羊" },
  { value: "unknown", label: "未知" },
];

export function SheepListPage() {
  const [params, setParams] = useSearchParams();
  const status = (statusTabs.find((tab) => tab.value === params.get("status"))?.value ?? "") as SheepStatus | "";
  const sex = (sexOptions.find((option) => option.value === params.get("sex"))?.value ?? "") as Sex | "";
  const q = params.get("q") ?? "";
  const [search, setSearch] = useState(q);
  const debouncedSearch = useDebouncedValue(search.trim(), 300);
  const skipNextSearchSync = useRef(false);

  useEffect(() => {
    if (skipNextSearchSync.current) {
      skipNextSearchSync.current = false;
      return;
    }
    setSearch(q);
  }, [q]);

  useEffect(() => {
    if (debouncedSearch === q) return;
    skipNextSearchSync.current = true;
    setParams(
      (previous) => {
        const next = new URLSearchParams(previous);
        if (debouncedSearch) next.set("q", debouncedSearch);
        else next.delete("q");
        return next;
      },
      { replace: true },
    );
  }, [debouncedSearch, setParams]);

  const { data, isLoading, isError, error, refetch, fetchNextPage, hasNextPage, isFetchingNextPage, isFetchNextPageError } =
    useInfiniteQuery({
      queryKey: ["sheep", { status, sex, q }],
      queryFn: ({ pageParam }) => api.listSheep({ status, sex, q, limit: 20, offset: pageParam }),
      initialPageParam: 0,
      getNextPageParam: (lastPage) => {
        const next = lastPage.offset + lastPage.items.length;
        return next < lastPage.total ? next : undefined;
      },
    });

  function update(key: string, value: string) {
    setParams(
      (previous) => {
        const next = new URLSearchParams(previous);
        if (value) next.set(key, value);
        else next.delete(key);
        return next;
      },
      { replace: true },
    );
  }

  const items = data?.pages.flatMap((page) => page.items) ?? [];
  const total = data?.pages[0]?.total ?? 0;
  const hasFilters = Boolean(status || sex || q);

  return (
    <div className="space-y-4">
      <PageHeader
        eyebrow="FLOCK ARCHIVE"
        title="羊群档案"
        subtitle={data ? `共 ${total} 只羊${hasFilters ? "符合当前筛选" : ""}` : "管理羊只资料与状态"}
        action={<LinkButton to="/sheep/new" size="sm"><Plus className="h-4 w-4" /> 新增</LinkButton>}
      />

      <div className="-mx-4 flex gap-2 overflow-x-auto px-4 pb-1 no-scrollbar sm:mx-0 sm:px-0">
        {statusTabs.map((tab) => (
          <button
            key={tab.value}
            type="button"
            onClick={() => update("status", tab.value)}
            aria-pressed={status === tab.value}
            className={cn(
              "shrink-0 rounded-full px-3.5 py-2 text-[13px] font-medium transition-all",
              status === tab.value
                ? "bg-brand-700 text-white shadow-sm"
                : "bg-white text-stone-500 ring-1 ring-stone-200 hover:text-stone-900",
            )}
          >
            {tab.label}
          </button>
        ))}
      </div>

      <div className="flex gap-2">
        <form
          className="relative flex-1"
          onSubmit={(event) => {
            event.preventDefault();
            update("q", search.trim());
          }}
          role="search"
        >
          <Search className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-stone-400" />
          <Input
            type="search"
            className="pl-10"
            placeholder="搜索编号或名称"
            aria-label="搜索羊只"
            value={search}
            onChange={(event) => setSearch(event.target.value)}
          />
        </form>
        <Select className="w-28" value={sex} onChange={(event) => update("sex", event.target.value)} aria-label="按性别筛选">
          {sexOptions.map((option) => <option key={option.value} value={option.value}>{option.label}</option>)}
        </Select>
      </div>

      {isLoading ? (
        <div className="space-y-2.5" role="status" aria-label="正在加载羊群">
          {Array.from({ length: 5 }, (_, index) => <Skeleton key={index} className="h-[104px] rounded-2xl" />)}
        </div>
      ) : isError && !data ? (
        <ErrorState description={error instanceof Error ? error.message : undefined} onRetry={() => void refetch()} />
      ) : items.length === 0 ? (
        <EmptyState
          title={hasFilters ? "没有找到符合条件的羊只" : "羊群档案还是空的"}
          description={hasFilters ? "试试调整状态、性别或搜索关键词。" : "添加第一只羊，开始记录它的成长与繁殖。"}
          action={hasFilters ? <Button variant="secondary" onClick={() => { setSearch(""); setParams({}, { replace: true }); }}>清除筛选</Button> : <LinkButton to="/sheep/new" size="sm"><Plus className="h-4 w-4" /> 添加羊只</LinkButton>}
        />
      ) : (
        <>
          <div className="space-y-2.5">
            {items.map((sheep) => <SheepCard key={sheep.id} sheep={sheep} />)}
          </div>
          {isFetchNextPageError && <ErrorNotice message="更多记录加载失败，请重试。" />}
          <div className="flex justify-center pt-2">
            {hasNextPage ? (
              <Button variant="secondary" loading={isFetchingNextPage} onClick={() => void fetchNextPage()}>
                {isFetchingNextPage ? "正在加载…" : "加载更多"}
              </Button>
            ) : (
              <p className="text-xs text-stone-400">已显示全部 {total} 只羊</p>
            )}
          </div>
        </>
      )}
    </div>
  );
}
