import { useEffect, useRef, useState } from "react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useSearchParams } from "react-router-dom";
import { Plus, Search, X } from "lucide-react";
import * as api from "../../lib/api/client";
import type { Sex } from "../../lib/api/types";
import { Button, EmptyState, ErrorNotice, ErrorState, Input, LinkButton, PageHeader, Select, Skeleton } from "../../components/ui";
import { SheepCard } from "../../components/SheepCard";
import { useDebouncedValue } from "../../lib/useDebouncedValue";

const sexOptions: Array<{ value: Sex | ""; label: string }> = [
  { value: "", label: "性别" },
  { value: "female", label: "母羊" },
  { value: "male", label: "公羊" },
  { value: "unknown", label: "未知" },
];

export function SheepListPage() {
  const [params, setParams] = useSearchParams();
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
      queryKey: ["sheep", { status: "active", sex, q }],
      queryFn: ({ pageParam }) => api.listSheep({ status: "active", sex, q, limit: 20, offset: pageParam }),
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
  const hasFilters = Boolean(sex || q);

  return (
    <div className="space-y-4">
      <PageHeader
        eyebrow="FLOCK ARCHIVE"
        title="羊群档案"
        subtitle={data ? `共 ${total} 只在养羊只` : undefined}
        action={<LinkButton to="/sheep/new" size="sm"><Plus className="h-4 w-4" /> 新增</LinkButton>}
      />

      <div className="flex gap-2">
        <div className="w-28 shrink-0 sm:w-32">
          <Select value={sex} onChange={(event) => update("sex", event.target.value)} aria-label="按性别筛选">
            {sexOptions.map((option) => <option key={option.value} value={option.value}>{option.label}</option>)}
          </Select>
        </div>
        <form
          className="relative min-w-0 flex-1"
          onSubmit={(event) => {
            event.preventDefault();
            update("q", search.trim());
          }}
          role="search"
        >
          <Input
            type="search"
            leadingIcon={Search}
            placeholder="搜索编号或名称"
            aria-label="搜索羊只"
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            trailing={
              search ? (
                <button
                  type="button"
                  aria-label="清空搜索"
                  onClick={() => { setSearch(""); update("q", ""); }}
                  className="flex h-8 w-8 items-center justify-center rounded-lg text-muted transition-colors hover:bg-subtle hover:text-ink"
                >
                  <X className="h-4 w-4" />
                </button>
              ) : undefined
            }
          />
        </form>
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
              <p className="text-xs text-faint">已显示全部 {total} 只羊</p>
            )}
          </div>
        </>
      )}
    </div>
  );
}
