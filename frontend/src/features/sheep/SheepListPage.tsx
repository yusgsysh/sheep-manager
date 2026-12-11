import { useQuery } from "@tanstack/react-query";
import { Link, useSearchParams } from "react-router-dom";
import { Plus, Search } from "lucide-react";
import { useState } from "react";
import * as api from "../../lib/api/client";
import { Button, EmptyState, Input, PageHeader, Select, Spinner } from "../../components/ui";
import { SheepCard } from "../../components/SheepCard";
import { cn } from "../../components/ui";

const statusTabs = [
  { value: "", label: "全部" },
  { value: "active", label: "在养" },
  { value: "sold", label: "已出售" },
  { value: "deceased", label: "已死亡" },
  { value: "culled", label: "已淘汰" },
];

export function SheepListPage() {
  const [params, setParams] = useSearchParams();
  const status = params.get("status") ?? "";
  const sex = params.get("sex") ?? "";
  const q = params.get("q") ?? "";
  const [search, setSearch] = useState(q);

  const { data, isLoading } = useQuery({
    queryKey: ["sheep", { status, sex, q }],
    queryFn: () => api.listSheep({ status, sex, q, limit: 200 }),
  });

  function update(key: string, value: string) {
    const next = new URLSearchParams(params);
    if (value) next.set(key, value);
    else next.delete(key);
    setParams(next, { replace: true });
  }

  return (
    <div className="space-y-4">
      <PageHeader
        title="羊群档案"
        subtitle={data ? `共 ${data.total} 只` : undefined}
        action={
          <Link to="/sheep/new">
            <Button size="sm">
              <Plus className="h-4 w-4" /> 新增
            </Button>
          </Link>
        }
      />

      <div className="flex gap-2 overflow-x-auto pb-1">
        {statusTabs.map((tab) => (
          <button
            key={tab.value}
            type="button"
            onClick={() => update("status", tab.value)}
            className={cn(
              "shrink-0 rounded-full px-3 py-1.5 text-sm font-medium transition-colors",
              status === tab.value ? "bg-emerald-700 text-white" : "bg-white text-slate-600 ring-1 ring-slate-200",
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
        >
          <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
          <Input
            className="pl-9"
            placeholder="搜索编号或名称"
            value={search}
            onChange={(event) => setSearch(event.target.value)}
          />
        </form>
        <Select className="w-28" value={sex} onChange={(event) => update("sex", event.target.value)}>
          <option value="">性别</option>
          <option value="female">母羊</option>
          <option value="male">公羊</option>
          <option value="unknown">未知</option>
        </Select>
      </div>

      {isLoading ? (
        <div className="flex justify-center py-12 text-emerald-700">
          <Spinner className="h-7 w-7" />
        </div>
      ) : !data || data.items.length === 0 ? (
        <EmptyState
          title="还没有符合条件的羊只"
          description="调整筛选条件，或先添加一只羊。"
          action={
            <Link to="/sheep/new">
              <Button size="sm">添加羊只</Button>
            </Link>
          }
        />
      ) : (
        <div className="space-y-2">
          {data.items.map((sheep) => (
            <SheepCard key={sheep.id} sheep={sheep} />
          ))}
        </div>
      )}
    </div>
  );
}
