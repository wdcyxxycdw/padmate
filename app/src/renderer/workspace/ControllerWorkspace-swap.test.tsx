// @vitest-environment jsdom
import { act, cleanup, fireEvent, render } from "@testing-library/react";
import { useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { DeviceInfo, PadmateAPI } from "../../shared/api";
import type { Profile } from "../../shared/generated/schema";
import { bindingAt, type KeyView } from "../editor/editor-model";
import { createEditorStore, type EditorStore } from "../editor/editor-store";
import { translator } from "../i18n";
import { createPadmateStore } from "../state/store";
import { editorAPIFixture } from "../testing/editor-api-fixture";
import { ControllerWorkspace } from "./ControllerWorkspace";

// Dragging a chip onto another swaps what the two keys do, in either of the
// two sets (ADR-0013): while dragging, the chips are split in two halves.

vi.mock("../drawer/KeyDrawer", async () => {
  const { createElement } = await import("react");
  return {
    KeyDrawer: ({ control }: { control: string }) =>
      createElement("aside", { "aria-label": "按键编辑" }, control),
  };
});

afterEach(cleanup);

const info: DeviceInfo = {
  id: 1,
  name: "Xbox",
  type: "xboxone",
  vendor: 0,
  product: 0,
  version: 0,
  guid: "",
  path: "",
  driver: "",
  serial: "",
  gamepad: true,
  virtual: true,
};

const keys = (text: string) => ({ type: "keys" as const, keys: text });
const paint = {
  schemaVersion: 1,
  name: "Paint",
  layers: {
    base: {
      south: { label: "Undo", tap: keys("Ctrl+Z") },
      east: { press: keys("Space"), haptic: { type: "tick" } },
      lt: { tap: keys("Q") },
      back: { tap: keys("B") },
    },
  },
  functionSet: { south: { tap: keys("F1") }, north: { tap: keys("F2") } },
} as unknown as Profile;

async function open(profile: Profile = paint, device: DeviceInfo = info) {
  const api = editorAPIFixture();
  api.getProfile.mockImplementation(async (id: string) => ({
    id,
    text: JSON.stringify(profile),
    revision: "r1",
    diagnostics: [],
  }));
  const editor = createEditorStore(api as unknown as PadmateAPI);
  await editor
    .getState()
    .activate({ id: "paint", device: "d", connection: "c" });
  const select = vi.fn();
  function Harness({ editor }: { editor: EditorStore }) {
    const [store] = useState(() =>
      createPadmateStore(editorAPIFixture() as unknown as PadmateAPI),
    );
    const [selected, setSelected] = useState<string>();
    return (
      <ControllerWorkspace
        store={store}
        info={device}
        t={translator("zh-CN")}
        editor={editor}
        language="zh-CN"
        labelDisplay="actions"
        selected={selected}
        onSelect={(control) => {
          select(control);
          setSelected(control);
        }}
      />
    );
  }
  const view = render(<Harness editor={editor} />);
  return { editor, select, api, view };
}

const chip = (control: string) =>
  document.querySelector<HTMLElement>(
    `button[data-callout="${control}"]`,
  ) as HTMLElement;
const half = (control: string, set: KeyView) =>
  document.querySelector<HTMLElement>(
    `button[data-callout="${control}"] [data-swap-set="${set}"]`,
  );
const base = (editor: EditorStore) => editor.getState().draft as Profile;
const root = () => document.querySelector(".controller-3d") as HTMLElement;
const ghost = () => document.querySelector(".stage-swap-ghost");

/** A place to drop on: a key, and the set of its half. */
type Place = string | [control: string, set: KeyView];

/** Presses on one chip, moves to a place (a half) and lets go. */
function drag(from: string, to: Place | null, release = true) {
  fireEvent.pointerDown(chip(from), { button: 0, clientX: 10, clientY: 10 });
  fireEvent.pointerMove(chip(from), { clientX: 40, clientY: 30 });
  const [control, set] = Array.isArray(to) ? to : [to, "normal" as const];
  // The halves are there after the first move; without, the chip itself.
  const target = control ? (half(control, set) ?? chip(control)) : null;
  if (target) fireEvent.pointerMove(target, { clientX: 100, clientY: 80 });
  if (release)
    fireEvent.pointerUp(target ?? document.body, { clientX: 100, clientY: 80 });
}

const usual = (editor: EditorStore, key: string) =>
  bindingAt(base(editor), "base", key);
const inSet = (editor: EditorStore, key: string) =>
  bindingAt(base(editor), "function:set", key);

it("swaps two keys' whole bindings in the usual set, as one step to undo", async () => {
  const { editor, select } = await open();
  drag("south", "east");
  expect(usual(editor, "south")).toEqual(paint.layers.base.east);
  expect(usual(editor, "east")).toEqual(paint.layers.base.south);
  // A drag is no click: the drawer stays shut, also for the click after it.
  fireEvent.click(chip("east"));
  expect(select).not.toHaveBeenCalled();
  expect(base(editor).functionSet).toEqual(paint.functionSet);
  act(() => {
    expect(editor.getState().undo()).toBe(true);
  });
  expect(base(editor).layers.base).toEqual(paint.layers.base);
  expect(editor.getState().canUndo).toBe(false);
});

it("swaps a key of the usual set with a key of the function set, as one step", async () => {
  const { editor } = await open();
  drag("south", ["north", "function"]);
  const draft = base(editor);
  expect(usual(editor, "south")).toEqual(paint.functionSet?.north);
  expect(inSet(editor, "north")).toEqual(paint.layers.base.south);
  // Nothing else moved.
  expect(inSet(editor, "south")).toEqual(paint.functionSet?.south);
  expect(draft.layers.base.east).toEqual(paint.layers.base.east);
  act(() => {
    expect(editor.getState().undo()).toBe(true);
  });
  expect(base(editor).layers.base).toEqual(paint.layers.base);
  expect(base(editor).functionSet).toEqual(paint.functionSet);
  expect(editor.getState().canUndo).toBe(false);
});

it("swaps the two sets of one key when dropped on its other half", async () => {
  const { editor } = await open();
  drag("south", ["south", "function"]);
  expect(usual(editor, "south")).toEqual(paint.functionSet?.south);
  expect(inSet(editor, "south")).toEqual(paint.layers.base.south);
  // From the function set the same way back.
  await act(async () => editor.getState().setView("function"));
  drag("south", ["south", "normal"]);
  expect(base(editor).layers.base).toEqual(paint.layers.base);
  expect(base(editor).functionSet).toEqual(paint.functionSet);
});

it("moves a binding to a key with none, in either set", async () => {
  const { editor } = await open();
  drag("south", "west");
  expect(usual(editor, "west")).toEqual(paint.layers.base.south);
  expect(Object.keys(base(editor).layers.base)).not.toContain("south");
  act(() => {
    editor.getState().undo();
  });
  drag("south", ["west", "function"]);
  expect(inSet(editor, "west")).toEqual(paint.layers.base.south);
  expect(Object.keys(base(editor).layers.base)).not.toContain("south");
  // And from the function set to a key of the usual one.
  act(() => {
    editor.getState().undo();
  });
  await act(async () => editor.getState().setView("function"));
  drag("north", ["dpad.up", "normal"]);
  expect(usual(editor, "dpad.up")).toEqual(paint.functionSet?.north);
  expect(Object.keys(base(editor).functionSet ?? {})).toEqual(["south"]);
});

it("swaps only the button of a trigger and the click of a stick", async () => {
  const { editor } = await open();
  drag("lefttrigger", "east");
  expect(usual(editor, "lt")).toEqual(paint.layers.base.east);
  drag("leftstick.press", ["lefttrigger", "normal"]);
  expect(usual(editor, "leftstick")).toEqual(paint.layers.base.east);
  expect(usual(editor, "lt")).toEqual({});
  // The function set of a trigger.
  drag("leftstick.press", ["lefttrigger", "function"]);
  expect(inSet(editor, "lt")).toEqual(paint.layers.base.east);
  expect(usual(editor, "leftstick")).toEqual({});
});

it("does nothing for two places with nothing, or dropped on its own half", async () => {
  const { editor } = await open();
  drag("west", "north");
  drag("west", ["west", "function"]);
  drag("west", ["dpad.up", "function"]);
  drag("south", "south");
  expect(editor.getState().canUndo).toBe(false);
  expect(base(editor).layers.base).toEqual(paint.layers.base);
  expect(base(editor).functionSet).toEqual(paint.functionSet);
});

it("is a click, not a drag, below five pixels", async () => {
  const { editor, select } = await open();
  fireEvent.pointerDown(chip("south"), { button: 0, clientX: 10, clientY: 10 });
  fireEvent.pointerMove(chip("south"), { clientX: 12, clientY: 13 });
  expect(root().hasAttribute("data-swapping")).toBe(false);
  expect(half("south", "normal")).toBeNull();
  fireEvent.pointerUp(chip("south"), { clientX: 12, clientY: 13 });
  fireEvent.click(chip("south"));
  expect(select).toHaveBeenCalledWith("south");
  expect(editor.getState().canUndo).toBe(false);
});

it("does not open the drawer for a drag released on its own half", async () => {
  const { editor, select } = await open();
  drag("south", "south");
  fireEvent.click(chip("south"));
  expect(select).not.toHaveBeenCalled();
  expect(editor.getState().canUndo).toBe(false);
  // The next click is a click again.
  await new Promise((resolve) => setTimeout(resolve, 5));
  fireEvent.click(chip("south"));
  expect(select).toHaveBeenCalledWith("south");
});

const text = (element: Element | null) => element?.textContent ?? "";

it("splits every key that takes part into its two sets while dragging", async () => {
  await open();
  expect(root().hasAttribute("data-swapping")).toBe(false);
  expect(document.querySelector("[data-swap-set]")).toBeNull();
  drag("south", "east", false);
  expect(root().hasAttribute("data-swapping")).toBe(true);
  for (const control of [
    "south",
    "east",
    "west",
    "lefttrigger",
    "leftstick.press",
  ]) {
    expect(half(control, "normal")).not.toBeNull();
    expect(half(control, "function")).not.toBeNull();
  }
  // The usual set on the left, the function set on the right, each marked.
  expect(text(half("south", "normal"))).toContain("平时");
  expect(text(half("south", "function"))).toContain("功能键");
  expect(chip("south").querySelector(".stage-split")?.firstElementChild).toBe(
    half("south", "normal"),
  );
  // What is set in each, and "not set" where nothing is.
  expect(text(half("south", "normal"))).toContain("Undo");
  expect(text(half("south", "function"))).toContain("F1");
  expect(text(half("west", "normal"))).toContain("未设置");
  expect(text(half("west", "function"))).toContain("未设置");
  expect(text(half("north", "function"))).toContain("F2");
  expect(text(half("north", "normal"))).toContain("未设置");
  // Not the function key, the movement of a stick, nor the Xbox button.
  for (const control of ["start", "leftstick", "guide"])
    expect(
      document.querySelector(`[data-callout="${control}"] [data-swap-set]`),
    ).toBeNull();
  // The chip stays where it is (nothing is moved by style).
  expect(chip("south").getAttribute("style")).not.toContain("translate");
});

it("marks the half dragged from, the halves that take a drop and the one under the pointer", async () => {
  await open();
  drag("south", ["east", "function"], false);
  expect(half("south", "normal")?.hasAttribute("data-drag-source")).toBe(true);
  expect(half("south", "function")?.hasAttribute("data-drag-source")).toBe(
    false,
  );
  // The place dragged from takes no drop; every other half does.
  expect(half("south", "normal")?.hasAttribute("data-drop-target")).toBe(false);
  expect(half("south", "function")?.hasAttribute("data-drop-target")).toBe(
    true,
  );
  expect(half("east", "normal")?.hasAttribute("data-drop-target")).toBe(true);
  expect(half("east", "function")?.hasAttribute("data-drop-over")).toBe(true);
  expect(half("east", "normal")?.hasAttribute("data-drop-over")).toBe(false);
  // The picture that follows the pointer is not the chip, which stays.
  expect(text(ghost())).toContain("Undo");
  expect(ghost()?.parentElement).toBe(document.body);
  expect(chip("south").hasAttribute("data-drag-source")).toBe(false);
  fireEvent.pointerUp(half("east", "function") as Element);
  expect(root().hasAttribute("data-swapping")).toBe(false);
  expect(ghost()).toBeNull();
  expect(
    document.querySelector(
      "[data-swap-set],[data-drag-source],[data-drop-target]",
    ),
  ).toBeNull();
});

it("takes no part with the function key, the movement of a stick or the Xbox button", async () => {
  const { editor } = await open();
  for (const control of ["start", "leftstick", "rightstick", "guide"]) {
    const target = document.querySelector(`[data-callout="${control}"]`);
    if (!target) continue;
    drag("south", control);
    // Only a button can start one; the others have nothing to press.
    if (target instanceof HTMLButtonElement) drag(control, "south");
  }
  expect(editor.getState().canUndo).toBe(false);
  expect(base(editor).layers.base).toEqual(paint.layers.base);
  expect(base(editor).functionSet).toEqual(paint.functionSet);
});

it("does nothing when released over nothing, or between the halves of a chip", async () => {
  const { editor } = await open();
  drag("south", null);
  expect(editor.getState().canUndo).toBe(false);
  expect(root().hasAttribute("data-swapping")).toBe(false);
  // On the chip but on neither half: no place.
  drag("south", null, false);
  fireEvent.pointerUp(chip("east"));
  expect(editor.getState().canUndo).toBe(false);
});

const scriptOn = (
  editor: EditorStore,
  control: string,
  scope: "base" | "global",
) =>
  act(() =>
    editor.setState({
      registrations: [
        {
          id: 3,
          control,
          gesture: "press",
          scope,
          observe: false,
          claim: true,
          priority: 0,
          timing: {},
        },
      ],
    }),
  );

it("takes no part with a key a script has taken over, in the set it has", async () => {
  const { editor } = await open();
  // A script of the usual set on y (north): not as a source, not as a drop
  // there, but the function half of north is free.
  scriptOn(editor, "y", "base");
  drag("south", "north");
  drag("north", "south");
  expect(editor.getState().canUndo).toBe(false);
  drag("south", ["east", "normal"], false);
  expect(half("north", "normal")?.hasAttribute("data-drop-target")).toBe(false);
  expect(half("north", "function")?.hasAttribute("data-drop-target")).toBe(
    true,
  );
  fireEvent.pointerUp(document.body);
  drag("south", ["north", "function"]);
  expect(inSet(editor, "north")).toEqual(paint.layers.base.south);
  expect(usual(editor, "south")).toEqual(paint.functionSet?.north);
  // From north itself: only its function set can be dragged (nothing to
  // drag in the usual one, as a script owns it).
  act(() => {
    editor.getState().undo();
  });
  await act(async () => editor.getState().setView("function"));
  drag("north", ["south", "function"]);
  expect(inSet(editor, "south")).toEqual(paint.functionSet?.north);
  // A script of both sets (global) owns it in the function set as well.
  scriptOn(editor, "y", "global");
  act(() => {
    editor.getState().undo();
  });
  drag("north", ["south", "function"]);
  expect(editor.getState().canUndo).toBe(false);
});

it("ends the drag with Esc, and the release is no click", async () => {
  const { editor, select } = await open();
  drag("south", ["east", "function"], false);
  const esc = new KeyboardEvent("keydown", {
    key: "Escape",
    bubbles: true,
    cancelable: true,
  });
  const behind = vi.fn();
  document.addEventListener("keydown", behind);
  act(() => {
    window.dispatchEvent(esc);
  });
  document.removeEventListener("keydown", behind);
  expect(behind).not.toHaveBeenCalled();
  expect(root().hasAttribute("data-swapping")).toBe(false);
  expect(document.querySelector("[data-swap-set]")).toBeNull();
  expect(ghost()).toBeNull();
  fireEvent.pointerUp(chip("east"));
  fireEvent.click(chip("south"));
  expect(select).not.toHaveBeenCalled();
  expect(editor.getState().canUndo).toBe(false);
});

it("ends the drag when the pointer is cancelled or the window loses focus", async () => {
  const { editor } = await open();
  drag("south", "east", false);
  fireEvent.pointerCancel(chip("east"));
  expect(root().hasAttribute("data-swapping")).toBe(false);
  drag("south", "east", false);
  act(() => {
    window.dispatchEvent(new Event("blur"));
  });
  expect(root().hasAttribute("data-swapping")).toBe(false);
  fireEvent.pointerUp(chip("east"));
  expect(editor.getState().canUndo).toBe(false);
});

it("starts only from the main button", async () => {
  const { editor } = await open();
  fireEvent.pointerDown(chip("south"), { button: 2, clientX: 10, clientY: 10 });
  fireEvent.pointerMove(chip("south"), { clientX: 60, clientY: 60 });
  expect(root().hasAttribute("data-swapping")).toBe(false);
  fireEvent.pointerUp(chip("east"), { button: 2 });
  expect(editor.getState().canUndo).toBe(false);
});

it("lets go of the window when the page goes away mid-drag", async () => {
  const { view } = await open();
  const remove = vi.spyOn(window, "removeEventListener");
  drag("south", "east", false);
  view.unmount();
  const removed = remove.mock.calls.map(([type]) => type);
  for (const type of ["pointermove", "pointerup", "pointercancel", "blur"])
    expect(removed).toContain(type);
  expect(ghost()).toBeNull();
});

it("cannot drag while the profile cannot be edited", async () => {
  const { editor } = await open({
    ...paint,
    defaultLayer: "tools",
    layers: { ...paint.layers, tools: {} },
  } as Profile);
  expect(editor.getState().readOnly).toBe("defaultLayer");
  drag("south", "east", false);
  expect(root().hasAttribute("data-swapping")).toBe(false);
  expect(document.querySelector("[data-swap-set]")).toBeNull();
  fireEvent.pointerUp(chip("east"));
  expect(editor.getState().canUndo).toBe(false);
  expect(base(editor).layers.base).toEqual(paint.layers.base);
});

it("drags from the function set in its view, a greyed key being an empty place there", async () => {
  const { editor } = await open();
  await act(async () => editor.getState().setView("function"));
  // north is in the set, east is not (it shows greyed): the binding moves.
  drag("north", ["east", "function"]);
  expect(base(editor).layers.base).toEqual(paint.layers.base);
  expect(base(editor).functionSet).toEqual({
    south: { tap: keys("F1") },
    east: { tap: keys("F2") },
  });
  act(() => {
    editor.getState().undo();
  });
  expect(base(editor).functionSet).toEqual(paint.functionSet);
  // A greyed key dragged onto one the set binds: that binding moves to it.
  drag("east", ["south", "function"]);
  expect(base(editor).functionSet).toEqual({
    east: { tap: keys("F1") },
    north: { tap: keys("F2") },
  });
  expect(base(editor).layers.base).toEqual(paint.layers.base);
});

it("shows the function half of a greyed key as it is: not set", async () => {
  const { editor } = await open();
  await act(async () => editor.getState().setView("function"));
  drag("south", "east", false);
  expect(text(half("east", "function"))).toContain("未设置");
  // The usual half has what the key does otherwise.
  expect(text(half("east", "normal"))).toContain("Space");
  // The set on show is the one dragged from.
  expect(half("south", "function")?.hasAttribute("data-drag-source")).toBe(
    true,
  );
  expect(half("south", "normal")?.hasAttribute("data-drag-source")).toBe(false);
  fireEvent.pointerUp(document.body);
});

it("drags a greyed key as the empty place it is in the function set", async () => {
  const { editor } = await open();
  await act(async () => editor.getState().setView("function"));
  // east is greyed (the set leaves it out): dragged onto north of the set,
  // north's binding moves to it; the usual set is left alone.
  drag("east", "north", false);
  // The ghost has what is dragged: nothing, not the usual Space.
  expect(text(ghost())).not.toContain("Space");
  fireEvent.pointerUp(document.body);
  drag("east", ["north", "function"]);
  expect(base(editor).functionSet).toEqual({
    south: { tap: keys("F1") },
    east: { tap: keys("F2") },
  });
  expect(base(editor).layers.base).toEqual(paint.layers.base);
});

it("takes a key of the function set that a usual script owns", async () => {
  const { editor } = await open();
  scriptOn(editor, "x", "base");
  // The usual set: west is the script's.
  drag("north", "west");
  expect(editor.getState().canUndo).toBe(false);
  // The function set binds west itself; the script does not reach it there.
  await act(async () => editor.getState().setView("function"));
  drag("north", ["west", "function"]);
  expect(base(editor).functionSet).toEqual({
    south: { tap: keys("F1") },
    west: { tap: keys("F2") },
  });
});

describe("a controller with no function key", () => {
  const joycon: DeviceInfo = { ...info, type: "joyconleft", name: "Joy-Con" };
  const profile = {
    ...paint,
    layers: { base: { "dpad.up": { tap: keys("Up") } } },
    functionSet: undefined,
  } as unknown as Profile;

  it("does not split the chips, and swaps as before", async () => {
    const { editor } = await open(profile, joycon);
    drag("dpad.up", "dpad.down", false);
    expect(root().hasAttribute("data-swapping")).toBe(true);
    expect(document.querySelector("[data-swap-set]")).toBeNull();
    expect(chip("dpad.up").hasAttribute("data-drag-source")).toBe(true);
    expect(chip("dpad.down").hasAttribute("data-drop-target")).toBe(true);
    expect(chip("dpad.down").hasAttribute("data-drop-over")).toBe(true);
    expect(ghost()).not.toBeNull();
    fireEvent.pointerUp(chip("dpad.down"));
    expect(usual(editor, "dpad.down")).toEqual({ tap: keys("Up") });
    expect(Object.keys(base(editor).layers.base)).not.toContain("dpad.up");
    expect(base(editor).functionSet).toBeUndefined();
    expect(ghost()).toBeNull();
  });
});
