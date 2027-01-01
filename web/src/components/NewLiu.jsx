import { useState } from "react";
import { api } from "../api/endpoints";
import { nameFromEmail } from "../format";
import { useAction } from "../hooks/useAction";
import Avatar from "./Avatar";
import { Button, Card, ErrorText } from "./ui";

// The backend counts bytes, so "í" counts as 2
const MAX_LENGTH = 139;
const lengthOf = (text) => new TextEncoder().encode(text).length;

export default function NewLiu({ user, onCreated }) {
  const [text, setText] = useState("");
  const left = MAX_LENGTH - lengthOf(text);

  const post = useAction(async () => {
    await api.createLiu(text);
    setText("");
    onCreated();
  });

  return (
    <Card className="flex gap-3">
      <Avatar userId={user.id} name={nameFromEmail(user.email)} />
      <form action={post.run} className="min-w-0 flex-1">
        <textarea
          aria-label="New líu"
          placeholder="What's happening?"
          rows={2}
          className="field-sizing-content block min-h-16 w-full resize-none py-2 text-lg outline-none placeholder:text-neutral-500"
          value={text}
          onChange={(e) => setText(e.target.value)}
        />
        <ErrorText>{post.error}</ErrorText>
        <div className="mt-2 flex items-center justify-end gap-3">
          {left <= 20 && (
            <span className={`text-sm ${left < 0 ? "text-red-700" : "text-neutral-600"}`}>
              {left}
            </span>
          )}
          <Button type="submit" disabled={post.pending || !text.trim() || left < 0}>
            Post
          </Button>
        </div>
      </form>
    </Card>
  );
}
