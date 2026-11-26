import React, { useState, useEffect } from "react";
import { Clock, TrendingUp, Monitor } from "lucide-react";
import { fetchWellbeingSummary } from "../services/api";

function formatDuration(totalSeconds) {
  if (!totalSeconds || totalSeconds <= 0) return "0m";
  const hours = Math.floor(totalSeconds / 3600);
  const minutes = Math.floor((totalSeconds % 3600) / 60);

  if (hours > 0 && minutes > 0) return `${hours}h ${minutes}m`;
  if (hours > 0) return `${hours}h`;
  return `${minutes}m`;
}

export default function WellbeingSection() {
  const [dailyTotals, setDailyTotals] = useState([]);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    loadData();
    const interval = setInterval(loadData, 30000);
    return () => clearInterval(interval);
  }, []);

  async function loadData() {
    try {
      const data = await fetchWellbeingSummary();
      const sorted = (data.daily_totals || []).slice().reverse();
      setDailyTotals(sorted);
    } catch (err) {
      console.warn("Could not load wellbeing summary:", err);
    } finally {
      setIsLoading(false);
    }
  }

  const todayStr = new Date().toISOString().split("T")[0];
  const todayEntry = dailyTotals.find((d) => d.date === todayStr);
  const todayTotalSec = todayEntry ? todayEntry.total_sec : 0;

  const totalTrackedSec = dailyTotals.reduce((sum, d) => sum + d.total_sec, 0);
  const avgDailySec =
    dailyTotals.length > 0 ? Math.round(totalTrackedSec / dailyTotals.length) : 0;

  const maxDaySec = Math.max(...dailyTotals.map((d) => d.total_sec), 3600);

  return (
    <section className="bg-zinc-900/60 border border-zinc-800 rounded-xl p-5 mb-6">
      <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-2 mb-6">
        <div className="flex items-center gap-2.5">
          <div className="p-2 bg-indigo-500/10 text-indigo-400 rounded-lg border border-indigo-500/20">
            <Monitor className="w-5 h-5" />
          </div>
          <div>
            <h2 className="text-base font-semibold text-zinc-100">Digital Wellbeing</h2>
            <p className="text-xs text-zinc-400">30-day activity synced from Tyme</p>
          </div>
        </div>

        <div className="flex items-center gap-4 text-xs">
          <div className="flex items-center gap-1.5 bg-zinc-800/60 px-3 py-1.5 rounded-lg border border-zinc-750">
            <Clock className="w-3.5 h-3.5 text-indigo-400" />
            <span className="text-zinc-400">Today:</span>
            <span className="font-semibold text-zinc-100">{formatDuration(todayTotalSec)}</span>
          </div>

          <div className="flex items-center gap-1.5 bg-zinc-800/60 px-3 py-1.5 rounded-lg border border-zinc-750">
            <TrendingUp className="w-3.5 h-3.5 text-emerald-400" />
            <span className="text-zinc-400">Daily Avg:</span>
            <span className="font-semibold text-zinc-100">{formatDuration(avgDailySec)}</span>
          </div>
        </div>
      </div>

      <div className="mb-2">
        <div className="text-xs font-medium text-zinc-400 mb-3 flex justify-between">
          <span>Daily Screen Time (Past 30 Days)</span>
          <span>Peak: {formatDuration(maxDaySec)}</span>
        </div>

        {isLoading ? (
          <div className="h-28 flex items-center justify-center text-xs text-zinc-500">
            Loading activity data...
          </div>
        ) : dailyTotals.length === 0 ? (
          <div className="h-28 flex flex-col items-center justify-center text-xs text-zinc-500 border border-dashed border-zinc-800 rounded-lg">
            <span>No activity synced yet today.</span>
            <span className="text-[11px] text-zinc-600 mt-1">
              Browse with Tyme in Firefox to see your live bars!
            </span>
          </div>
        ) : (
          <div className="h-32 flex items-end gap-1.5 pt-4 pb-1 px-1 border-b border-zinc-800/80">
            {dailyTotals.map((day) => {
              const isToday = day.date === todayStr;
              const heightPct = Math.max(Math.round((day.total_sec / maxDaySec) * 100), 4);

              return (
                <div
                  key={day.date}
                  className="flex-1 flex flex-col items-center group relative h-full justify-end"
                >
                  <div className="absolute -top-10 opacity-0 group-hover:opacity-100 transition-opacity bg-zinc-800 text-zinc-200 text-[10px] px-2 py-1 rounded shadow-lg pointer-events-none whitespace-nowrap z-10 border border-zinc-700">
                    <span className="font-semibold">{day.date}</span>: {formatDuration(day.total_sec)}
                  </div>

                  <div
                    style={{ height: `${heightPct}%` }}
                    className={`w-full rounded-t transition-all duration-300 ${
                      isToday
                        ? "bg-indigo-500 group-hover:bg-indigo-400 shadow-[0_0_10px_rgba(99,102,241,0.5)]"
                        : "bg-zinc-700 group-hover:bg-zinc-500"
                    }`}
                  ></div>
                </div>
              );
            })}
          </div>
        )}

        <div className="flex justify-between items-center text-[10px] text-zinc-500 mt-2 px-1">
          <span>30 Days Ago</span>
          <div className="flex items-center gap-3">
            <span className="flex items-center gap-1">
              <span className="w-2 h-2 rounded-full bg-zinc-600"></span> Previous Days
            </span>
            <span className="flex items-center gap-1">
              <span className="w-2 h-2 rounded-full bg-indigo-500"></span> Today
            </span>
          </div>
          <span>Today</span>
        </div>
      </div>
    </section>
  );
}
