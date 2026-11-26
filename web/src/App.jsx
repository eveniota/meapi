import Header from "./components/Header";
import WellbeingSection from "./components/WellbeingSection";

export default function App() {
  return (
    <div className="max-w-6xl mx-auto px-4 py-2 min-h-screen">
      <Header />
      <main>
        <WellbeingSection />
      </main>
    </div>
  );
}
