import { useEffect } from "react";
import { isShortcut } from "../../lib/keys";
import { statuses } from "./tasks";

/**
 * The task list's keys: J/K or arrows move, Space selects, Escape clears the
 * selection, U undoes, A accepts, X dismisses, D shows or hides the
 * detail pane and 1–6 set a status.
 */
export function useTaskKeys(
  enabled: boolean,
  on: {
    move: (step: 1 | -1) => void;
    select: () => void;
    clear: () => void;
    undo: () => void;
    status: (status: string) => void;
    details: () => void;
  },
) {
  useEffect(() => {
    if (!enabled) return;
    function key(e: KeyboardEvent) {
      if (!isShortcut(e)) return;
      switch (e.key) {
        case "j":
        case "ArrowDown":
          on.move(1);
          break;
        case "k":
        case "ArrowUp":
          on.move(-1);
          break;
        case " ":
          on.select();
          break;
        case "Escape":
          on.clear();
          break;
        case "u":
          on.undo();
          break;
        case "a":
          on.status("todo");
          break;
        case "x":
          on.status("dismissed");
          break;
        case "d":
          on.details();
          break;
        default: {
          const status = statuses[Number(e.key) - 1];
          if (!status) return;
          on.status(status);
        }
      }
      e.preventDefault();
    }
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  });
}
