import { useState } from "react";

const themes = ["system", "light", "dark"] as const;
export type Theme = (typeof themes)[number];

const themeKey = "fury.theme";

export function savedTheme(): Theme {
  const t = localStorage.getItem(themeKey);
  return themes.find((name) => name === t) ?? "system";
}

// With no data-theme, color-scheme follows the system's setting.
export function applyTheme(theme: Theme) {
  const root = document.documentElement;
  if (theme === "system") delete root.dataset.theme;
  else root.dataset.theme = theme;
}

export function useTheme() {
  const [theme, setTheme] = useState(savedTheme);
  function cycle() {
    const next = themes[(themes.indexOf(theme) + 1) % themes.length]!;
    localStorage.setItem(themeKey, next);
    applyTheme(next);
    setTheme(next);
  }
  return [theme, cycle] as const;
}
