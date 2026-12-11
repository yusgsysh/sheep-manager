import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import * as api from "../../lib/api/client";
import { EmptyState, PageHeader, Spinner, cn } from "../../components/ui";
import { SheepCard } from "../../components/SheepCard";

const tabs = [
  { value: "sold", label: "已出售" },
  { value: "deceased", label: "已死亡" },
  { value: "culled", label: "已淘汰" },
];

export function ArchivePage() {
  const [status, setStatus] = useState("sold");
  const { data, isLoading } = useQuery({
    queryKey: ["sheep", { archive: status }],
    queryFn: () => api.listSheep({ status, limit: 200 }),
  });

  return (
    <div className="space-y-4">
      <PageHeader title="历史档案" subtitle="已离开羊群的羊只，所有历史记录仍然保留" />

      <div className="flex gap-2">
        {tabs.map((tab) => (
          <button
            key={tab.value}
            type="button"
            onClick={() => setStatus(tab.value)}
            className={cn(
              "rounded-full px-3 py-1.5 text-sm font-medium",
              status === tab.value ? "bg-emerald-700 text-white" : "bg-white text-slate-600 ring-1 ring-slate-200",
            )}
          >
            {tab.label}
          </button>
        ))}
      </div>

      {isLoading ? (
        <div className="flex justify-center py-12 text-emerald-700">
          <Spinner className="h-7 w-7" />
        </div>
      ) : !data || data.items.length === 0 ? (
        <EmptyState title="没有历史档案" description="在羊只详情页可以标记出售、死亡或淘汰。" />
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
