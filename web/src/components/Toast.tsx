import { useSyncExternalStore } from "react";

type Toast = { id: number; text: string; error?: boolean; action?: { label: string; run: () => void } };

let toasts: Toast[] = [];
let seq = 0;
const listeners = new Set<() => void>();
const emit = () => listeners.forEach((l) => l());

/** Shows a short message at the bottom right for a few seconds. */
export function toast(text: string, opts: { error?: boolean; action?: Toast["action"] } = {}) {
  const t: Toast = { id: ++seq, text, ...opts };
  toasts = [...toasts.slice(-2), t];
  emit();
  setTimeout(() => {
    toasts = toasts.filter((x) => x.id !== t.id);
    emit();
  }, 4000);
}

export function Toaster() {
  const list = useSyncExternalStore(
    (l) => {
      listeners.add(l);
      return () => listeners.delete(l);
    },
    () => toasts,
  );
  return (
    <div aria-live="polite" className="pointer-events-none fixed right-5 bottom-5 z-50 flex flex-col items-end gap-2">
      {list.map((t) => (
        <div
          key={t.id}
          className={
            "pointer-events-auto flex items-center gap-3 rounded-lg border px-3.5 py-2 text-[13px] shadow-[0_8px_24px_rgba(0,0,0,.45)] " +
            (t.error ? "border-[#4D1F21] bg-[#1A0F10] text-[#F0C4C6]" : "border-edge bg-raised text-ink")
          }
        >
          {t.text}
          {t.action && (
            <button type="button" className="cursor-pointer text-ink-strong underline" onClick={t.action.run}>
              {t.action.label}
            </button>
          )}
        </div>
      ))}
    </div>
  );
}
