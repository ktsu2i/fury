/**
 * Whether a key press is a plain shortcut: no modifier held, and not typed
 * into a field.
 */
export function isShortcut(e: KeyboardEvent) {
  return !(
    e.altKey ||
    e.ctrlKey ||
    e.metaKey ||
    (e.target instanceof HTMLElement &&
      e.target.matches("input,select,textarea"))
  );
}
