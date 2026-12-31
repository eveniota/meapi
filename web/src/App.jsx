import { useState, useEffect } from "react";
import Header from "./components/Header";
import WellbeingSection from "./components/WellbeingSection";
import TodoSection from "./components/TodoSection";
import PlaylistSection from "./components/PlaylistSection";
import Login from "./components/Login";
import { getToken, logout } from "./services/api";

export default function App() {
  const [authenticated, setAuthenticated] = useState(Boolean(getToken()));

  useEffect(() => {
    function handleUnauthorized() {
      setAuthenticated(false);
    }
    window.addEventListener("meapi:unauthorized", handleUnauthorized);
    return () => window.removeEventListener("meapi:unauthorized", handleUnauthorized);
  }, []);

  if (!authenticated) {
    return <Login onLogin={() => setAuthenticated(true)} />;
  }

  return (
    <div className="max-w-6xl mx-auto px-4 py-2 min-h-screen">
      <Header
        onLogout={() => {
          logout();
          setAuthenticated(false);
        }}
      />
      <main>
        <WellbeingSection />
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-8">
          <TodoSection />
          <PlaylistSection />
        </div>
      </main>
    </div>
  );
}
