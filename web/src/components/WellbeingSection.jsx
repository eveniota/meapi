import { useState, useEffect, useMemo } from "react";
import { Clock, TrendingUp, Monitor, Globe } from "lucide-react";
import { fetchWellbeingSummary, fetchWellbeingDay } from "../services/api";

const FILTER_GROUPS = [
  { id: "all", label: "All" },
  { id: "desktop", label: "Desktop" },
  { id: "mobile", label: "Mobile" },
];

const SOURCE_LABELS = {
  firefox: "desktop",
  "firefox-desktop": "desktop",
  "firefox-mobile": "mobile web",
  android: "android",
};

function getLocalDateStr(dateObj = new Date()) {
  const y = dateObj.getFullYear();
  const m = String(dateObj.getMonth() + 1).padStart(2, "0");
  const d = String(dateObj.getDate()).padStart(2, "0");
  return `${y}-${m}-${d}`;
}

function getLast30Dates() {
  const dates = [];
  const today = new Date();
  for (let i = 29; i >= 0; i--) {
    const d = new Date(today);
    d.setDate(today.getDate() - i);
    dates.push(getLocalDateStr(d));
  }
  return dates;
}

function formatDuration(totalSeconds) {
  if (!totalSeconds || totalSeconds <= 0) return "0s";
  if (totalSeconds < 60) return `${totalSeconds}s`;
  const hours = Math.floor(totalSeconds / 3600);
  const minutes = Math.floor((totalSeconds % 3600) / 60);

  if (hours > 0 && minutes > 0) return `${hours}h ${minutes}m`;
  if (hours > 0) return `${hours}h`;
  return `${minutes}m`;
}

