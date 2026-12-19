export function Alert({ error, hidden }: { error?: Error | null; hidden?: boolean }) {
  if (!error || hidden) return null;
  return (
    <div
      className="fixed top-4 left-1/2 z-20 -translate-x-1/2 rounded-lg border border-alert-line bg-alert-bg px-4 py-2.5 text-[14px] text-alert-ink"
      role="alert"
    >
      {error.message}
    </div>
  );
}
