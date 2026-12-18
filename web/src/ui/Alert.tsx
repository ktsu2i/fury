/**
 * A failure shown above the page until the next success. `hidden` leaves it
 * to a dialog that shows errors itself.
 */
export function Alert({ error, hidden }: { error?: Error | null; hidden?: boolean }) {
  if (!error || hidden) return null;
  return (
    <div
      className="fixed top-4 left-1/2 z-20 -translate-x-1/2 rounded-lg border border-[#4d1f21] bg-[#1a0f10] px-4 py-2.5 text-[13px] text-[#f0c4c6]"
      role="alert"
    >
      {error.message}
    </div>
  );
}
