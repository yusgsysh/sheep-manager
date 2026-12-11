import { useQuery } from "@tanstack/react-query";
import { Link, useSearchParams } from "react-router-dom";
import { Plus } from "lucide-react";
import * as api from "../../lib/api/client";
import { Button, EmptyState, PageHeader, Spinner } from "../../components/ui";
import { SheepPhoto } from "../../components/SheepPhoto";
import { formatDate } from "../../lib/format";

export function BirthListPage() {
  const [params, setParams] = useSearchParams();
  const sheepId = params.get("sheep_id") ?? "";
  const { data, isLoading } = useQuery({
    queryKey: ["birth", { sheepId }],
    queryFn: () => api.listBirths({ sheep_id: sheepId, limit: 200 }),
  });

  return (
    <div className="space-y-4">
      <PageHeader
        title="生产记录"
        subtitle={data ? `共 ${data.total} 胎` : undefined}
        action={
          <Link to="/birth/new">
            <Button size="sm">
              <Plus className="h-4 w-4" /> 登记
            </Button>
          </Link>
        }
      />

      {sheepId && (
        <p className="text-sm text-slate-500">
          仅显示该羊只的生产记录 ·{" "}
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
        <EmptyState title="还没有生产记录" description="从首页的预产提醒或配种详情登记生产。" />
      ) : (
        <div className="space-y-2">
          {data.items.map((record) => (
            <Link
              key={record.id}
              to={`/births/${record.id}`}
              className="flex items-center gap-3 rounded-2xl border border-slate-200 bg-white p-3 shadow-sm hover:bg-slate-50"
            >
              <SheepPhoto photoId={record.sheep?.photo_id} className="h-14 w-14 shrink-0 rounded-xl" />
              <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="font-mono text-xs font-semibold text-emerald-800">{record.sheep?.sheep_code}</span>
                  <span className="truncate text-sm font-medium text-slate-900">{record.sheep?.name}</span>
                </div>
                <p className="mt-0.5 text-xs text-slate-500">
                  生产 {formatDate(record.actual_birth_date)} · 产羔 {record.total_lambs} 只
                </p>
                <p className="mt-0.5 text-xs text-slate-500">
                  存活 {record.live_lambs} · 死胎 {record.dead_lambs}
                </p>
              </div>
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}
