export const palette = ["#3e9bf2", "#a78bfa", "#2dd4bf", "#f5a524", "#ec4899", "#e4e4e7"];

/** A stable color for any name, so repos and labels keep theirs. */
export function hue(name: string) {
  let h = 0;
  for (const c of name) h = (h * 31 + c.charCodeAt(0)) >>> 0;
  return palette[h % palette.length]!;
}

/** A color mixed into the panel background, `amount` percent strong. */
export const tint = (color: string, amount: number) =>
  `color-mix(in srgb, ${color} ${amount}%, var(--color-panel))`;
