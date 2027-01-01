import logo from "../../static/logo.png";
import { api } from "../api/endpoints";
import { clearSession, getSession } from "../api/session";
import { useAction } from "../hooks/useAction";
import { Button } from "./ui";

export default function Header({ user, onOpenPage }) {
  const logout = useAction(async () => {
    await api.logout(getSession().refreshToken);
    clearSession();
  });

  return (
    <header className="sticky top-0 z-10 border-b-4 border-belly bg-slate-logo text-white">
      <div className="mx-auto flex max-w-4xl items-center px-4 py-1">
        <button
          type="button"
          className="mr-auto flex items-center gap-2"
          onClick={() => onOpenPage("home")}
        >
          <img src={logo} alt="" className="size-14" />
          <span className="font-serif text-2xl font-bold">Líu Lo</span>
        </button>

        {user && (
          <nav className="-mr-3 flex">
            <Button variant="onDark" onClick={() => onOpenPage("settings")}>
              Settings
            </Button>
            <Button variant="onDark" onClick={logout.run} disabled={logout.pending}>
              Log out
            </Button>
          </nav>
        )}
      </div>
      {logout.error && (
        <p role="alert" className="bg-red-700 px-4 py-2 text-center text-sm">
          {logout.error}
        </p>
      )}
    </header>
  );
}
