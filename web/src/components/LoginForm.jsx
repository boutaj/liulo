import { useState } from "react";
import { api } from "../api/endpoints";
import { saveSession } from "../api/session";
import { useAction } from "../hooks/useAction";
import { Button, Card, ErrorText, Field } from "./ui";

// One form for both: log in, and create an account.
export default function LoginForm() {
  const [isNew, setIsNew] = useState(false);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");

  const submit = useAction(async () => {
    if (isNew) await api.signUp(email, password);

    const { token, refresh_token, ...user } = await api.login(email, password);
    saveSession({ user, token, refreshToken: refresh_token });
  });

  const title = isNew ? "Create account" : "Log in";

  return (
    <Card>
      <h1 className="text-xl font-semibold">{title}</h1>
      <form action={submit.run} className="mt-3 space-y-3">
        <Field
          label="Email"
          type="email"
          autoComplete="email"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
        />
        <Field
          label="Password"
          type="password"
          autoComplete={isNew ? "new-password" : "current-password"}
          value={password}
          onChange={(e) => setPassword(e.target.value)}
        />
        <ErrorText>{submit.error}</ErrorText>
        <Button type="submit" className="w-full" disabled={submit.pending}>
          {title}
        </Button>
      </form>
      <Button variant="quiet" className="mt-2 w-full" onClick={() => setIsNew(!isNew)}>
        {isNew ? "I already have an account" : "New here? Create an account"}
      </Button>
    </Card>
  );
}