export default function WellbeingSection() {
  const todayStr = getLocalDateStr();
  const last30Dates = useMemo(() => getLast30Dates(), []);
  const [group, setGroup] = useState("all");
  const [dailyTotals, setDailyTotals] = useState([]);
  const [selectedDate, setSelectedDate] = useState(todayStr);
  const [dayDetail, setDayDetail] = useState({ domains: [], hours: [] });
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    let active = true;

    async function loadSummary() {
      try {
        const data = await fetchWellbeingSummary(group);
        if (active) {
          setDailyTotals(data.daily_totals || []);
        }
      } catch (err) {
        console.warn("Could not load wellbeing summary:", err);
      } finally {
        if (active) setIsLoading(false);
      }
    }

    loadSummary();
    const interval = setInterval(loadSummary, 30000);
    return () => {
      active = false;
      clearInterval(interval);
    };
  }, [group]);

  useEffect(() => {
    let active = true;

    async function loadDayDetail() {
      try {
        const data = await fetchWellbeingDay(selectedDate, group);
        if (active) {
          setDayDetail({
            domains: data.domains || [],
            hours: data.hours || [],
          });
        }
      } catch (err) {
        console.warn("Could not load day breakdown:", err);
      }
    }

    loadDayDetail();
    const interval = setInterval(loadDayDetail, 30000);
    return () => {
      active = false;
      clearInterval(interval);
    };
  }, [selectedDate, group]);

  const dailyMap = useMemo(() => {
    const map = {};
    for (const d of dailyTotals) {
      map[d.date] = d.total_sec;
    }
    return map;
  }, [dailyTotals]);

  const chartDays = last30Dates.map((date) => ({
    date,
    total_sec: dailyMap[date] || 0,
  }));

  const todayTotalSec = dailyMap[todayStr] || 0;
  const activeDays = dailyTotals.filter((d) => d.total_sec > 0);
  const totalTrackedSec = activeDays.reduce((sum, d) => sum + d.total_sec, 0);
  const avgDailySec =
    activeDays.length > 0 ? Math.round(totalTrackedSec / activeDays.length) : 0;

  const maxDaySec = Math.max(...chartDays.map((d) => d.total_sec), 60);
  const maxHourSec = Math.max(...dayDetail.hours.map((h) => h.total_sec), 60);
  const selectedTotalSec = dayDetail.domains.reduce((sum, d) => sum + d.total_sec, 0);

  return (
    <section className="bg-zinc-900/60 border border-zinc-800 rounded-xl p-5 mb-6 space-y-6">
      <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-3">
        <div className="flex items-center gap-2.5">
          <div className="p-2 bg-indigo-500/10 text-indigo-400 rounded-lg border border-indigo-500/20">
            <Monitor className="w-5 h-5" />
          </div>
          <div>
            <h2 className="text-base font-semibold text-zinc-100">Digital Wellbeing</h2>
            <p className="text-xs text-zinc-400">Click any day bar to inspect websites &amp; hours</p>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-3 text-xs">
          <div className="flex bg-zinc-950 border border-zinc-800 rounded-lg p-0.5">
            {FILTER_GROUPS.map((item) => (
              <button
                key={item.id}
                type="button"
                onClick={() => setGroup(item.id)}
                className={`px-2.5 py-1 rounded-md transition-colors cursor-pointer ${
                  group === item.id
                    ? "bg-indigo-600 text-white"
                    : "text-zinc-400 hover:text-zinc-200"
                }`}
              >
                {item.label}
              </button>
            ))}
          </div>

          <div className="flex items-center gap-1.5 bg-zinc-800/60 px-3 py-1.5 rounded-lg border border-zinc-700/60">
            <Clock className="w-3.5 h-3.5 text-indigo-400" />
            <span className="text-zinc-400">Today:</span>
            <span className="font-semibold text-zinc-100">{formatDuration(todayTotalSec)}</span>
          </div>
          <div className="flex items-center gap-1.5 bg-zinc-800/60 px-3 py-1.5 rounded-lg border border-zinc-700/60">
            <TrendingUp className="w-3.5 h-3.5 text-emerald-400" />
            <span className="text-zinc-400">Daily Avg:</span>
            <span className="font-semibold text-zinc-100">{formatDuration(avgDailySec)}</span>
          </div>
        </div>
      </div>

      <div>
        <div className="text-xs font-medium text-zinc-400 mb-3 flex justify-between">
          <span>Daily Screen Time (Past 30 Days)</span>
          <span>Peak: {formatDuration(maxDaySec)}</span>
        </div>

        {isLoading ? (
          <div className="h-28 flex items-center justify-center text-xs text-zinc-500">
            Loading activity data...
          </div>
        ) : (
          <div className="h-32 flex items-end gap-1 pt-4 pb-1 px-1 border-b border-zinc-800/80">
            {chartDays.map((day) => {
              const isSelected = day.date === selectedDate;
              const isToday = day.date === todayStr;
              const heightPct =
                day.total_sec > 0 ? Math.max(Math.round((day.total_sec / maxDaySec) * 100), 6) : 2;

              return (
                <button
                  key={day.date}
                  type="button"
                  onClick={() => setSelectedDate(day.date)}
                  className="flex-1 flex flex-col items-center group relative h-full justify-end cursor-pointer"
                >
                  <div className="absolute -top-9 opacity-0 group-hover:opacity-100 transition-opacity bg-zinc-800 text-zinc-200 text-[10px] px-2 py-1 rounded shadow-lg pointer-events-none whitespace-nowrap z-10 border border-zinc-700">
                    <span className="font-semibold">{day.date}</span>: {formatDuration(day.total_sec)}
                  </div>
                  <div
                    style={{ height: `${heightPct}%` }}
                    className={`w-full max-w-6 rounded-t transition-all duration-300 ${
                      day.total_sec === 0
                        ? isSelected
                          ? "bg-indigo-500/40"
                          : "bg-zinc-800/70"
                        : isSelected
                          ? "bg-indigo-500 shadow-[0_0_10px_rgba(99,102,241,0.5)]"
                          : isToday
                            ? "bg-indigo-500/60 group-hover:bg-indigo-400"
                            : "bg-zinc-700 group-hover:bg-zinc-500"
                    }`}
                  ></div>
                </button>
              );
            })}
          </div>
        )}
        <div className="flex justify-between text-[10px] text-zinc-500 mt-1 px-1">
          <span>{last30Dates[0]}</span>
          <span>Today</span>
        </div>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-6 pt-2 border-t border-zinc-800/80">
        <div>
          <div className="flex justify-between items-center text-xs font-medium text-zinc-400 mb-3">
            <span className="flex items-center gap-1.5">
              <Globe className="w-3.5 h-3.5 text-indigo-400" />
              Apps &amp; Websites ({selectedDate === todayStr ? "Today" : selectedDate})
            </span>
            <span>{formatDuration(selectedTotalSec)}</span>
          </div>

          {dayDetail.domains.length === 0 ? (
            <p className="text-xs text-zinc-500 py-6 text-center border border-dashed border-zinc-800 rounded-lg">
              No activity logged for {selectedDate}.
            </p>
          ) : (
            <ul className="space-y-3 max-h-60 overflow-y-auto pr-1">
              {dayDetail.domains.map((item) => {
                const pct =
                  selectedTotalSec > 0 ? Math.round((item.total_sec / selectedTotalSec) * 100) : 0;
                return (
                  <li key={`${item.source}:${item.domain}`} className="space-y-1">
                    <div className="flex justify-between text-xs gap-2">
                      <span className="flex items-center gap-1.5 min-w-0">
                        <span className="text-zinc-200 truncate" title={item.domain}>
                          {item.domain}
                        </span>
                        {group === "all" && (
                          <span className="text-[10px] px-1.5 py-0.5 rounded bg-zinc-800 text-zinc-400 shrink-0">
                            {SOURCE_LABELS[item.source] || item.source}
                          </span>
                        )}
                      </span>
                      <span className="text-zinc-400 tabular-nums shrink-0">
                        {formatDuration(item.total_sec)} ({pct}%)
                      </span>
                    </div>
                    <div className="h-1.5 bg-zinc-800 rounded-full overflow-hidden">
                      <div
                        style={{ width: `${Math.max(pct, 2)}%` }}
                        className="h-full bg-indigo-500 rounded-full transition-all duration-300"
                      ></div>
                    </div>
                  </li>
                );
              })}
            </ul>
          )}
        </div>

        <div>
          <div className="flex justify-between items-center text-xs font-medium text-zinc-400 mb-3">
            <span>Hourly Breakdown (0–23h)</span>
            <span>Peak: {formatDuration(maxHourSec)}</span>
          </div>

          <div className="h-28 flex items-end gap-0.5 pt-4 pb-1 border-b border-zinc-800/80">
            {dayDetail.hours.map((h) => {
              const heightPct =
                h.total_sec > 0 ? Math.max(Math.round((h.total_sec / maxHourSec) * 100), 6) : 0;
              return (
                <div
                  key={h.hour}
                  className="flex-1 flex flex-col items-center group relative h-full justify-end"
                >
                  <div className="absolute -top-9 opacity-0 group-hover:opacity-100 transition-opacity bg-zinc-800 text-zinc-200 text-[10px] px-1.5 py-0.5 rounded shadow-lg pointer-events-none whitespace-nowrap z-10 border border-zinc-700">
                    {String(h.hour).padStart(2, "0")}:00 — {formatDuration(h.total_sec)}
                  </div>
                  <div
                    style={{ height: `${heightPct}%` }}
                    className="w-full rounded-t bg-emerald-500/80 group-hover:bg-emerald-400 transition-all"
                  ></div>
                </div>
              );
            })}
          </div>
          <div className="flex justify-between text-[10px] text-zinc-500 mt-1">
            <span>00h</span>
            <span>06h</span>
            <span>12h</span>
            <span>18h</span>
            <span>23h</span>
          </div>
        </div>
      </div>
    </section>
  );
}
