import { useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { ChevronLeft, ChevronRight } from "lucide-react";
import { useQuery } from "@tanstack/react-query";
import * as api from "../../lib/api/client";
import type { CalendarEvent } from "../../lib/api/types";
import { Badge, Button, Card, PageHeader, Spinner, cn } from "../../components/ui";
import { currentMonth, todayString, weekdayLabel } from "../../lib/format";

const typeLabels: Record<CalendarEvent["type"], string> = {
  due_pending: "待确认预产",
  due_confirmed: "已确认预产",
  birth: "实际生产",
};

const typeTones: Record<CalendarEvent["type"], string> = {
  due_pending: "bg-amber-500",
  due_confirmed: "bg-sky-500",
  birth: "bg-emerald-500",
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
  const [month, setMonth] = useState(currentMonth());
  const [selected, setSelected] = useState(today.startsWith(currentMonth()) ? today : `${month}-01`);
  const { data, isLoading } = useQuery({ queryKey: ["calendar", month], queryFn: () => api.calendarMonth(month) });

  const cells = useMemo(() => {
    const [year, m] = month.split("-").map(Number);
    const first = new Date(Date.UTC(year, m - 1, 1));
    const offset = (first.getUTCDay() + 6) % 7;
    const total = new Date(Date.UTC(year, m, 0)).getUTCDate();
    const list: Array<string | null> = Array.from({ length: offset }, () => null);
    for (let day = 1; day <= total; day += 1) {
      list.push(`${month}-${String(day).padStart(2, "0")}`);
    }
    return list;
  }, [month]);

  function goToMonth(next: string) {
    setMonth(next);
    setSelected(next === currentMonth() ? todayString() : `${next}-01`);
  }

  const events = data?.days[selected] ?? [];

  return (
    <div className="space-y-4">
      <PageHeader title="繁殖日历" subtitle="预产计划与实际生产" />

      <Card>
        <div className="mb-3 flex items-center justify-between">
          <Button size="sm" variant="ghost" onClick={() => goToMonth(shiftMonth(month, -1))} aria-label="上个月">
            <ChevronLeft className="h-5 w-5" />
          </Button>
          <div className="text-center">
            <p className="text-base font-semibold text-slate-900">{monthLabel(month)}</p>
            <button type="button" className="text-xs text-emerald-700 underline" onClick={() => goToMonth(currentMonth())}>
              回到今天
            </button>
          </div>
          <Button size="sm" variant="ghost" onClick={() => goToMonth(shiftMonth(month, 1))} aria-label="下个月">
            <ChevronRight className="h-5 w-5" />
          </Button>
        </div>

        <div className="grid grid-cols-7 gap-1 text-center text-xs text-slate-500">
          {["一", "二", "三", "四", "五", "六", "日"].map((day) => (
            <div key={day} className="py-1">
              {day}
            </div>
          ))}
        </div>

        {isLoading ? (
          <div className="flex justify-center py-10 text-emerald-700">
            <Spinner />
          </div>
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
                  onClick={() => setSelected(date)}
                  className={cn(
                    "flex h-12 flex-col items-center justify-start rounded-lg pt-1 text-sm transition-colors",
                    isSelected ? "bg-emerald-700 text-white" : isToday ? "bg-emerald-50 text-emerald-800" : "hover:bg-slate-100",
                  )}
                >
                  <span className={cn("font-medium", isSelected && "text-white")}>{Number(date.slice(8))}</span>
                  <span className="mt-1 flex gap-0.5">
                    {dayEvents.slice(0, 3).map((event, eventIndex) => (
                      <span
                        key={`${event.type}-${eventIndex}`}
                        className={cn("h-1.5 w-1.5 rounded-full", isSelected ? "bg-white/80" : typeTones[event.type])}
                      />
                    ))}
                  </span>
                </button>
              );
            })}
          </div>
        )}

        <div className="mt-3 flex flex-wrap gap-3 text-xs text-slate-500">
          <span className="inline-flex items-center gap-1"><span className="h-1.5 w-1.5 rounded-full bg-amber-500" /> 待确认预产</span>
          <span className="inline-flex items-center gap-1"><span className="h-1.5 w-1.5 rounded-full bg-sky-500" /> 已确认预产</span>
          <span className="inline-flex items-center gap-1"><span className="h-1.5 w-1.5 rounded-full bg-emerald-500" /> 实际生产</span>
        </div>
      </Card>

      <Card>
        <div className="mb-2 flex items-center justify-between">
          <h2 className="text-base font-semibold text-slate-900">
            {selected} · {weekdayLabel(selected)}
          </h2>
          <span className="text-xs text-slate-500">{events.length} 条</span>
        </div>
        {events.length === 0 ? (
          <p className="text-sm text-slate-500">这一天没有预产或生产记录。</p>
        ) : (
          <ul className="divide-y divide-slate-100">
            {events.map((event) => (
              <li key={`${event.type}-${event.id}`} className="flex items-center justify-between gap-2 py-2.5">
                <div className="min-w-0">
                  <p className="text-sm font-medium text-slate-800">
                    {event.sheep_code} {event.name}
                  </p>
                  <p className="text-xs text-slate-500">{typeLabels[event.type]}</p>
                </div>
                <Link to={event.type === "birth" ? `/births/${event.id}` : `/breeding/${event.id}`}>
                  <Badge tone={event.type === "birth" ? "emerald" : event.type === "due_confirmed" ? "sky" : "amber"}>
                    查看
                  </Badge>
                </Link>
              </li>
            ))}
          </ul>
        )}
      </Card>
    </div>
  );
}
