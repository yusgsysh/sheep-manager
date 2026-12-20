import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useParams } from "react-router-dom";
import { Camera, Pencil, RefreshCcw, Trash2, Wallet } from "lucide-react";
import { useRef, useState } from "react";
import * as api from "../../lib/api/client";
import { ApiError } from "../../lib/api/client";
import type { BreedingSummary, SheepDetail, SheepStatus } from "../../lib/api/types";
import { Button, Card, CardTitle, ErrorNotice, ErrorState, Field, Input, LinkButton, Modal, PageHeader, PageLoading, Select, Textarea } from "../../components/ui";
import { SheepPhoto } from "../../components/SheepPhoto";
import { BreedingBadge, DueBadge, SheepStatusBadge, SexDot } from "../../components/StatusBadge";
import { BackButton } from "../../components/BackButton";
import { ConfirmDialog } from "../../components/ConfirmDialog";
import { ageLabel, breedingStatusLabels, formatDate, formatDateTime, sexLabels, sheepStatusLabels, todayString } from "../../lib/format";

export function SheepDetailPage() {
  const { id } = useParams<{ id: string }>();
  const queryClient = useQueryClient();
  const fileInput = useRef<HTMLInputElement>(null);
  const [photoError, setPhotoError] = useState<string | null>(null);
  const [pendingDelete, setPendingDelete] = useState<string | null>(null);
  const [statusOpen, setStatusOpen] = useState(false);
  const [status, setStatus] = useState<Exclude<SheepStatus, "active">>("sold");
  const [changedDate, setChangedDate] = useState(todayString());
  const [statusNotes, setStatusNotes] = useState("");
  const [salePrice, setSalePrice] = useState("");
  const [saleWeight, setSaleWeight] = useState("");
  const [statusFields, setStatusFields] = useState<Record<string, string>>({});
  const [force, setForce] = useState(false);
  const [blocking, setBlocking] = useState<BreedingSummary[]>([]);
  const [statusError, setStatusError] = useState<string | null>(null);

  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ["sheep", id],
    queryFn: () => api.getSheep(id!),
    enabled: Boolean(id),
  });
  const { data: economics } = useQuery({
    queryKey: ["economics", "sheep", id],
    queryFn: () => api.getSheepEconomics(id!),
    enabled: Boolean(id),
  });

  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: ["sheep"] });
    void queryClient.invalidateQueries({ queryKey: ["dashboard"] });
    void queryClient.invalidateQueries({ queryKey: ["breeding"] });
    void queryClient.invalidateQueries({ queryKey: ["birth"] });
    void queryClient.invalidateQueries({ queryKey: ["calendar"] });
    void queryClient.invalidateQueries({ queryKey: ["economics"] });
  };

  const upload = useMutation({
    mutationFn: async (file: File) => {
      const known = (queryClient.getQueryData<SheepDetail>(["sheep", id])?.photos ?? []).map((photo) => photo.id);
      try {
        return await api.uploadPhoto(id!, file);
      } catch (err) {
        // A lost response can hide a photo the server already stored.
        const landed = await api.findUploadedPhoto(id!, file, known);
        if (landed) return landed;
        throw err;
      }
    },
    onSuccess: () => {
      setPhotoError(null);
      invalidate();
    },
    onError: (err) => setPhotoError(err instanceof ApiError ? err.message : "照片上传失败"),
  });
  const setCurrent = useMutation({
    mutationFn: (photoId: string) => api.setCurrentPhoto(id!, photoId),
    onSuccess: invalidate,
    onError: (err) => setPhotoError(err instanceof ApiError ? err.message : "操作失败"),
  });
  const removePhoto = useMutation({
    mutationFn: (photoId: string) => api.deletePhoto(id!, photoId),
    onSuccess: () => {
      setPendingDelete(null);
      invalidate();
    },
    onError: (err) => {
      setPendingDelete(null);
      setPhotoError(err instanceof ApiError ? err.message : "删除照片失败");
    },
  });
  const changeStatus = useMutation({
    mutationFn: () =>
      api.changeSheepStatus(id!, {
        status,
        changed_date: changedDate,
        notes: statusNotes.trim(),
        force,
        ...(status === "sold" ? { sale_price: salePrice.trim(), sale_weight_jin: saleWeight.trim() } : {}),
      }),
    onSuccess: () => {
      setStatusOpen(false);
      setBlocking([]);
      setForce(false);
      setStatusError(null);
      setStatusFields({});
      setSalePrice("");
      setSaleWeight("");
      invalidate();
    },
    onError: (err) => {
      if (err instanceof ApiError && err.code === "active_breeding_records") {
        const details = err.details as { records?: BreedingSummary[] } | undefined;
        setBlocking(details?.records ?? []);
        setStatusError("仍有未完成的配种记录，请先处理或勾选强制变更。");
        return;
      }
      if (err instanceof ApiError) {
        setStatusFields(err.fields ?? {});
        setStatusError(err.message);
        return;
      }
      setStatusError("状态变更失败");
    },
  });

  if (isLoading) return <PageLoading label="正在加载羊只档案" />;
  if (isError) return <ErrorState title="羊只档案加载失败" description={error instanceof Error ? error.message : undefined} onRetry={() => void refetch()} />;
  if (!data) return <ErrorState title="羊只不存在" description="档案不存在。" />;

  const active = data.active_breeding;
  const currentPhoto = data.photos.find((photo) => photo.is_current) ?? null;

  return (
    <div className="space-y-4">
      <PageHeader
        title={data.sheep_code}
        subtitle={data.name || "未命名"}
        back={<BackButton fallback="/sheep" label="返回羊群" />}
        action={<LinkButton to={`/sheep/${data.id}/edit`} size="sm" variant="secondary"><Pencil className="h-4 w-4" /> 编辑</LinkButton>}
      />

      <Card>
        <div className="flex gap-4">
          <SheepPhoto photoId={currentPhoto?.id} className="h-24 w-24 shrink-0 rounded-2xl sm:h-28 sm:w-28" />
          <div className="min-w-0 flex-1">
            <div className="flex flex-wrap items-center gap-2">
              <SheepStatusBadge status={data.status} />
              <span className="inline-flex items-center gap-1 text-sm text-ink-soft">
                <SexDot sex={data.sex} /> {sexLabels[data.sex]}
              </span>
            </div>
            <dl className="mt-2 grid grid-cols-2 gap-x-3 gap-y-1 text-sm">
              <div>
                <dt className="text-xs text-muted">出生日期</dt>
                <dd className="text-ink">{formatDate(data.birth_date)}</dd>
              </div>
              <div>
                <dt className="text-xs text-muted">年龄</dt>
                <dd className="text-ink">{ageLabel(data.birth_date)}</dd>
              </div>
              <div>
                <dt className="text-xs text-muted">品种</dt>
                <dd className="text-ink">{data.breed || "—"}</dd>
              </div>
              <div>
                <dt className="text-xs text-muted">创建时间</dt>
                <dd className="text-ink">{formatDate(data.created_at)}</dd>
              </div>
              <div>
                <dt className="text-xs text-muted">最近更新</dt>
                <dd className="text-ink">{formatDate(data.updated_at)}</dd>
              </div>
            </dl>
          </div>
        </div>
        {data.notes && <p className="mt-3 rounded-xl bg-subtle px-3 py-2 text-sm text-ink-soft">{data.notes}</p>}

        <div className="mt-3 flex flex-wrap gap-2">
          <input
            ref={fileInput}
            type="file"
            accept=".jpg,.jpeg,.heic,.heif,.png,.webp,.gif,.bmp,.tif,.tiff,image/jpeg,image/heic,image/heif,image/png,image/webp,image/gif,image/bmp,image/tiff"
            className="hidden"
            onChange={(event) => {
              const file = event.target.files?.[0];
              if (file) upload.mutate(file);
              event.target.value = "";
            }}
          />
          <Button size="sm" variant="secondary" loading={upload.isPending} onClick={() => fileInput.current?.click()}>
            <Camera className="h-4 w-4" /> {currentPhoto ? "更换照片" : "上传照片"}
          </Button>
          {data.status === "active" && (
            <Button
              size="sm"
              variant="secondary"
              onClick={() => {
                setStatusOpen(true);
                setStatus("sold");
                setChangedDate(todayString());
                setStatusNotes("");
                setSalePrice("");
                setSaleWeight("");
                setStatusFields({});
                setForce(false);
                setBlocking([]);
                setStatusError(null);
              }}
            >
              变更状态
            </Button>
          )}
          {data.sex === "female" && data.status === "active" && (
            <LinkButton to={`/breeding/new?sheep_id=${data.id}`} size="sm">登记配种</LinkButton>
          )}
        </div>
        <ErrorNotice message={photoError} />
      </Card>

      <Card>
        <CardTitle action={<Link to={`/economics/transactions?sheep_id=${data.id}`} className="text-sm text-brand-700">收支明细</Link>}>
          <span className="flex items-center gap-1.5"><Wallet className="h-4 w-4 text-brand-600" /> 经济核算</span>
        </CardTitle>
        {economics ? (
          <>
            <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
              <div className="rounded-xl bg-subtle px-3 py-2">
                <p className="text-[11px] text-muted">资产账面价值</p>
                <p className="mt-0.5 text-sm font-semibold tabular-nums text-ink">{economics.book_value} 元</p>
              </div>
              <div className="rounded-xl bg-subtle px-3 py-2">
                <p className="text-[11px] text-muted">预计销售价值</p>
                <p className="mt-0.5 text-sm font-semibold tabular-nums text-ink">{economics.estimated_sale_value ? `${economics.estimated_sale_value} 元` : "未评估"}</p>
              </div>
              <div className="rounded-xl bg-subtle px-3 py-2">
                <p className="text-[11px] text-muted">累计成本 / 收入</p>
                <p className="mt-0.5 text-sm font-semibold tabular-nums text-ink">{economics.total_cost} / {economics.total_revenue}</p>
              </div>
              <div className="rounded-xl bg-subtle px-3 py-2">
                <p className="text-[11px] text-muted">净利润</p>
                <p className={`mt-0.5 text-sm font-semibold tabular-nums ${economics.net_profit.startsWith("-") ? "text-danger-ink" : "text-brand-700"}`}>{economics.net_profit} 元</p>
              </div>
            </div>
          </>
        ) : (
          <p className="text-sm text-muted">正在读取经济数据…</p>
        )}
        <div className="mt-3 flex flex-wrap gap-2">
          <LinkButton to={`/economics/transactions/new?type=expense&sheep_id=${data.id}`} size="sm" variant="secondary">记支出</LinkButton>
          <LinkButton to={`/economics/transactions/new?type=revenue&sheep_id=${data.id}`} size="sm" variant="secondary">记收入</LinkButton>
          <LinkButton to={`/economics/valuations?sheep_id=${data.id}`} size="sm" variant="secondary">资产估值</LinkButton>
        </div>
      </Card>

      {active && (
        <Card className="border-brand-200">
          <CardTitle>当前繁殖 / 预产</CardTitle>
          <div className="flex flex-wrap items-center gap-2">
            <BreedingBadge status={active.status} />
            <DueBadge bucket={active.bucket} daysUntil={active.days_until} />
            <span className="text-sm text-ink-soft">预产 {formatDate(active.due_date)}</span>
          </div>
          <p className="mt-1 text-xs text-muted">
            配种 {formatDate(active.mating_date)} · 妊娠 {active.gestation_days} 天
            {active.due_date_adjusted ? " · 已人工调整预产期" : ""}
          </p>
          <div className="mt-3 flex flex-wrap gap-2">
            <LinkButton to={`/breeding/${active.id}`} size="sm" variant="secondary">查看记录</LinkButton>
            <LinkButton to={`/birth/new?breeding_id=${active.id}`} size="sm">登记生产</LinkButton>
          </div>
        </Card>
      )}

      <Card>
        <CardTitle action={<Link to={`/breeding?sheep_id=${data.id}`} className="text-sm text-brand-700">全部</Link>}>
          配种历史
        </CardTitle>
        {data.breeding_records.length === 0 ? (
          <p className="text-sm text-muted">还没有配种记录。</p>
        ) : (
          <ul className="divide-y divide-line-subtle">
            {data.breeding_records.map((record) => (
              <li key={record.id} className="flex items-center justify-between gap-2 py-2.5">
                <Link to={`/breeding/${record.id}`} className="min-w-0">
                  <p className="text-sm font-medium text-ink">
                    配种 {formatDate(record.mating_date)} · 预产 {formatDate(record.due_date)}
                  </p>
                  <p className="text-xs text-muted">{breedingStatusLabels[record.status]}</p>
                </Link>
                <BreedingBadge status={record.status} />
              </li>
            ))}
          </ul>
        )}
      </Card>

      <Card>
        <CardTitle action={<Link to={`/births?sheep_id=${data.id}`} className="text-sm text-brand-700">全部</Link>}>
          生产历史
        </CardTitle>
        {data.birth_records.length === 0 ? (
          <p className="text-sm text-muted">还没有生产记录。</p>
        ) : (
          <ul className="divide-y divide-line-subtle">
            {data.birth_records.map((record) => (
              <li key={record.id} className="py-2.5">
                <Link to={`/births/${record.id}`} className="text-sm font-medium text-ink">
                  {formatDate(record.actual_birth_date)} · 产羔 {record.total_lambs} 只（存活 {record.live_lambs}）
                </Link>
              </li>
            ))}
          </ul>
        )}
      </Card>

      <Card>
        <CardTitle>状态历史</CardTitle>
        {data.status_history.length === 0 ? (
          <p className="text-sm text-muted">{`当前状态：${sheepStatusLabels[data.status]}`}</p>
        ) : (
          <ul className="space-y-2">
            {data.status_history.map((change, index) => (
              <li key={`${change.changed_at}-${index}`} className="text-sm text-ink-soft">
                {formatDate(change.changed_at)}：{sheepStatusLabels[change.previous_status as keyof typeof sheepStatusLabels] ?? change.previous_status}
                {" → "}
                {sheepStatusLabels[change.new_status as keyof typeof sheepStatusLabels] ?? change.new_status}
                {change.notes && <span className="text-muted">（{change.notes}）</span>}
              </li>
            ))}
          </ul>
        )}
      </Card>

      <Card>
        <CardTitle>照片历史</CardTitle>
        {data.photos.length === 0 ? (
          <p className="text-sm text-muted">还没有照片。</p>
        ) : (
          <div className="-mx-1 flex gap-2 overflow-x-auto px-1 pb-1">
            {data.photos.map((photo) => (
              <div key={photo.id} className="w-32 shrink-0">
                <div className="relative">
                  <SheepPhoto photoId={photo.id} className="h-32 w-32 rounded-xl" />
                  {photo.is_current && (
                    <span className="absolute left-1 top-1 rounded-full bg-primary px-1.5 py-0.5 text-[10px] text-on-primary">
                      当前
                    </span>
                  )}
                </div>
                <p className="mt-1 truncate text-[10px] text-muted">{formatDateTime(photo.uploaded_at)}</p>
                <div className="mt-1 flex gap-1">
                  {!photo.is_current && (
                    <button
                      type="button"
                      className="flex h-8 w-8 items-center justify-center rounded-lg text-muted transition-colors hover:bg-sunken hover:text-ink disabled:opacity-50"
                      title="设为当前照片"
                      aria-label="设为当前照片"
                      disabled={setCurrent.isPending}
                      onClick={() => setCurrent.mutate(photo.id)}
                    >
                      <RefreshCcw className="h-4 w-4" />
                    </button>
                  )}
                  <button
                    type="button"
                    className="flex h-8 w-8 items-center justify-center rounded-lg text-danger-ink transition-colors hover:bg-danger-soft disabled:opacity-50"
                    title="删除照片"
                    aria-label="删除照片"
                    disabled={removePhoto.isPending}
                    onClick={() => setPendingDelete(photo.id)}
                  >
                    <Trash2 className="h-4 w-4" />
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}
      </Card>

      <ConfirmDialog
        open={pendingDelete !== null}
        title="删除照片"
        destructive
        confirmText="删除"
        loading={removePhoto.isPending}
        onClose={() => setPendingDelete(null)}
        onConfirm={() => pendingDelete && removePhoto.mutate(pendingDelete)}
      >
        删除后无法恢复，确认删除？
      </ConfirmDialog>

      <Modal
        open={statusOpen}
        title="变更羊只状态"
        onClose={() => { if (!changeStatus.isPending) setStatusOpen(false); }}
        dismissible={!changeStatus.isPending}
        footer={
          <>
            <Button variant="secondary" size="sm" onClick={() => { if (!changeStatus.isPending) setStatusOpen(false); }} disabled={changeStatus.isPending}>
              取消
            </Button>
            <Button
              size="sm"
              loading={changeStatus.isPending}
              disabled={!changedDate || (status === "sold" && (!salePrice.trim() || !saleWeight.trim()))}
              onClick={() => changeStatus.mutate()}
            >
              确认变更
            </Button>
          </>
        }
      >
        <div className="space-y-3">
          <p className="text-sm text-ink-soft">变更后移出日常提醒，历史记录保留。</p>
          <Field label="新状态" required>
            <Select value={status} onChange={(event) => setStatus(event.target.value as Exclude<SheepStatus, "active">)} disabled={changeStatus.isPending}>
              <option value="sold">已出售</option>
              <option value="deceased">已死亡</option>
              <option value="culled">已淘汰</option>
            </Select>
          </Field>
          <Field label="发生日期" required>
            <Input type="date" max={todayString()} value={changedDate} onChange={(event) => setChangedDate(event.target.value)} required disabled={changeStatus.isPending} />
          </Field>
          {status === "sold" && (
            <>
              <div className="grid grid-cols-2 gap-3">
                <Field label="售价（元）" required error={statusFields.sale_price}>
                  <Input value={salePrice} onChange={(event) => setSalePrice(event.target.value)} inputMode="decimal" placeholder="例如 1500.00" disabled={changeStatus.isPending} />
                </Field>
                <Field label="体重（斤）" required error={statusFields.sale_weight_jin}>
                  <Input value={saleWeight} onChange={(event) => setSaleWeight(event.target.value)} inputMode="decimal" placeholder="例如 120.5" disabled={changeStatus.isPending} />
                </Field>
              </div>
              <p className="rounded-xl bg-brand-50 px-3 py-2 text-xs leading-5 text-brand-800">
                确认后自动登记销售收入并核销账面价值。
              </p>
            </>
          )}
          <Field label="原因 / 备注">
            <Textarea value={statusNotes} onChange={(event) => setStatusNotes(event.target.value)} />
          </Field>
          {blocking.length > 0 && (
            <div className="rounded-xl bg-warn-soft p-3 text-sm text-warn-ink">
              <p className="font-medium">存在未结束的配种记录：</p>
              <ul className="mt-1 list-disc pl-5">
                {blocking.map((record) => (
                  <li key={record.id}>
                    配种 {formatDate(record.mating_date)}，预产 {formatDate(record.due_date)}（
                    {breedingStatusLabels[record.status]}）
                  </li>
                ))}
              </ul>
              <label className="mt-2 flex items-center gap-2">
                <input type="checkbox" className="h-4 w-4 accent-primary" checked={force} onChange={(event) => setForce(event.target.checked)} />
                仍要变更
              </label>
            </div>
          )}
          <ErrorNotice message={statusError} />
        </div>
      </Modal>
    </div>
  );
}
