// Dragging a chip onto another one (swap two keys' bindings, ADR-0013). Pointer
// Events rather than HTML5 drag and drop: a button gives drag and drop no
// custom drop highlight or drag image to work with, and the drop target is
// found from the pointer's own position here.
import {
  type CSSProperties,
  type PointerEvent as ReactPointerEvent,
  useEffect,
  useRef,
  useState,
} from "react";

/** How far the pointer moves before a press becomes a drag; less is a click. */
export const DRAG_THRESHOLD = 5;

interface Drag {
  from: string;
  dx: number;
  dy: number;
  over?: string;
}

interface Session {
  from: string;
  x: number;
  y: number;
  /** pending: not moved far enough; dragging; cancelled: waits for the release. */
  phase: "pending" | "dragging" | "cancelled";
}

export interface ChipSwap {
  /** Attributes, handlers and offset a chip button takes for its control. */
  props(control: string): {
    "data-dragging"?: true;
    "data-drop-target"?: true;
    "data-drop-over"?: true;
    onPointerDown?: (event: ReactPointerEvent<HTMLElement>) => void;
    style?: CSSProperties;
  };
  /** Whether a click is the end of a drag, and so not a click: eats it. */
  eatClick(): boolean;
  /** A drag is on (the picture's root says so). */
  swapping: boolean;
}

/**
 * The drag of chips of one controller picture. Without onSwap nothing is
 * draggable. canSwap tells which controls take part, as the dragged one and as
 * a drop target.
 */
export function useChipSwap(
  root: { current: HTMLElement | null },
  canSwap: ((control: string) => boolean) | undefined,
  onSwap: ((from: string, to: string) => void) | undefined,
): ChipSwap {
  const [drag, setDrag] = useState<Drag | null>(null);
  const latest = useRef({ canSwap, onSwap });
  latest.current = { canSwap, onSwap };
  const stop = useRef<(() => void) | null>(null);
  const clicked = useRef(false);
  // The click that follows the release of a drag is not one.
  const eaten = useRef(0);
  useEffect(() => () => stop.current?.(), []);
  const enabled = !!onSwap && !!canSwap;

  const overOf = (event: PointerEvent, from: string) => {
    const hit =
      event.target instanceof Element
        ? event.target.closest<HTMLElement>("button[data-callout]")
        : null;
    const control = hit?.dataset.callout;
    return control &&
      control !== from &&
      root.current?.contains(hit) &&
      latest.current.canSwap?.(control)
      ? control
      : undefined;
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
      const dx = next.clientX - session.x;
      const dy = next.clientY - session.y;
      if (session.phase === "pending") {
        if (Math.hypot(dx, dy) < DRAG_THRESHOLD) return;
        session.phase = "dragging";
      }
      setDrag({ from: session.from, dx, dy, over: overOf(next, session.from) });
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
        latest.current.onSwap?.(session.from, to);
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

  return {
    swapping: !!drag,
    eatClick() {
      const eat = clicked.current;
      clicked.current = false;
      return eat;
    },
    props(control) {
      if (!enabled) return {};
      const style: CSSProperties | undefined =
        drag?.from === control
          ? // The individual property: the chips place themselves with transform.
            { translate: `${drag.dx}px ${drag.dy}px` }
          : undefined;
      return {
        onPointerDown: (event) => down(control, event),
        "data-dragging": drag?.from === control || undefined,
        "data-drop-target":
          (drag && drag.from !== control && !!canSwap?.(control)) || undefined,
        "data-drop-over": drag?.over === control || undefined,
        style,
      };
    },
  };
}
