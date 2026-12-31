import { useState, useEffect } from "react";
import { ListVideo, Plus, Trash2, ExternalLink, RefreshCw, ChevronDown, ChevronRight } from "lucide-react";
import {
  fetchPlaylists,
  addWatchLater,
  importPlaylist,
  togglePlaylistVideo,
  deletePlaylistVideo,
  deletePlaylist,
} from "../services/api";

export default function PlaylistSection() {
  const [playlists, setPlaylists] = useState([]);
  const [tab, setTab] = useState("watchlater");
  const [urlInput, setUrlInput] = useState("");
  const [expandedId, setExpandedId] = useState(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  async function refresh() {
    try {
      const list = await fetchPlaylists();
      setPlaylists(list);
    } catch (err) {
      setError(err.message);
    }
  }

  useEffect(() => {
    let active = true;
    async function load() {
      try {
        const list = await fetchPlaylists();
        if (active) setPlaylists(list);
      } catch (err) {
        if (active) setError(err.message);
      }
    }
    load();
    return () => {
      active = false;
    };
  }, []);

  async function handleSubmit(e) {
    e.preventDefault();
    const raw = urlInput.trim();
    if (!raw) return;
    setError("");
    setBusy(true);
    try {
      const parsed = (() => {
        try {
          return new URL(raw);
        } catch {
          return null;
        }
      })();
      const isPlaylistLink =
        parsed &&
        parsed.searchParams.has("list") &&
        !parsed.searchParams.has("v") &&
        !parsed.hostname.includes("youtu.be") &&
        !parsed.pathname.startsWith("/shorts/");

      if (tab === "watchlater" && !isPlaylistLink) {
        await addWatchLater(raw);
      } else {
        setTab("playlists");
        const res = await importPlaylist(raw);
        setExpandedId(res.playlist_id);
      }
      setUrlInput("");
      await refresh();
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  }

  async function handleToggle(video) {
    try {
      await togglePlaylistVideo(video.id, !video.completed);
      await refresh();
    } catch (err) {
      setError(err.message);
    }
  }

  async function handleDeleteVideo(id) {
    try {
      await deletePlaylistVideo(id);
      await refresh();
    } catch (err) {
      setError(err.message);
    }
  }

  async function handleDeletePlaylist(id) {
    try {
      await deletePlaylist(id);
      await refresh();
    } catch (err) {
      setError(err.message);
    }
  }

  async function handleRefreshPlaylist(url) {
    setBusy(true);
    setError("");
    try {
      await importPlaylist(url);
      await refresh();
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  }

  const watchLater = playlists.find((p) => p.is_watch_later);
  const customPlaylists = playlists.filter((p) => !p.is_watch_later);
  const wlVideos = watchLater?.videos || [];

  return (
    <section className="bg-zinc-900/60 border border-zinc-800 rounded-xl p-5 flex flex-col gap-4">
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2.5">
          <div className="p-2 bg-rose-500/10 text-rose-400 rounded-lg border border-rose-500/20">
            <ListVideo className="w-5 h-5" />
          </div>
          <div>
            <h2 className="text-base font-semibold text-zinc-100">Watch Queue</h2>
            <p className="text-xs text-zinc-400">Watch Later &amp; YouTube playlist checklists</p>
          </div>
        </div>

        <div className="flex bg-zinc-950 border border-zinc-800 rounded-lg p-0.5 text-xs">
          <button
            type="button"
            onClick={() => setTab("watchlater")}
            className={`px-2.5 py-1 rounded-md cursor-pointer ${
              tab === "watchlater" ? "bg-indigo-600 text-white" : "text-zinc-400 hover:text-zinc-200"
            }`}
          >
            Watch Later
          </button>
          <button
            type="button"
            onClick={() => setTab("playlists")}
            className={`px-2.5 py-1 rounded-md cursor-pointer ${
              tab === "playlists" ? "bg-indigo-600 text-white" : "text-zinc-400 hover:text-zinc-200"
            }`}
          >
            Playlists
          </button>
        </div>
      </div>

      <form onSubmit={handleSubmit} className="flex gap-2">
        <input
          type="url"
          value={urlInput}
          onChange={(e) => setUrlInput(e.target.value)}
          placeholder={
            tab === "watchlater"
              ? "Paste a YouTube video link..."
              : "Paste a YouTube playlist link..."
          }
          className="flex-1 min-w-0 bg-zinc-950 border border-zinc-800 rounded-lg px-3 py-2 text-sm text-zinc-100 focus:outline-none focus:border-indigo-500"
        />
        <button
          type="submit"
          disabled={busy}
          className="bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 text-white px-3 rounded-lg flex items-center cursor-pointer"
          aria-label="Add"
        >
          <Plus className="w-4 h-4" />
        </button>
      </form>

      {error && <p className="text-xs text-red-400">{error}</p>}

      {tab === "watchlater" ? (
        wlVideos.length === 0 ? (
          <p className="text-xs text-zinc-500 py-8 text-center border border-dashed border-zinc-800 rounded-lg">
            Paste any YouTube video URL above to save it here.
          </p>
        ) : (
          <ul className="space-y-2 max-h-80 overflow-y-auto pr-1">
            {wlVideos.map((v) => (
              <li
                key={v.id}
                className="flex items-center gap-2.5 bg-zinc-950/60 border border-zinc-800/80 rounded-lg px-3 py-2 text-sm"
              >
                <input
                  type="checkbox"
                  checked={v.completed}
                  onChange={() => handleToggle(v)}
                  className="accent-indigo-500 w-4 h-4 cursor-pointer shrink-0"
                />
                <a
                  href={`https://www.youtube.com/watch?v=${v.video_id}`}
                  target="_blank"
                  rel="noreferrer"
                  className={`flex-1 truncate flex items-center gap-1.5 ${
                    v.completed ? "line-through text-zinc-500" : "text-zinc-100 hover:text-indigo-300"
                  }`}
                  title={v.title}
                >
                  <span className="truncate">{v.title}</span>
                  <ExternalLink className="w-3 h-3 shrink-0 opacity-60" />
                </a>
                <button
                  type="button"
                  onClick={() => handleDeleteVideo(v.id)}
                  className="text-zinc-500 hover:text-red-400 cursor-pointer shrink-0"
                  aria-label="Remove video"
                >
                  <Trash2 className="w-3.5 h-3.5" />
                </button>
              </li>
            ))}
          </ul>
        )
      ) : customPlaylists.length === 0 ? (
        <p className="text-xs text-zinc-500 py-8 text-center border border-dashed border-zinc-800 rounded-lg">
          Paste a public or unlisted YouTube playlist URL above.
        </p>
      ) : (
        <div className="space-y-3 max-h-80 overflow-y-auto pr-1">
          {customPlaylists.map((pl) => {
            const videos = pl.videos || [];
            const doneCount = videos.filter((v) => v.completed).length;
            const pct = videos.length > 0 ? Math.round((doneCount / videos.length) * 100) : 0;
            const isOpen = expandedId === pl.id;

            return (
              <div key={pl.id} className="bg-zinc-950/60 border border-zinc-800 rounded-lg p-3 space-y-2">
                <div className="flex items-center gap-2">
                  <button
                    type="button"
                    onClick={() => setExpandedId(isOpen ? null : pl.id)}
                    className="flex-1 flex items-center gap-1.5 text-left min-w-0 cursor-pointer"
                  >
                    {isOpen ? (
                      <ChevronDown className="w-4 h-4 text-zinc-400 shrink-0" />
                    ) : (
                      <ChevronRight className="w-4 h-4 text-zinc-400 shrink-0" />
                    )}
                    <span className="text-sm font-medium text-zinc-100 truncate">{pl.title}</span>
                  </button>
                  <span className="text-[11px] text-zinc-400 tabular-nums shrink-0">
                    {doneCount}/{videos.length}
                  </span>
                  <button
                    type="button"
                    onClick={() => handleRefreshPlaylist(pl.url)}
                    className="text-zinc-500 hover:text-indigo-400 cursor-pointer shrink-0"
                    title="Refresh playlist"
                  >
                    <RefreshCw className="w-3.5 h-3.5" />
                  </button>
                  <button
                    type="button"
                    onClick={() => handleDeletePlaylist(pl.id)}
                    className="text-zinc-500 hover:text-red-400 cursor-pointer shrink-0"
                    title="Delete playlist"
                  >
                    <Trash2 className="w-3.5 h-3.5" />
                  </button>
                </div>

                <div className="h-1.5 bg-zinc-800 rounded-full overflow-hidden">
                  <div
                    style={{ width: `${pct}%` }}
                    className="h-full bg-indigo-500 rounded-full transition-all duration-300"
                  ></div>
                </div>

                {isOpen && (
                  <ul className="space-y-1.5 pt-2 border-t border-zinc-800/80 max-h-56 overflow-y-auto pr-1">
                    {videos.map((v) => (
                      <li key={v.id} className="flex items-center gap-2 text-xs">
                        <input
                          type="checkbox"
                          checked={v.completed}
                          onChange={() => handleToggle(v)}
                          className="accent-indigo-500 cursor-pointer shrink-0"
                        />
                        <a
                          href={`https://www.youtube.com/watch?v=${v.video_id}&list=${pl.youtube_playlist_id}`}
                          target="_blank"
                          rel="noreferrer"
                          className={`flex-1 truncate ${
                            v.completed ? "line-through text-zinc-500" : "text-zinc-200 hover:text-indigo-300"
                          }`}
                          title={v.title}
                        >
                          {v.title}
                        </a>
                      </li>
                    ))}
                  </ul>
                )}
              </div>
            );
          })}
        </div>
      )}
    </section>
  );
}
