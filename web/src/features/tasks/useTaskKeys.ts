import { useEffect } from "react";
import { isShortcut } from "../../lib/keys";
import { statuses } from "./tasks";

export function useTaskKeys(
  enabled: boolean,
  on: {
    move: (step: 1 | -1) => void;
    select: () => void;
    clear: () => void;
    undo: () => void;
    status: (status: string) => void;
    details: () => void;
    edit: () => void;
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
        case "e":
          on.edit();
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
