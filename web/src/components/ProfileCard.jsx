import { nameFromEmail } from "../format";
import Avatar from "./Avatar";
import { Card } from "./ui";

// Shows who is logged in.
export default function ProfileCard({ user }) {
  const name = nameFromEmail(user.email);

  return (
    <Card className="flex items-center gap-3">
      <Avatar name={name} />
      <div className="min-w-0">
        <p className="truncate font-semibold">{name}</p>
        <p className="truncate text-sm text-neutral-600">{user.email}</p>
      </div>
    </Card>
  );
}
