import { useState, useEffect } from "react";
import { Droplet, Bath } from "lucide-react";
import { fetchBathStatus, logBath, fetchHealth } from "../services/api";

export default function Header({ onLogout }) {
  const [bathStatus, setBathStatus] = useState(null);
  const [isServerOnline, setIsServerOnline] = useState(false);
  const [isLoggingBath, setIsLoggingBath] = useState(false);

  async function loadBath() {
    try {
      const data = await fetchBathStatus();
      setBathStatus(data);
    } catch {
      // Server offline
    }
  }

  useEffect(() => {
    let active = true;

    async function refresh() {
      const online = await fetchHealth();
      if (active) setIsServerOnline(online);
      try {
        const data = await fetchBathStatus();
        if (active) setBathStatus(data);
      } catch {
        // Server offline
      }
    }

    refresh();
    const interval = setInterval(refresh, 30000);
    return () => {
      active = false;
      clearInterval(interval);
    };
  }, []);

  async function handleLogBath() {
    setIsLoggingBath(true);
    try {
      await logBath();
      await loadBath();
    } catch (err) {
      console.error("Failed to log bath:", err);
    } finally {
      setIsLoggingBath(false);
    }
  }

  return (
    <header className="flex flex-col sm:flex-row justify-between items-start sm:items-center py-4 border-b border-zinc-800/80 mb-6 gap-3">
      <div className="flex items-center gap-3">
        <div className="flex items-center gap-2">
          <span className="w-2.5 h-2.5 rounded-full bg-indigo-500 shadow-[0_0_10px_rgba(99,102,241,0.7)]"></span>
          <h1 className="text-xl font-bold tracking-tight text-white">meapi</h1>
        </div>
        <span
          className={`text-[11px] font-medium px-2 py-0.5 rounded-full border ${
            isServerOnline
              ? "bg-emerald-950/60 text-emerald-400 border-emerald-800/50"
              : "bg-red-950/60 text-red-400 border-red-800/50"
          }`}
        >
          {isServerOnline ? "● online" : "○ offline"}
        </span>
      </div>

      <div className="flex items-center gap-2 self-end sm:self-auto flex-wrap">
        <div className="flex items-center gap-1.5 text-xs bg-zinc-900/90 border border-zinc-800 px-3 py-1.5 rounded-full text-zinc-300">
          <Droplet className="w-3.5 h-3.5 text-sky-400" />
          <span>Hydration 2h alert</span>
        </div>

        <div
          className={`flex items-center gap-2 text-xs border px-3 py-1.5 rounded-full transition-colors ${
            bathStatus?.needs_alert
              ? "bg-amber-950/50 border-amber-800/70 text-amber-300"
              : "bg-zinc-900/90 border-zinc-800 text-zinc-300"
          }`}
        >
          <Bath className="w-3.5 h-3.5 text-indigo-400" />
          <span>
            {bathStatus?.has_history
              ? `Bath: ${bathStatus.hours_since_last_bath}h ago`
              : "No bath logged"}
          </span>

          <button
            onClick={handleLogBath}
            disabled={isLoggingBath}
            className="ml-1 text-[11px] bg-zinc-800 hover:bg-zinc-700 active:bg-zinc-600 text-zinc-200 px-2 py-0.5 rounded-md transition-colors cursor-pointer disabled:opacity-50"
            title="Click to log a bath right now"
          >
            {isLoggingBath ? "..." : "+ Bathed"}
          </button>
        </div>

        {onLogout && (
          <button
            onClick={onLogout}
            className="text-xs bg-zinc-900/90 hover:bg-zinc-800 border border-zinc-800 px-3 py-1.5 rounded-full text-zinc-400 hover:text-zinc-200 transition-colors cursor-pointer"
          >
            Logout
          </button>
        )}
      </div>
    </header>
  );
}
