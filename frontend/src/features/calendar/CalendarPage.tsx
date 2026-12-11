import { useMemo } from "react";
import { useSearchParams } from "react-router-dom";
import { ChevronLeft, ChevronRight, CalendarDays } from "lucide-react";
import { useQuery } from "@tanstack/react-query";
import * as api from "../../lib/api/client";
import type { CalendarEvent } from "../../lib/api/types";
import { Badge, Button, Card, EmptyState, ErrorState, LinkButton, PageHeader, Skeleton, cn } from "../../components/ui";
import { currentMonth, todayString, weekdayLabel } from "../../lib/format";

const typeLabels: Record<CalendarEvent["type"], string> = {
  due_pending: "待确认预产",
  due_confirmed: "已确认预产",
  birth: "实际生产",
};

const typeTones: Record<CalendarEvent["type"], string> = {
  due_pending: "bg-amber-500",
  due_confirmed: "bg-sky-500",
  birth: "bg-brand-500",
};

function shiftMonth(month: string, delta: number): string {
  const [year, m] = month.split("-").map(Number);
  const date = new Date(Date.UTC(year, m - 1 + delta, 1));
  return date.toISOString().slice(0, 7);
}

function monthLabel(month: string): string {
  const [year, m] = month.split("-").map(Number);
  return `${year} 年 ${m} 月`;
}

