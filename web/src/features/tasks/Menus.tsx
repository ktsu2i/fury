import * as Popover from "@radix-ui/react-popover";
import * as Dialog from "@radix-ui/react-dialog";
import { useEffect, useState, type ReactNode } from "react";
import type { LabelGroup } from "../../lib/api";
import { labelColor } from "../../lib/format";
import { Button, Kbd, PriorityBars } from "../../components/ui";

const menuCls =
  "z-40 min-w-[200px] rounded-lg border border-edge bg-raised p-1 text-[13px] text-ink shadow-[0_8px_24px_rgba(0,0,0,.45)]";

function Item({ children, onSelect, checked }: { children: ReactNode; onSelect: () => void; checked?: boolean }) {
  return (
    <button
      type="button"
      role={checked === undefined ? "menuitem" : "menuitemcheckbox"}
      aria-checked={checked}
      onClick={onSelect}
      className="flex h-8 w-full cursor-pointer items-center gap-2.5 rounded-md px-2.5 text-left hover:bg-active focus:bg-active focus:outline-none"
    >
      {children}
    </button>
  );
}

/** Priority picker: number keys choose a level. */
export function PriorityMenu(p: {
  open: boolean;
  onOpenChange: (o: boolean) => void;
  levels: string[];
  current: string;
  onPick: (v: string) => void;
  children: ReactNode;
}) {
  useEffect(() => {
    if (!p.open) return;
    const onKey = (e: KeyboardEvent) => {
      const n = Number(e.key);
      if (n >= 1 && n <= p.levels.length) {
        e.preventDefault();
        p.onPick(p.levels[n - 1]!);
        p.onOpenChange(false);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [p]);
  return (
    <Popover.Root open={p.open} onOpenChange={p.onOpenChange}>
      <Popover.Trigger asChild>{p.children}</Popover.Trigger>
      <Popover.Portal>
        <Popover.Content side="top" align="start" sideOffset={6} className={menuCls} role="menu" aria-label="Priority">
          {p.levels.map((l, i) => (
            <Item
              key={l}
              onSelect={() => {
                p.onPick(l);
                p.onOpenChange(false);
              }}
            >
              <PriorityBars priority={l} levels={p.levels} />
              <span className="flex-1">{l}</span>
              {l === p.current && <span className="text-mute">Current</span>}
              <Kbd>{i + 1}</Kbd>
            </Item>
          ))}
        </Popover.Content>
      </Popover.Portal>
    </Popover.Root>
  );
}

/** Label picker: toggles labels defined in fury.yaml. */
export function LabelMenu(p: {
  open: boolean;
  onOpenChange: (o: boolean) => void;
  groups: LabelGroup[];
  current: string[];
  onToggle: (label: string, on: boolean) => void;
  children: ReactNode;
}) {
  return (
    <Popover.Root open={p.open} onOpenChange={p.onOpenChange}>
      <Popover.Trigger asChild>{p.children}</Popover.Trigger>
      <Popover.Portal>
        <Popover.Content side="top" align="start" sideOffset={6} className={menuCls + " max-h-[360px] overflow-y-auto"} role="menu" aria-label="Labels">
          {p.groups.length === 0 && <div className="px-2.5 py-2 text-mute">No labels defined in fury.yaml</div>}
          {p.groups.map((g) => (
            <div key={g.name}>
              <div className="px-2.5 pt-2 pb-1 text-[11.5px] font-medium text-mute">{g.name}</div>
              {g.values.map((v) => {
                const label = `${g.name}:${v.name}`;
                const on = p.current.includes(label);
                return (
                  <Item key={label} checked={on} onSelect={() => p.onToggle(label, !on)}>
                    <span aria-hidden className="size-1.5 rounded-full" style={{ background: labelColor(label) }} />
                    <span className="flex-1">{v.name}</span>
                    <span className="text-mute">{on ? "✓" : ""}</span>
                  </Item>
                );
              })}
            </div>
          ))}
        </Popover.Content>
      </Popover.Portal>
    </Popover.Root>
  );
}

/** Asks for an optional reason before dismissing. Enter confirms. */
export function DismissDialog(p: { open: boolean; count: number; onOpenChange: (o: boolean) => void; onConfirm: (note: string) => void }) {
  const [note, setNote] = useState("");
  useEffect(() => {
    if (p.open) setNote("");
  }, [p.open]);
  const submit = () => {
    p.onConfirm(note.trim());
    p.onOpenChange(false);
  };
  return (
    <Dialog.Root open={p.open} onOpenChange={p.onOpenChange}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-40 bg-black/50" />
        <Dialog.Content className="fixed top-[30%] left-1/2 z-50 w-[440px] max-w-[calc(100vw-32px)] -translate-x-1/2 rounded-xl border border-edge bg-raised p-5 text-ink shadow-[0_8px_24px_rgba(0,0,0,.45)]">
          <Dialog.Title className="m-0 text-[15px] font-semibold">{p.count > 1 ? `Dismiss ${p.count} tasks` : "Dismiss task"}</Dialog.Title>
          <Dialog.Description className="mt-1 mb-3 text-[13px] text-mute">The reason is kept in the task's notes and keeps Scouts from filing it again.</Dialog.Description>
          <label htmlFor="dismiss-note" className="mb-1.5 block text-xs text-mute">
            Reason (optional)
          </label>
          <textarea
            id="dismiss-note"
            autoFocus
            rows={3}
            value={note}
            onChange={(e) => setNote(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
                e.preventDefault();
                submit();
              }
            }}
            className="w-full resize-none rounded-md border border-edge-soft bg-panel p-2.5 text-[13px] text-ink focus:outline-none focus-visible:outline-2"
          />
          <div className="mt-4 flex justify-end gap-2">
            <Button kind="ghost" onClick={() => p.onOpenChange(false)}>
              Cancel <Kbd>Esc</Kbd>
            </Button>
            <Button kind="primary" onClick={submit}>
              Dismiss <Kbd inverted>↵</Kbd>
            </Button>
          </div>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
