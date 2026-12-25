const API_ROOT = (import.meta.env.VITE_API_URL || "").replace(/\/+$/, "");
const API_BASE = `${API_ROOT}/api/v1`;
const TOKEN_KEY = "meapi_token";

export function getToken() {
  return localStorage.getItem(TOKEN_KEY);
}

export function setToken(token) {
  if (token) {
    localStorage.setItem(TOKEN_KEY, token);
  } else {
    localStorage.removeItem(TOKEN_KEY);
  }
}

export async function login(username, password) {
  const res = await fetch(`${API_ROOT}/api/auth/login`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ username, password }),
  });

  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || "Login failed");
  }

  setToken(data.token);
  return data;
}

export function logout() {
  setToken(null);
}

async function authFetch(path, options = {}) {
  const token = getToken();
  const headers = { ...(options.headers || {}) };
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }

  const res = await fetch(`${API_BASE}${path}`, { ...options, headers });
  if (res.status === 401) {
    setToken(null);
    window.dispatchEvent(new Event("meapi:unauthorized"));
    throw new Error("Unauthorized");
  }
  return res;
}

export async function fetchHealth() {
  try {
    const res = await fetch(`${API_ROOT}/api/health`);
    return res.ok;
  } catch {
    return false;
  }
}


export async function fetchWellbeingSummary(group = "all") {
  const query = group && group !== "all" ? `?group=${encodeURIComponent(group)}` : "";
  const res = await authFetch(`/wellbeing/summary${query}`);
  if (!res.ok) throw new Error("Failed to fetch wellbeing summary");
  return res.json();
}

export async function fetchWellbeingDay(date, group = "all") {
  const params = new URLSearchParams();
  if (date) params.set("date", date);
  if (group && group !== "all") params.set("group", group);
  const query = params.toString() ? `?${params.toString()}` : "";
  const res = await authFetch(`/wellbeing/day${query}`);
  if (!res.ok) throw new Error("Failed to fetch wellbeing day breakdown");
  return res.json();
}


export async function fetchBathStatus() {
  const res = await authFetch("/habits/bath/status");
  if (!res.ok) throw new Error("Failed to fetch bath status");
  return res.json();
}

export async function logBath() {
  const res = await authFetch("/habits/bath", { method: "POST" });
  if (!res.ok) throw new Error("Failed to log bath");
  return res.json();
}

export async function fetchTodos() {
  const res = await authFetch("/todos");
  if (!res.ok) throw new Error("Failed to fetch todos");
  const data = await res.json();
  return data.todos || [];
}

export async function createTodo(title, priority = "medium") {
  const res = await authFetch("/todos", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ title, priority }),
  });
  if (!res.ok) throw new Error("Failed to create todo");
  return res.json();
}

export async function updateTodo(id, updates) {
  const res = await authFetch(`/todos/${id}`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(updates),
  });
  if (!res.ok) throw new Error("Failed to update todo");
  return res.json();
}

export async function deleteTodo(id) {
  const res = await authFetch(`/todos/${id}`, { method: "DELETE" });
  if (!res.ok) throw new Error("Failed to delete todo");
  return res.json();
}

export async function fetchContests() {
  try {
    const res = await fetch("https://kontests.net/api/v1/all");
    if (!res.ok) return [];
    const data = await res.json();
    const allowed = ["CodeForces", "LeetCode", "AtCoder", "CodeChef"];
    return data.filter((c) => allowed.includes(c.site)).slice(0, 8);
  } catch (err) {
    console.warn("Could not fetch contests:", err);
    return [];
  }
}
