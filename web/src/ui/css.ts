export const css = {
  btn: "inline-flex h-8 cursor-pointer items-center gap-2 rounded-[7px] px-3 text-[14px] font-medium whitespace-nowrap disabled:cursor-default disabled:opacity-50",
  primary: "border-0 bg-accent text-bg hover:bg-accent-hover",
  ghost: "border border-edge bg-transparent text-ink hover:bg-raised",
  quiet: "border border-edge-quiet bg-transparent text-ink-soft hover:bg-raised",
  field:
    "h-7 min-w-0 rounded-md border border-edge-soft bg-panel px-2.5 text-[13.5px] text-ink focus-visible:bg-raised",
  select:
    "h-7 cursor-pointer rounded-md border border-edge-soft bg-panel pr-7 pl-2 text-[14px] text-ink focus-visible:bg-raised",
  input:
    "w-full rounded-[7px] border border-edge bg-bg px-[11px] py-[7px] text-[15px] text-ink focus-visible:bg-raised",
  list: "relative flex min-h-0 min-w-0 flex-col border-line max-lg:h-[60vh] max-lg:flex-none lg:border-r lg:last:col-span-2",
  detail: "flex min-h-0 min-w-0 flex-col max-lg:flex-none max-lg:border-t max-lg:border-line",
  body: "flex flex-1 flex-col gap-5 overflow-auto px-6 pt-[22px] pb-6",
  row: "flex min-h-10 w-full min-w-0 cursor-pointer items-center gap-3 border-0 border-b border-line-soft bg-transparent py-2.5 pr-5 pl-4 text-left text-[14.5px] text-ink shadow-none outline-none hover:bg-focus focus-visible:bg-active aria-[current=true]:bg-focus aria-[current=true]:focus-visible:bg-active aria-[current=true]:shadow-[inset_2px_0_0_var(--color-accent)]",
  h1: "m-0 text-[15px] font-semibold text-ink-strong",
  h2: "m-0 text-[22px] leading-[1.35] font-semibold text-ink-strong",
  empty: "m-0 px-3 py-12 text-center text-[14px] text-mute",
  bar: "flex min-h-12 flex-none py-1.5 items-center gap-2.5 border-b border-line px-5",
  filters: "flex min-h-11 flex-none flex-wrap items-center gap-2.5 border-b border-line px-5 py-2",
  foot: "flex flex-none flex-wrap items-center gap-2 border-t border-line px-6 py-3",
  grid: "grid grid-cols-[96px_minmax(0,1fr)] items-center gap-y-2.5 text-[14px]",
  key: "text-mute",
};
