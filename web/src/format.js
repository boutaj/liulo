// How names and times are shown.

// "anna@mail.com" -> "anna"
export const nameFromEmail = (email) => email.split("@")[0];

// The backend sends only the author's ID, so other people are called "Bird 99c1" for now.
// Change this when users get real names.
export const nameFromId = (userId) => `Bird ${userId.slice(0, 4)}`;

// "now", "5m", "3h", then the date
export function timeAgo(date) {
  const minutes = Math.floor((Date.now() - new Date(date)) / 60000);
  if (minutes < 1) return "now";
  if (minutes < 60) return `${minutes}m`;
  if (minutes < 24 * 60) return `${Math.floor(minutes / 60)}h`;
  return new Date(date).toLocaleDateString(undefined, { day: "numeric", month: "short" });
}
