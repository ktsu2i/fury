import type { ReactNode } from "react";

export function Kbd({ children, dark }: { children: ReactNode; dark?: boolean }) {
  return (
    <kbd
      className={
        "inline-flex h-[18px] min-w-[18px] items-center justify-center rounded border px-1 font-sans text-[11px] font-medium leading-none " +
        (dark
          ? "border-bg/35 bg-transparent text-bg"
          : "border-edge bg-raised text-ink-soft")
      }
    >
      {children}
    </kbd>
  );
}