export function CalendarPage() {
  const today = todayString();
  const thisMonth = currentMonth();
  const [params, setParams] = useSearchParams();
  const monthParam = params.get("month") ?? "";
  const month = /^\d{4}-(0[1-9]|1[0-2])$/.test(monthParam) ? monthParam : thisMonth;
  const selectedParam = params.get("date") ?? "";
  const selected = /^\d{4}-\d{2}-\d{2}$/.test(selectedParam) && selectedParam.startsWith(month)
    ? selectedParam
    : month === thisMonth ? today : `${month}-01`;
  const { data, isLoading, isError, error, refetch } = useQuery({ queryKey: ["calendar", month], queryFn: () => api.calendarMonth(month) });

  const cells = useMemo(() => {
    const [year, m] = month.split("-").map(Number);
    const first = new Date(Date.UTC(year, m - 1, 1));
    const offset = (first.getUTCDay() + 6) % 7;
    const total = new Date(Date.UTC(year, m, 0)).getUTCDate();
    const list: Array<string | null> = Array.from({ length: offset }, () => null);
    for (let day = 1; day <= total; day += 1) list.push(`${month}-${String(day).padStart(2, "0")}`);
    return list;
  }, [month]);

  function updateParams(nextMonth: string, nextDate: string) {
    setParams({ month: nextMonth, date: nextDate }, { replace: true });
  }

  function goToMonth(next: string) {
    updateParams(next, next === thisMonth ? today : `${next}-01`);
  }

  const events = data?.days[selected] ?? [];
  const monthEvents = data ? Object.values(data.days).reduce((sum, dayEvents) => sum + dayEvents.length, 0) : 0;

  return (
    <div className="space-y-4">
      <PageHeader eyebrow="BREEDING CALENDAR" title="繁殖日历" subtitle="在一张日历里安排预产与生产" />

      <Card>
        <div className="mb-4 flex items-center justify-between">
          <Button size="sm" variant="secondary" onClick={() => goToMonth(shiftMonth(month, -1))} aria-label="上个月" className="h-10 w-10 px-0"><ChevronLeft className="h-5 w-5" /></Button>
          <div className="text-center">
            <p className="text-base font-semibold text-stone-900">{monthLabel(month)}</p>
            <button type="button" className="mt-0.5 text-xs font-medium text-brand-700 hover:underline" onClick={() => goToMonth(thisMonth)}>回到今天</button>
          </div>
          <Button size="sm" variant="secondary" onClick={() => goToMonth(shiftMonth(month, 1))} aria-label="下个月" className="h-10 w-10 px-0"><ChevronRight className="h-5 w-5" /></Button>
        </div>

        <div className="mb-1 grid grid-cols-7 gap-1 text-center text-[11px] font-medium text-stone-400">
          {["一", "二", "三", "四", "五", "六", "日"].map((day) => <div key={day} className="py-1">{day}</div>)}
        </div>

        {isLoading ? (
          <div className="grid grid-cols-7 gap-1" role="status" aria-label="正在加载日历">
            {Array.from({ length: 35 }, (_, index) => <Skeleton key={index} className="h-12 sm:h-14" />)}
          </div>
        ) : isError ? (
          <ErrorState title="日历加载失败" description={error instanceof Error ? error.message : undefined} onRetry={() => void refetch()} />
        ) : (
          <div className="grid grid-cols-7 gap-1">
            {cells.map((date, index) => {
              if (!date) return <div key={`empty-${index}`} />;
              const dayEvents = data?.days[date] ?? [];
              const isToday = date === today;
              const isSelected = date === selected;
              return (
                <button
                  key={date}
                  type="button"
                  onClick={() => updateParams(month, date)}
                  aria-label={`${date} ${weekdayLabel(date)}，${dayEvents.length} 条记录`}
                  aria-pressed={isSelected}
                  aria-current={isToday ? "date" : undefined}
                  className={cn(
                    "relative flex h-12 flex-col items-center justify-start rounded-xl pt-1.5 text-sm transition-all sm:h-14",
                    isSelected ? "bg-brand-700 text-white shadow-sm" : isToday ? "bg-brand-50 text-brand-800 ring-1 ring-inset ring-brand-200" : "text-stone-600 hover:bg-stone-100",
                  )}
                >
                  <span className={cn("flex h-6 w-6 items-center justify-center rounded-full font-medium tabular-nums", isToday && !isSelected && "bg-brand-700 text-white")}>{Number(date.slice(8))}</span>
                  <span className="mt-1 flex h-1.5 gap-0.5">
                    {dayEvents.slice(0, 3).map((event, eventIndex) => (
                      <span key={`${event.type}-${eventIndex}`} className={cn("h-1.5 w-1.5 rounded-full", isSelected ? "bg-white/85" : typeTones[event.type])} />
                    ))}
                  </span>
                </button>
              );
            })}
          </div>
        )}

        <div className="mt-4 flex flex-wrap items-center justify-between gap-2 border-t border-stone-100 pt-3">
          <div className="flex flex-wrap gap-3 text-[11px] text-stone-500">
            <span className="inline-flex items-center gap-1"><span className="h-1.5 w-1.5 rounded-full bg-amber-500" /> 待确认预产</span>
            <span className="inline-flex items-center gap-1"><span className="h-1.5 w-1.5 rounded-full bg-sky-500" /> 已确认预产</span>
            <span className="inline-flex items-center gap-1"><span className="h-1.5 w-1.5 rounded-full bg-brand-500" /> 实际生产</span>
          </div>
          {data && <span className="text-[11px] text-stone-400">本月 {monthEvents} 条</span>}
        </div>
      </Card>

      <Card>
        <div className="mb-3 flex items-center justify-between">
          <h2 className="flex items-center gap-2 text-[15px] font-semibold text-stone-900">
            <CalendarDays className="h-4 w-4 text-brand-600" />
            {selected} · {weekdayLabel(selected)}
          </h2>
          <Badge tone="slate">{events.length} 条</Badge>
        </div>
        {isError ? (
          <p className="text-sm text-stone-500">日历数据暂不可用，请稍后重试。</p>
        ) : events.length === 0 ? (
          <EmptyState compact icon={CalendarDays} title="这一天没有安排" description="暂无预产或生产记录，可以查看其他日期。" />
        ) : (
          <ul className="divide-y divide-stone-100">
            {events.map((event) => (
              <li key={`${event.type}-${event.id}`} className="flex items-center justify-between gap-3 py-3 first:pt-0 last:pb-0">
                <div className="flex min-w-0 items-center gap-3">
                  <span className={cn("h-8 w-1 shrink-0 rounded-full", typeTones[event.type])} />
                  <div className="min-w-0">
                    <p className="truncate text-sm font-semibold text-stone-800">{event.sheep_code} {event.name || "未命名"}</p>
                    <p className="mt-0.5 text-xs text-stone-500">{typeLabels[event.type]}</p>
                  </div>
                </div>
                <LinkButton to={event.type === "birth" ? `/births/${event.id}` : `/breeding/${event.id}`} variant="ghost" size="sm">查看</LinkButton>
              </li>
            ))}
          </ul>
        )}
      </Card>
    </div>
  );
}
