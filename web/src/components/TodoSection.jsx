import { useState, useEffect } from "react";
import { CheckSquare, Plus, Trash2 } from "lucide-react";
import { fetchTodos, createTodo, updateTodo, deleteTodo } from "../services/api";

const PRIORITY_STYLES = {
  high: "text-red-400 bg-red-950/50 border-red-900/60",
  medium: "text-amber-300 bg-amber-950/40 border-amber-900/50",
  low: "text-zinc-400 bg-zinc-800/70 border-zinc-700/60",
};

export default function TodoSection() {
  const [todos, setTodos] = useState([]);
  const [title, setTitle] = useState("");
  const [priority, setPriority] = useState("medium");
  const [filter, setFilter] = useState("all");
  const [error, setError] = useState("");

  async function refreshTodos() {
    try {
      const list = await fetchTodos();
      setTodos(list);
    } catch (err) {
      setError(err.message);
    }
  }

  useEffect(() => {
    let active = true;
    async function load() {
      try {
        const list = await fetchTodos();
        if (active) setTodos(list);
      } catch (err) {
        if (active) setError(err.message);
      }
    }
    load();
    return () => {
      active = false;
    };
  }, []);

  async function handleAdd(e) {
    e.preventDefault();
    const trimmed = title.trim();
    if (!trimmed) return;
    setError("");
    try {
      await createTodo(trimmed, priority);
      setTitle("");
      await refreshTodos();
    } catch (err) {
      setError(err.message);
    }
  }

  async function handleToggle(todo) {
    try {
      await updateTodo(todo.id, { completed: !todo.completed });
      await refreshTodos();
    } catch (err) {
      setError(err.message);
    }
  }

  async function handleDelete(id) {
    try {
      await deleteTodo(id);
      await refreshTodos();
    } catch (err) {
      setError(err.message);
    }
  }

  const visibleTodos = todos.filter((t) => {
    if (filter === "active") return !t.completed;
    if (filter === "done") return t.completed;
    return true;
  });

  return (
    <section className="bg-zinc-900/60 border border-zinc-800 rounded-xl p-5 flex flex-col gap-4">
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2.5">
          <div className="p-2 bg-emerald-500/10 text-emerald-400 rounded-lg border border-emerald-500/20">
            <CheckSquare className="w-5 h-5" />
          </div>
          <div>
            <h2 className="text-base font-semibold text-zinc-100">Todos</h2>
            <p className="text-xs text-zinc-400">
              {todos.filter((t) => !t.completed).length} remaining
            </p>
          </div>
        </div>

        <div className="flex bg-zinc-950 border border-zinc-800 rounded-lg p-0.5 text-xs">
          {["all", "active", "done"].map((tab) => (
            <button
              key={tab}
              type="button"
              onClick={() => setFilter(tab)}
              className={`px-2.5 py-1 rounded-md capitalize cursor-pointer ${
                filter === tab ? "bg-indigo-600 text-white" : "text-zinc-400 hover:text-zinc-200"
              }`}
            >
              {tab}
            </button>
          ))}
        </div>
      </div>

      <form onSubmit={handleAdd} className="flex gap-2">
        <input
          type="text"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          placeholder="Add a task..."
          className="flex-1 min-w-0 bg-zinc-950 border border-zinc-800 rounded-lg px-3 py-2 text-sm text-zinc-100 focus:outline-none focus:border-indigo-500"
        />
        <select
          value={priority}
          onChange={(e) => setPriority(e.target.value)}
          className="bg-zinc-950 border border-zinc-800 rounded-lg px-2 py-2 text-xs text-zinc-200 focus:outline-none focus:border-indigo-500"
        >
          <option value="high">high</option>
          <option value="medium">med</option>
          <option value="low">low</option>
        </select>
        <button
          type="submit"
          className="bg-indigo-600 hover:bg-indigo-500 text-white px-3 rounded-lg flex items-center cursor-pointer"
          aria-label="Add task"
        >
          <Plus className="w-4 h-4" />
        </button>
      </form>

      {error && <p className="text-xs text-red-400">{error}</p>}

      {visibleTodos.length === 0 ? (
        <p className="text-xs text-zinc-500 py-8 text-center border border-dashed border-zinc-800 rounded-lg">
          No tasks here.
        </p>
      ) : (
        <ul className="space-y-2 max-h-80 overflow-y-auto pr-1">
          {visibleTodos.map((todo) => (
            <li
              key={todo.id}
              className="flex items-center gap-2.5 bg-zinc-950/60 border border-zinc-800/80 rounded-lg px-3 py-2 text-sm"
            >
              <input
                type="checkbox"
                checked={todo.completed}
                onChange={() => handleToggle(todo)}
                className="accent-indigo-500 w-4 h-4 cursor-pointer shrink-0"
              />
              <span
                className={`flex-1 truncate ${
                  todo.completed ? "line-through text-zinc-500" : "text-zinc-100"
                }`}
                title={todo.title}
              >
                {todo.title}
              </span>
              <span
                className={`text-[10px] px-1.5 py-0.5 rounded border shrink-0 ${
                  PRIORITY_STYLES[todo.priority] || PRIORITY_STYLES.medium
                }`}
              >
                {todo.priority}
              </span>
              <button
                type="button"
                onClick={() => handleDelete(todo.id)}
                className="text-zinc-500 hover:text-red-400 cursor-pointer shrink-0"
                aria-label="Delete task"
              >
                <Trash2 className="w-3.5 h-3.5" />
              </button>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
