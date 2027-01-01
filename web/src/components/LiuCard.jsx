import { api } from "../api/endpoints";
import { nameFromEmail, nameFromId, timeAgo } from "../format";
import { useAction } from "../hooks/useAction";
import Avatar from "./Avatar";
import { Button, Card, ErrorText } from "./ui";

export default function LiuCard({ liu, user, onDeleted }) {
  const isMine = user?.id === liu.user_id;
  const name = isMine ? nameFromEmail(user.email) : nameFromId(liu.user_id);

  const remove = useAction(async () => {
    if (!confirm("Delete this líu?")) return;
    await api.deleteLiu(liu.id);
    onDeleted();
  });

  return (
    <Card className="flex gap-3">
      <Avatar userId={liu.user_id} name={name} />
      <div className="min-w-0 flex-1">
        <div className="flex items-center gap-2">
          <span className="truncate font-semibold">{name}</span>
          <time
            className="shrink-0 text-sm text-neutral-600"
            dateTime={liu.created_at}
            title={new Date(liu.created_at).toLocaleString()}
          >
            {timeAgo(liu.created_at)}
          </time>
          {isMine && (
            <Button
              variant="quiet"
              className="-my-2 ml-auto"
              onClick={remove.run}
              disabled={remove.pending}
            >
              Delete
            </Button>
          )}
        </div>
        <p className="break-words whitespace-pre-wrap">{liu.body}</p>
        <ErrorText>{remove.error}</ErrorText>
      </div>
    </Card>
  );
}
