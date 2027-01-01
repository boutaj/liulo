import { useState } from "react";

// For buttons and forms that call the backend.
// Gives you run() to start it, pending while it runs, and error if it failed.
export function useAction(action) {
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");

  async function run() {
    setPending(true);
    setError("");
    try {
      await action();
    } catch (err) {
      setError(err.message);
    }
    setPending(false);
  }

  return { run, pending, error };
}
