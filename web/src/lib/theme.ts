import { useState, useSyncExternalStore } from "react";

type Theme = "light" | "dark";

const themeKey = "fury.theme";
const darkQuery = "(prefers-color-scheme: dark)";

export function savedTheme(): Theme | undefined {
  const t = localStorage.getItem(themeKey);
  return t === "light" || t === "dark" ? t : undefined;
}

// With no data-theme, color-scheme follows the system's setting.
export function applyTheme(theme?: Theme) {
  const root = document.documentElement;
  if (theme) root.dataset.theme = theme;
  else delete root.dataset.theme;
}

function watchSystem(onChange: () => void) {
  const query = matchMedia(darkQuery);
  query.addEventListener("change", onChange);
  return () => query.removeEventListener("change", onChange);
}

const systemTheme = (): Theme => (matchMedia(darkQuery).matches ? "dark" : "light");

export function useTheme() {
  const [saved, setSaved] = useState(savedTheme);
  const system = useSyncExternalStore(watchSystem, systemTheme);
  const theme = saved ?? system;
  // Choosing the system's own theme drops the choice, so the page follows
  // the system again.
  function toggle() {
    const next = theme === "dark" ? "light" : "dark";
    const choice = next === system ? undefined : next;
    if (choice) localStorage.setItem(themeKey, choice);
    else localStorage.removeItem(themeKey);
    applyTheme(choice);
    setSaved(choice);
  }
  return [theme, toggle] as const;
}
