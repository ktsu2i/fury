const palette = ["info", "violet", "teal", "warn", "pink", "accent"].map(
  (c) => `var(--color-${c})`,
);

/** A stable color for any name, so repos and labels keep theirs. */
export function hue(name: string) {
  let h = 0;
  for (const c of name) h = (h * 31 + c.charCodeAt(0)) >>> 0;
  return palette[h % palette.length]!;
}

export const tint = (color: string, amount: number) =>
  `color-mix(in srgb, ${color} ${amount}%, var(--color-panel))`;
