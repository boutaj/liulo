import { useEffect, useState } from "react";
import { getSession, onSessionChange } from "./api/session";
import Header from "./components/Header";
import Home from "./pages/Home";
import Settings from "./pages/Settings";

export default function App() {
  const [user, setUser] = useState(getSession()?.user); // empty when logged out
  const [page, setPage] = useState("home");

  useEffect(() => {
    onSessionChange((session) => {
      setUser(session?.user);
      if (!session) setPage("home");
    });
  }, []);

  return (
    <>
      <Header user={user} onOpenPage={setPage} />
      <main className="mx-auto max-w-xl space-y-3 p-4">
        {page === "home" && <Home user={user} />}
        {page === "settings" && <Settings user={user} onClose={() => setPage("home")} />}
      </main>
    </>
  );
}
