// A circle with the first letter of the name.
export default function Avatar({ name }) {
  return (
    <span
      aria-hidden="true"
      className="flex size-10 shrink-0 items-center justify-center rounded-full bg-bird font-semibold text-white"
    >
      {name[0].toUpperCase()}
    </span>
  );
}
