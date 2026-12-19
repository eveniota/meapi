const API_BASE = "http://20.2.233.145:8080/api/v1";

    export async function fetchHealth() {
      try {
        const res = await fetch("http://localhost:8080/api/health");
        return res.ok;
      } catch {
        return false;
      }
    }

    // 1. Digital Wellbeing
    export async function fetchWellbeingSummary() {
      const res = await fetch(`${API_BASE}/wellbeing/summary`);
      if (!res.ok) throw new Error("Failed to fetch wellbeing summary");
      return res.json();
    }

    // 2. Habits (Bath)
    export async function fetchBathStatus() {
      const res = await fetch(`${API_BASE}/habits/bath/status`);
      if (!res.ok) throw new Error("Failed to fetch bath status");
      return res.json();
    }

    export async function logBath() {
      const res = await fetch(`${API_BASE}/habits/bath`, { method: "POST" });
      if (!res.ok) throw new Error("Failed to log bath");
      return res.json();
    }

    // 3. Todos CRUD
    export async function fetchTodos() {
      const res = await fetch(`${API_BASE}/todos`);
      if (!res.ok) throw new Error("Failed to fetch todos");
      const data = await res.json();
      return data.todos || [];
    }

    export async function createTodo(title, priority = "medium") {
      const res = await fetch(`${API_BASE}/todos`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ title, priority }),
      });
      if (!res.ok) throw new Error("Failed to create todo");
      return res.json();
    }

    export async function updateTodo(id, updates) {
      const res = await fetch(`${API_BASE}/todos/${id}`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(updates),
      });
      if (!res.ok) throw new Error("Failed to update todo");
      return res.json();
    }

    export async function deleteTodo(id) {
      const res = await fetch(`${API_BASE}/todos/${id}`, { method: "DELETE" });
      if (!res.ok) throw new Error("Failed to delete todo");
      return res.json();
    }

    // 4. Competitive Programming Contests (Kontests API)
    export async function fetchContests() {
      try {
        const res = await fetch("https://kontests.net/api/v1/all");
        if (!res.ok) return [];
        const data = await res.json();

        // Filter for Codeforces, LeetCode, AtCoder, CodeChef
        const allowed = ["CodeForces", "LeetCode", "AtCoder", "CodeChef"];
        return data
          .filter((c) => allowed.includes(c.site))
          .slice(0, 8); // Top 8 upcoming
      } catch (err) {
        console.warn("Could not fetch contests:", err);
        return [];
      }
    }
