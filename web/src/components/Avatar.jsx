const colors = ["bg-sky-700", "bg-amber-700", "bg-teal-700", "bg-rose-700", "bg-indigo-700"];

// A circle with the first letter. The same user always gets the same colour.
export default function Avatar({ userId, name }) {
  const color = colors[parseInt(userId.slice(0, 4), 16) % colors.length];

  return (
    <span
      aria-hidden="true"
      className={`flex size-10 shrink-0 items-center justify-center rounded-full font-semibold text-white ${color}`}
    >
      {name[0].toUpperCase()}
    </span>
  );
}
