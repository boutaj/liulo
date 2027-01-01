import { useState } from "react";
import { api } from "../api/endpoints";
import { getSession, saveSession } from "../api/session";
import { Button, Card, ErrorText, Field } from "../components/ui";
import { useAction } from "../hooks/useAction";

export default function Settings({ user, onClose }) {
  const [email, setEmail] = useState(user.email);
  const [password, setPassword] = useState("");

  const save = useAction(async () => {
    const updatedUser = await api.updateUser(email, password);
    saveSession({ ...getSession(), user: updatedUser });
    onClose();
  });

  return (
    <Card>
      <h1 className="text-xl font-semibold">Settings</h1>
      <form action={save.run} className="mt-3 space-y-3">
        <Field
          label="Email"
          type="email"
          autoComplete="email"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
        />
        {/* The backend always saves both, so a password is needed too */}
        <Field
          label="New password"
          type="password"
          autoComplete="new-password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
        />
        <ErrorText>{save.error}</ErrorText>
        <div className="flex gap-2">
          <Button type="submit" disabled={save.pending}>
            Save
          </Button>
          <Button variant="quiet" onClick={onClose}>
            Cancel
          </Button>
        </div>
      </form>
    </Card>
  );
}
