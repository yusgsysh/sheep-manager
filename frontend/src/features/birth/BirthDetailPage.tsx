import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useParams } from "react-router-dom";
import { ArrowLeft } from "lucide-react";
import { useState } from "react";
import * as api from "../../lib/api/client";
import { ApiError } from "../../lib/api/client";
import type { BirthLamb } from "../../lib/api/types";
import { Button, Card, CardTitle, ErrorNotice, ErrorState, Field, Input, Modal, PageHeader, PageLoading } from "../../components/ui";
import { formatDate, formatDateTime, outcomeLabels, sexLabels } from "../../lib/format";

export function BirthDetailPage() {
  const { id } = useParams<{ id: string }>();
  const queryClient = useQueryClient();
  const [profileLamb, setProfileLamb] = useState<BirthLamb | null>(null);
  const [name, setName] = useState("");
  const [error, setError] = useState<string | null>(null);

  const { data, isLoading, isError, error: queryError, refetch } = useQuery({
    queryKey: ["birth", id],
    queryFn: () => api.getBirth(id!),
    enabled: Boolean(id),
  });

  const createProfile = useMutation({
    mutationFn: () => api.createLambProfile(id!, profileLamb!.id, { name: name.trim() }),
    onSuccess: () => {
      setProfileLamb(null);
      setName("");
      setError(null);
      void queryClient.invalidateQueries({ queryKey: ["birth"] });
      void queryClient.invalidateQueries({ queryKey: ["breeding"] });
      void queryClient.invalidateQueries({ queryKey: ["sheep"] });
      void queryClient.invalidateQueries({ queryKey: ["dashboard"] });
      void queryClient.invalidateQueries({ queryKey: ["calendar"] });
    },
    onError: (err) => setError(err instanceof ApiError ? err.message : "建档失败"),
  });

  if (isLoading) return <PageLoading label="正在加载生产记录" />;
  if (isError) return <ErrorState title="生产记录加载失败" description={queryError instanceof Error ? queryError.message : undefined} onRetry={() => void refetch()} />;
  if (!data) return <ErrorState title="生产记录不存在" description="该记录可能已被移除，返回列表查看其他记录。" />;

  return (
    <div className="space-y-4">
      <PageHeader
        title="生产记录"
        subtitle={formatDate(data.actual_birth_date)}
        back={
          <Link to="/births" className="rounded-full p-2 text-stone-500 hover:bg-stone-100" aria-label="返回">
            <ArrowLeft className="h-5 w-5" />
          </Link>
        }
      />

      <Card>
        <div className="flex items-center justify-between gap-2">
          <div>
            <p className="text-xs text-stone-500">生产母羊</p>
            <Link to={`/sheep/${data.sheep_id}`} className="text-base font-semibold text-stone-900">
              {data.sheep?.sheep_code} {data.sheep?.name}
            </Link>
          </div>
          <Link to={`/breeding/${data.breeding_record_id}`} className="text-sm text-brand-700 underline-offset-4 hover:underline">
            对应配种记录
          </Link>
        </div>
        <div className="mt-3 grid grid-cols-3 gap-2 text-center">
          <div className="rounded-xl bg-stone-50 py-2">
            <p className="text-xs text-stone-500">总产羔</p>
            <p className="text-xl font-bold text-stone-900">{data.total_lambs}</p>
          </div>
          <div className="rounded-xl bg-brand-50 py-2">
            <p className="text-xs text-brand-700">存活</p>
            <p className="text-xl font-bold text-brand-800">{data.live_lambs}</p>
          </div>
          <div className="rounded-xl bg-rose-50 py-2">
            <p className="text-xs text-rose-700">死胎</p>
            <p className="text-xl font-bold text-rose-800">{data.dead_lambs}</p>
          </div>
        </div>
        {data.notes && <p className="mt-3 rounded-xl bg-stone-50 px-3 py-2 text-sm text-stone-700">{data.notes}</p>}
        <p className="mt-3 text-xs text-stone-500">登记时间 {formatDateTime(data.created_at)}</p>
      </Card>

      <Card>
        <CardTitle>羔羊明细</CardTitle>
        {data.lambs.length === 0 ? (
          <p className="text-sm text-stone-500">没有羔羊明细。</p>
        ) : (
          <ul className="divide-y divide-stone-100">
            {data.lambs.map((lamb, index) => (
              <li key={lamb.id} className="flex items-center justify-between gap-2 py-3">
                <div className="min-w-0">
                  <p className="text-sm font-medium text-stone-800">
                    羔羊 {index + 1} · {sexLabels[lamb.sex]} · {outcomeLabels[lamb.outcome]}
                  </p>
                  {lamb.lamb_sheep ? (
                    <Link to={`/sheep/${lamb.lamb_sheep.id}`} className="text-xs text-brand-700 underline">
                      {lamb.lamb_sheep.sheep_code} {lamb.lamb_sheep.name}
                    </Link>
                  ) : (
                    <p className="text-xs text-stone-500">尚未建立羊只档案</p>
                  )}
                </div>
                {!lamb.lamb_sheep && lamb.outcome === "live" && (
                  <Button
                    size="sm"
                    variant="secondary"
                    onClick={() => {
                      setProfileLamb(lamb);
                      setName("");
                      setError(null);
                    }}
                  >
                    建立档案
                  </Button>
                )}
              </li>
            ))}
          </ul>
        )}
      </Card>

      <Modal
        open={profileLamb !== null}
        title="为羔羊建立档案"
        onClose={() => setProfileLamb(null)}
        dismissible={!createProfile.isPending}
        footer={
          <>
            <Button size="sm" variant="secondary" onClick={() => setProfileLamb(null)} disabled={createProfile.isPending}>
              取消
            </Button>
            <Button size="sm" loading={createProfile.isPending} onClick={() => createProfile.mutate()}>
              建立档案
            </Button>
          </>
        }
      >
        <div className="space-y-3">
          <p className="text-sm text-stone-600">
            编号由系统自动生成，性别和出生日期将从本条生产记录带入。
          </p>
          <Field label="小羊名称" hint="可留空">
            <Input value={name} onChange={(event) => setName(event.target.value)} />
          </Field>
          <ErrorNotice message={error} />
        </div>
      </Modal>
    </div>
  );
}
