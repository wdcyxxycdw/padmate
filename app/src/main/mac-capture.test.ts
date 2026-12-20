import { expect, it, vi } from "vitest";
import { MacCapture, macChord } from "./mac-capture";
import { PadCapture } from "./pad-capture";
import { resolveRuntimeOptions } from "./runtime-options";

it("records physical Mac modifiers and releases the capture on blur", async () => {
  const keys = { control: true, alt: true, shift: true, meta: true };
  expect(macChord({ ...keys, code: "KeyK" })).toBe("Ctrl+Alt+Shift+Win+K");
  expect(macChord({ ...keys, code: "MetaLeft" })).toBeUndefined();
  const call = vi.fn(async (_method: string) => ({}));
  const notify = vi.fn();
  const capture = new MacCapture(
    new PadCapture({ call, focused: () => true }),
    notify,
  );
  const session = await capture.start();
  capture.stop("blur");
  capture.stopSession(session);
  expect(call.mock.calls).toEqual([["capture.start"], ["capture.stop"]]);
  expect(notify).toHaveBeenCalledWith({
    session,
    active: false,
    reason: "blur",
  });
});
it("uses the Darwin helpers and private dry run", () => {
  const options = resolveRuntimeOptions({
    packaged: false,
    root: "/project",
    resources: "/pkg",
    appData: "/home/Library/Application Support",
    env: {},
    platform: "darwin",
  });
  expect(options.daemon).toBe("/project/.cache/ui-bin/padmated");
  expect(options.childEnv.PADMATE_IPC_DIR).toBe(options.ipcDir);
  expect(options.daemonLaunch("report").args).toContain("--dry-run");
});

it.each(["AltLeft", "AltRight"])(
  "records %s plus V even when Option changes the text",
  async (code) => {
    const notify = vi.fn();
    const capture = new MacCapture(
      new PadCapture({ call: async () => ({}), focused: () => true }),
      notify,
    );
    const session = await capture.start();
    const event = { preventDefault: vi.fn() };
    const input = {
      type: "keyDown",
      code,
      key: "Alt",
      alt: true,
      control: false,
      shift: false,
      meta: false,
      isAutoRepeat: false,
      isComposing: false,
      location: 1,
      modifiers: ["alt"],
    };
    const option = code === "AltLeft" ? "LAlt" : "RAlt";
    capture.input(event, input);
    expect(notify).toHaveBeenLastCalledWith(
      expect.objectContaining({ chord: option }),
    );
    capture.input(event, {
      ...input,
      code: "KeyV",
      key: "√",
      alt: false,
      modifiers: [],
    });
    expect(notify).toHaveBeenLastCalledWith({
      session,
      active: true,
      chord: `${option}+V`,
      physicalChord: `${option}+V`,
    });
    capture.input(event, { ...input, type: "keyUp" });
    expect(notify).toHaveBeenLastCalledWith({
      session,
      active: false,
      reason: "stopped",
    });
    await capture.start();
    capture.input(event, {
      ...input,
      code: "KeyV",
      key: "v",
      alt: false,
      modifiers: [],
    });
    expect(notify).toHaveBeenLastCalledWith(
      expect.objectContaining({ chord: "V" }),
    );
    capture.stop("blur");
  },
);
