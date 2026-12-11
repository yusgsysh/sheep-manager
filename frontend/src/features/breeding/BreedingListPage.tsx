import { useQuery } from "@tanstack/react-query";
import { Link, useSearchParams } from "react-router-dom";
import { Plus } from "lucide-react";
import * as api from "../../lib/api/client";
import { Button, EmptyState, PageHeader, Spinner, cn } from "../../components/ui";
import { SheepPhoto } from "../../components/SheepPhoto";
import { BreedingBadge, DueBadge } from "../../components/StatusBadge";
import { formatDate } from "../../lib/format";

const tabs = [
  { value: "", label: "全部" },
  { value: "pending_confirmation", label: "待确认" },
  { value: "confirmed", label: "已确认" },
  { value: "birthed", label: "已生产" },
  { value: "not_pregnant", label: "未受孕" },
  { value: "cancelled", label: "已取消" },
];

export function BreedingListPage() {
  const [params, setParams] = useSearchParams();
  const status = params.get("status") ?? "";
  const sheepId = params.get("sheep_id") ?? "";

  const { data, isLoading } = useQuery({
    queryKey: ["breeding", { status, sheepId }],
    queryFn: () => api.listBreeding({ status, sheep_id: sheepId, limit: 200 }),
  });

  function updateStatus(value: string) {
    const next = new URLSearchParams(params);
    if (value) next.set("status", value);
    else next.delete("status");
    setParams(next, { replace: true });
  }

  return (
    <div className="space-y-4">
      <PageHeader
        title="配种记录"
        subtitle={data ? `共 ${data.total} 条` : undefined}
        action={
          <Link to={sheepId ? `/breeding/new?sheep_id=${sheepId}` : "/breeding/new"}>
            <Button size="sm">
              <Plus className="h-4 w-4" /> 登记
            </Button>
          </Link>
        }
      />

      <div className="flex gap-2 overflow-x-auto pb-1">
        {tabs.map((tab) => (
          <button
            key={tab.value}
            type="button"
            onClick={() => updateStatus(tab.value)}
            className={cn(
              "shrink-0 rounded-full px-3 py-1.5 text-sm font-medium transition-colors",
              status === tab.value ? "bg-emerald-700 text-white" : "bg-white text-slate-600 ring-1 ring-slate-200",
            )}
          >
            {tab.label}
          </button>
        ))}
      </div>

      {sheepId && (
        <p className="text-sm text-slate-500">
          仅显示该羊只的记录 ·{" "}
          <button
            type="button"
            className="text-emerald-700 underline"
            onClick={() => {
              const next = new URLSearchParams(params);
              next.delete("sheep_id");
              setParams(next, { replace: true });
            }}
          >
            查看全部
          </button>
        </p>
      )}

      {isLoading ? (
        <div className="flex justify-center py-12 text-emerald-700">
          <Spinner className="h-7 w-7" />
        </div>
      ) : !data || data.items.length === 0 ? (
        <EmptyState title="还没有配种记录" description="选择一只在养母羊登记配种。" />
      ) : (
        <div className="space-y-2">
          {data.items.map((record) => (
            <Link
              key={record.id}
              to={`/breeding/${record.id}`}
              className="flex items-center gap-3 rounded-2xl border border-slate-200 bg-white p-3 shadow-sm hover:bg-slate-50"
            >
              <SheepPhoto photoId={record.sheep?.photo_id} className="h-14 w-14 shrink-0 rounded-xl" />
              <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="font-mono text-xs font-semibold text-emerald-800">{record.sheep?.sheep_code}</span>
                  <span className="truncate text-sm font-medium text-slate-900">{record.sheep?.name}</span>
                  <BreedingBadge status={record.status} />
                </div>
                <p className="mt-0.5 text-xs text-slate-500">
                  配种 {formatDate(record.mating_date)} · 预产 {formatDate(record.due_date)}
                </p>
                {(record.status === "pending_confirmation" || record.status === "confirmed") && (
                  <div className="mt-1">
                    <DueBadge bucket={record.bucket} daysUntil={record.days_until} />
                  </div>
                )}
              </div>
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}
