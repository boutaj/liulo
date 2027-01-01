// Small building blocks, so every button, field and card looks the same.

const buttonStyles = {
  primary: "bg-bird text-white hover:bg-bird-dark",
  quiet: "text-neutral-600 hover:bg-neutral-100 hover:text-neutral-900",
  onDark: "text-white hover:bg-white/15",
};

export function Button({ variant = "primary", className = "", ...props }) {
  return (
    <button
      type="button"
      className={`rounded-full px-4 py-2 text-sm font-semibold disabled:opacity-50 ${buttonStyles[variant]} ${className}`}
      {...props}
    />
  );
}

export function Field({ label, ...props }) {
  return (
    <label className="block text-sm font-medium">
      {label}
      <input
        required
        className="mt-1 block w-full rounded-lg border border-neutral-300 px-3 py-2 text-base font-normal"
        {...props}
      />
    </label>
  );
}

export function Card({ className = "", ...props }) {
  return <div className={`rounded-xl bg-white p-4 ${className}`} {...props} />;
}

export function ErrorText({ children }) {
  if (!children) return null;
  return (
    <p role="alert" className="text-sm text-red-700">
      {children}
    </p>
  );
}
