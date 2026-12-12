// Dragging a chip onto another one (swap two keys' bindings, ADR-0013). Pointer
// Events rather than HTML5 drag and drop: a button gives drag and drop no
// custom drop highlight or drag image to work with, and the drop target is
// found from the pointer's own position here.
import {
  type PointerEvent as ReactPointerEvent,
  useEffect,
  useRef,
  useState,
} from "react";
import type { KeyView } from "../editor/editor-model";

/** How far the pointer moves before a press becomes a drag; less is a click. */
export const DRAG_THRESHOLD = 5;

/** A place a chip can be dropped on: a control in one of the two sets. */
interface Place {
  control: string;
  set: KeyView;
}

interface Drag {
  from: string;
  /** Where the pointer is, for the picture that follows it. */
  x: number;
  y: number;
  over?: Place;
}

interface Session {
  from: string;
  x: number;
  y: number;
  /** pending: not moved far enough; dragging; cancelled: waits for the release. */
  phase: "pending" | "dragging" | "cancelled";
}

export interface ChipSwap {
  /** Attributes and handlers a chip button takes for its control. */
  props(control: string): {
    "data-drag-source"?: true;
    "data-drop-target"?: true;
    "data-drop-over"?: true;
    onPointerDown?: (event: ReactPointerEvent<HTMLElement>) => void;
  };
  /**
   * Attributes of one half of a split chip (the chip of the usual set on the
   * left, the function set on the right). The chip's own props then leave out
   * the drop marks, which the halves carry.
   */
  half(
    control: string,
    set: KeyView,
  ): {
    "data-swap-set": KeyView;
    "data-drag-source"?: true;
    "data-drop-target"?: true;
    "data-drop-over"?: true;
  };
  /** Whether a click is the end of a drag, and so not a click: eats it. */
  eatClick(): boolean;
  /** A drag is on (the picture's root says so). */
  swapping: boolean;
  /** The dragged control and where the pointer is, while dragging. */
  ghost?: { from: string; x: number; y: number };
}

/**
 * The drag of chips of one controller picture. Without onSwap nothing is
 * draggable. canSwap tells which controls take part: without a set, as the
 * dragged one (in the set on show, view); with one, as a drop target in that
 * set. With split, the chips show both sets as halves, and the drop lands on
 * a half; without, the whole chip is the drop target for the set on show.
 */
export function useChipSwap(
  root: { current: HTMLElement | null },
  canSwap: ((control: string, set?: KeyView) => boolean) | undefined,
  onSwap: ((from: string, to: string, set: KeyView) => void) | undefined,
  view: KeyView,
  split: boolean,
): ChipSwap {
  const [drag, setDrag] = useState<Drag | null>(null);
  const latest = useRef({ canSwap, onSwap, view, split });
  latest.current = { canSwap, onSwap, view, split };
  const stop = useRef<(() => void) | null>(null);
  const clicked = useRef(false);
  // The click that follows the release of a drag is not one.
  const eaten = useRef(0);
  useEffect(() => () => stop.current?.(), []);
  const enabled = !!onSwap && !!canSwap;

  const overOf = (event: PointerEvent, from: string): Place | undefined => {
    const target = event.target instanceof Element ? event.target : null;
    const hit = target?.closest<HTMLElement>("button[data-callout]");
    const control = hit?.dataset.callout;
    if (!control || !hit || !root.current?.contains(hit)) return undefined;
    const now = latest.current;
    // Without halves the whole chip is the set on show.
    const set = now.split
      ? (target?.closest<HTMLElement>("[data-swap-set]")?.dataset.swapSet as
          | KeyView
          | undefined)
      : now.view;
    if (!set || (control === from && set === now.view)) return undefined;
    return now.canSwap?.(control, set) ? { control, set } : undefined;
  };

  const down = (control: string, event: ReactPointerEvent<HTMLElement>) => {
    if (event.button !== 0 || !latest.current.canSwap?.(control)) return;
    stop.current?.();
    clicked.current = false;
    const session: Session = {
      from: control,
      x: event.clientX,
      y: event.clientY,
      phase: "pending",
    };
    const end = () => {
      window.removeEventListener("pointermove", move);
      window.removeEventListener("pointerup", up);
      window.removeEventListener("pointercancel", abort);
      window.removeEventListener("blur", abort);
      window.removeEventListener("keydown", key, true);
      stop.current = null;
      setDrag(null);
    };
    // The click after a drag comes with the release, before the next task.
    const eatNext = () => {
      clicked.current = true;
      window.clearTimeout(eaten.current);
      eaten.current = window.setTimeout(() => {
        clicked.current = false;
      }, 0);
    };
    function move(next: PointerEvent) {
      if (session.phase === "cancelled") return;
      if (session.phase === "pending") {
        if (
          Math.hypot(next.clientX - session.x, next.clientY - session.y) <
          DRAG_THRESHOLD
        )
          return;
        session.phase = "dragging";
      }
      setDrag({
        from: session.from,
        x: next.clientX,
        y: next.clientY,
        over: overOf(next, session.from),
      });
    }
    function up(next: PointerEvent) {
      const dragged = session.phase !== "pending";
      const to =
        session.phase === "dragging" ? overOf(next, session.from) : undefined;
      end();
      if (!dragged) return;
      eatNext();
      // Both ends are asked again: the page may have stopped being editable.
      if (to && latest.current.canSwap?.(session.from))
        latest.current.onSwap?.(session.from, to.control, to.set);
    }
    function abort() {
      const dragged = session.phase !== "pending";
      end();
      if (dragged) eatNext();
    }
    function key(next: KeyboardEvent) {
      if (next.key !== "Escape" || session.phase !== "dragging") return;
      // Only the drag ends, not what Esc would close behind it. The release
      // still comes, and is not a click.
      next.stopPropagation();
      session.phase = "cancelled";
      setDrag(null);
    }
    window.addEventListener("pointermove", move);
    window.addEventListener("pointerup", up);
    window.addEventListener("pointercancel", abort);
    window.addEventListener("blur", abort);
    window.addEventListener("keydown", key, true);
    stop.current = end;
  };

  const isTarget = (control: string, set: KeyView) =>
    !!drag &&
    !(drag.from === control && set === view) &&
    !!canSwap?.(control, set);
  return {
    swapping: !!drag,
    ghost: drag ? { from: drag.from, x: drag.x, y: drag.y } : undefined,
    eatClick() {
      const eat = clicked.current;
      clicked.current = false;
      return eat;
    },
    props(control) {
      if (!enabled) return {};
      const whole = !split;
      return {
        onPointerDown: (event) => down(control, event),
        "data-drag-source": (whole && drag?.from === control) || undefined,
        "data-drop-target": (whole && isTarget(control, view)) || undefined,
        "data-drop-over":
          (whole && drag?.over?.control === control) || undefined,
      };
    },
    half(control, set) {
      return {
        "data-swap-set": set,
        "data-drag-source":
          (drag?.from === control && set === view) || undefined,
        "data-drop-target": isTarget(control, set) || undefined,
        "data-drop-over":
          (drag?.over?.control === control && drag.over.set === set) ||
          undefined,
      };
    },
  };
}
