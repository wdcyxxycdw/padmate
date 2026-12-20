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
