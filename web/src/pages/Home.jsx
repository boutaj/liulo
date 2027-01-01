import { useEffect, useState } from "react";
import { api } from "../api/endpoints";
import LiuCard from "../components/LiuCard";
import LoginForm from "../components/LoginForm";
import NewLiu from "../components/NewLiu";
import { Card, ErrorText } from "../components/ui";

export default function Home({ user }) {
  const [lius, setLius] = useState(null); // null while loading
  const [error, setError] = useState("");

  async function loadLius() {
    try {
      const list = await api.listLius();
      setLius(list.reverse()); // the backend sends the oldest first
      setError("");
    } catch (err) {
      setError(err.message);
    }
  }

  // Load when the page opens, and again when the user comes back to the tab
  useEffect(() => {
    loadLius();
    window.addEventListener("focus", loadLius);
    return () => window.removeEventListener("focus", loadLius);
  }, []);

  return (
    <>
      {user ? <NewLiu user={user} onCreated={loadLius} /> : <LoginForm />}
      <ErrorText>{error}</ErrorText>
      {lius?.length === 0 && <Card>It's quiet here. Be the first to post a líu.</Card>}
      {lius?.map((liu) => (
        <LiuCard key={liu.id} liu={liu} user={user} onDeleted={loadLius} />
      ))}
    </>
  );
}
