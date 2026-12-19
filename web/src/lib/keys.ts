export function isShortcut(e: KeyboardEvent) {
  return !(
    e.altKey ||
    e.ctrlKey ||
    e.metaKey ||
    (e.target instanceof HTMLElement && e.target.matches("input,select,textarea"))
  );
}
