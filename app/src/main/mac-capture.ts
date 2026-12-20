import type { Input } from "electron";
import type { KeyboardCaptureEvent } from "../shared/api";
import type { PadCapture } from "./pad-capture";

const positions: Record<string, string> = {
  ArrowUp: "Up",
  ArrowDown: "Down",
  ArrowLeft: "Left",
  ArrowRight: "Right",
  Escape: "Esc",
  Minus: "-",
  Equal: "=",
  BracketLeft: "[",
  BracketRight: "]",
  Backslash: "\\",
  Semicolon: ";",
  Quote: "'",
  Comma: ",",
  Period: ".",
  Slash: "/",
  Backquote: "`",
};
export function macChord(
  input: Pick<Input, "code" | "control" | "alt" | "shift" | "meta">,
) {
  const key =
    /^(Key[A-Z]|Digit\d|F([1-9]|1\d|20)|Enter|Space|Tab|Backspace|Delete|PageUp|PageDown|Home|End)$/.test(
      input.code,
    )
      ? input.code.replace(/^(Key|Digit)/, "")
      : positions[input.code];
  if (!key) return;
  return [
    input.control && "Ctrl",
    input.alt && "Alt",
    input.shift && "Shift",
    input.meta && "Win",
    key,
  ]
    .filter(Boolean)
    .join("+");
}

// Only intercept the focused editor's events, never install a global hook.
export class MacCapture {
  private readonly held = new Set<string>();
  private id = 0;
  private active = false;
  private timer?: ReturnType<typeof setTimeout>;
  constructor(
    private lease: PadCapture,
    private notify: (event: KeyboardCaptureEvent) => void,
  ) {}
  async start() {
    this.stop("replaced");
    const id = ++this.id;
    this.active = true;
    try {
      await this.lease.start();
    } catch (e) {
      if (this.id === id) this.stop("failed");
      throw e;
    }
    if (this.id !== id || !this.active) throw new Error("Recording stopped");
    this.timer = setTimeout(() => this.stop("timeout"), 30000);
    return id;
  }
  input(event: { preventDefault(): void }, input: Input) {
    if (!this.active) return;
    event.preventDefault();
    const modifier = /^(Alt|Meta|Control|Shift)(Left|Right)$/.test(input.code);
    if (input.type === "keyUp") {
      if (
        modifier &&
        this.held.delete(input.code) &&
        !this.held.size &&
        this.timer
      )
        this.stop("stopped");
      return;
    }
    if (input.type !== "keyDown" || input.isAutoRepeat) return;
    if (modifier) this.held.add(input.code);
    if (!this.timer) return;
    // Option can produce a composed character (e.g. √ for Option+V).
    // Keep the physical modifiers even when the text event omits a flag.
    const down = (name: string) =>
      this.held.has(`${name}Left`) || this.held.has(`${name}Right`);
    const flags = {
      control: input.control || down("Control"),
      alt: input.alt || down("Alt") || input.modifiers?.includes("alt"),
      shift: input.shift || down("Shift"),
      meta: input.meta || down("Meta"),
    };
    const generic = modifier
      ? [
          flags.control && "Ctrl",
          flags.alt && "Alt",
          flags.shift && "Shift",
          flags.meta && "Win",
        ]
          .filter(Boolean)
          .join("+")
      : macChord({ ...flags, code: input.code });
    const option = this.held.has("AltLeft")
      ? "LAlt"
      : this.held.has("AltRight")
        ? "RAlt"
        : "Alt";
    const chord = generic?.replace(/\bAlt\b/, option);
    if (chord)
      this.notify({
        session: this.id,
        active: true,
        chord,
        physicalChord: chord,
      });
  }
  disconnected() {
    this.lease.disconnected();
  }
  stopSession(id: number) {
    if (id === this.id) this.stop("stopped");
  }
  stop(reason: string) {
    if (!this.active) return;
    this.active = false;
    this.held.clear();
    clearTimeout(this.timer);
    this.timer = undefined;
    this.lease.stop();
    this.notify({ session: this.id, active: false, reason });
  }
}
