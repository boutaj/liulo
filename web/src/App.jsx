import { useEffect, useState } from "react";
import { getSession, onSessionChange } from "./api/session";
import Header from "./components/Header";
import LoginForm from "./components/LoginForm";
import ProfileCard from "./components/ProfileCard";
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
      {/* Phone: one column. Wider screens: the page on the left, the side on the right.
          Phones show the side only for the login form. */}
      <div className="mx-auto grid max-w-4xl items-start gap-4 p-4 md:grid-cols-[1fr_18rem]">
        <aside className={`md:sticky md:top-21 md:order-last ${user ? "max-md:hidden" : ""}`}>
          {user ? <ProfileCard user={user} /> : <LoginForm />}
        </aside>
        <main className="min-w-0 space-y-3">
          {page === "home" && <Home user={user} />}
          {page === "settings" && <Settings user={user} onClose={() => setPage("home")} />}
        </main>
      </div>
    </>
  );
}
