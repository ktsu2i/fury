import type { KeyboardEvent as ReactKeyboardEvent } from "react";

const typing = (e: KeyboardEvent) =>
  e.target instanceof HTMLElement && e.target.matches("input,select,textarea");

export function isShortcut(e: KeyboardEvent) {
  return !(e.altKey || e.ctrlKey || e.metaKey || typing(e));
}

// Inside a text field the browser's own undo applies.
export function isUndo(e: KeyboardEvent) {
  return e.key === "z" && (e.metaKey || e.ctrlKey) && !e.shiftKey && !e.altKey && !typing(e);
}

// Clicking the submit button, rather than calling requestSubmit, keeps a
// disabled button (busy, or an empty note) from submitting.
export function submitOnModEnter(e: ReactKeyboardEvent<HTMLFormElement>) {
  if (e.key !== "Enter" || !(e.metaKey || e.ctrlKey) || e.nativeEvent.isComposing) return;
  e.preventDefault();
  e.currentTarget.querySelector<HTMLButtonElement>("button[type=submit]")!.click();
}
