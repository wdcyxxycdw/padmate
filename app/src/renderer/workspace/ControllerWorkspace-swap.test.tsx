// @vitest-environment jsdom
import { act, cleanup, fireEvent, render } from "@testing-library/react";
import { useState } from "react";
import { afterEach, expect, it, vi } from "vitest";
import type { DeviceInfo, PadmateAPI } from "../../shared/api";
import type { Profile } from "../../shared/generated/schema";
import { bindingAt } from "../editor/editor-model";
import { createEditorStore, type EditorStore } from "../editor/editor-store";
import { translator } from "../i18n";
import { createPadmateStore } from "../state/store";
import { editorAPIFixture } from "../testing/editor-api-fixture";
import { ControllerWorkspace } from "./ControllerWorkspace";

// Dragging a chip onto another swaps what the two keys do (ADR-0013).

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

async function open(profile: Profile = paint) {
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
        info={info}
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
const base = (editor: EditorStore) => editor.getState().draft as Profile;
const root = () => document.querySelector(".controller-3d") as HTMLElement;

/** Presses on one chip, moves to another one and lets go. */
function drag(from: string, to: Element | null, release = true) {
  fireEvent.pointerDown(chip(from), { button: 0, clientX: 10, clientY: 10 });
  fireEvent.pointerMove(chip(from), { clientX: 40, clientY: 30 });
  if (to) fireEvent.pointerMove(to, { clientX: 100, clientY: 80 });
  if (release)
    fireEvent.pointerUp(to ?? document.body, { clientX: 100, clientY: 80 });
}

it("swaps two keys' whole bindings, as one step to undo", async () => {
  const { editor, select } = await open();
  drag("south", chip("east"));
  const draft = base(editor);
  expect(bindingAt(draft, "base", "south")).toEqual(paint.layers.base.east);
  expect(bindingAt(draft, "base", "east")).toEqual(paint.layers.base.south);
  // A drag is no click: the drawer stays shut, also for the click after it.
  fireEvent.click(chip("east"));
  expect(select).not.toHaveBeenCalled();
  expect(draft.functionSet).toEqual(paint.functionSet);
  act(() => {
    expect(editor.getState().undo()).toBe(true);
  });
  expect(base(editor).layers.base).toEqual(paint.layers.base);
  expect(editor.getState().canUndo).toBe(false);
});

it("moves a binding to a key with none", async () => {
  const { editor } = await open();
  drag("south", chip("west"));
  const draft = base(editor);
  expect(bindingAt(draft, "base", "west")).toEqual(paint.layers.base.south);
  expect(Object.keys(draft.layers.base)).not.toContain("south");
});

it("swaps only the button of a trigger and the click of a stick", async () => {
  const { editor } = await open();
  drag("lefttrigger", chip("east"));
  expect(bindingAt(base(editor), "base", "lt")).toEqual(paint.layers.base.east);
  drag("leftstick.press", chip("lefttrigger"));
  expect(bindingAt(base(editor), "base", "leftstick")).toEqual(
    paint.layers.base.east,
  );
  expect(bindingAt(base(editor), "base", "lt")).toEqual({});
});

it("does nothing for two keys with nothing", async () => {
  const { editor } = await open();
  drag("west", chip("north"));
  expect(editor.getState().canUndo).toBe(false);
});

it("is a click, not a drag, below five pixels", async () => {
  const { editor, select } = await open();
  fireEvent.pointerDown(chip("south"), { button: 0, clientX: 10, clientY: 10 });
  fireEvent.pointerMove(chip("south"), { clientX: 12, clientY: 13 });
  expect(chip("south").hasAttribute("data-dragging")).toBe(false);
  fireEvent.pointerUp(chip("south"), { clientX: 12, clientY: 13 });
  fireEvent.click(chip("south"));
  expect(select).toHaveBeenCalledWith("south");
  expect(editor.getState().canUndo).toBe(false);
});

it("does not open the drawer for a drag released on its own chip", async () => {
  const { editor, select } = await open();
  drag("south", chip("south"));
  fireEvent.click(chip("south"));
  expect(select).not.toHaveBeenCalled();
  expect(editor.getState().canUndo).toBe(false);
  // The next click is a click again.
  await new Promise((resolve) => setTimeout(resolve, 5));
  fireEvent.click(chip("south"));
  expect(select).toHaveBeenCalledWith("south");
});

it("marks the drag, the keys that take a drop and the one under the pointer", async () => {
  await open();
  expect(root().hasAttribute("data-swapping")).toBe(false);
  drag("south", chip("east"), false);
  expect(root().hasAttribute("data-swapping")).toBe(true);
  expect(chip("south").hasAttribute("data-dragging")).toBe(true);
  expect(chip("south").style.translate).toBe("90px 70px");
  expect(chip("east").hasAttribute("data-drop-target")).toBe(true);
  expect(chip("east").hasAttribute("data-drop-over")).toBe(true);
  expect(chip("west").hasAttribute("data-drop-over")).toBe(false);
  expect(chip("south").hasAttribute("data-drop-target")).toBe(false);
  // Not a drop target: the function key, the movement of a stick, the Xbox button.
  for (const control of ["start", "leftstick", "guide"])
    expect(chip(control)?.hasAttribute("data-drop-target") ?? false).toBe(
      false,
    );
  fireEvent.pointerUp(chip("east"));
  expect(root().hasAttribute("data-swapping")).toBe(false);
  expect(
    document.querySelector("[data-dragging],[data-drop-target]"),
  ).toBeNull();
});

it("takes no part with the function key, the movement of a stick or the Xbox button", async () => {
  const { editor } = await open();
  for (const control of ["start", "leftstick", "rightstick", "guide"]) {
    const target = document.querySelector(`[data-callout="${control}"]`);
    if (!target) continue;
    drag("south", target);
    // Only a button can start one; the others have nothing to press.
    if (target instanceof HTMLButtonElement) drag(control, chip("south"));
  }
  expect(editor.getState().canUndo).toBe(false);
  expect(base(editor).layers.base).toEqual(paint.layers.base);
  expect(chip("south").hasAttribute("data-dragging")).toBe(false);
});

it("does nothing when released over nothing", async () => {
  const { editor } = await open();
  drag("south", null);
  expect(editor.getState().canUndo).toBe(false);
  expect(root().hasAttribute("data-swapping")).toBe(false);
});

it("takes no part with a key a script has taken over", async () => {
  const { editor } = await open();
  act(() =>
    editor.setState({
      registrations: [
        {
          id: 3,
          control: "y",
          gesture: "press",
          scope: "global",
          observe: false,
          claim: true,
          priority: 0,
          timing: {},
        },
      ],
    }),
  );
  drag("south", chip("north"));
  drag("north", chip("south"));
  expect(editor.getState().canUndo).toBe(false);
  expect(chip("north").hasAttribute("data-drop-target")).toBe(false);
});

it("ends the drag with Esc, and the release is no click", async () => {
  const { editor, select } = await open();
  drag("south", chip("east"), false);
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
  expect(chip("south").hasAttribute("data-dragging")).toBe(false);
  fireEvent.pointerUp(chip("east"));
  fireEvent.click(chip("south"));
  expect(select).not.toHaveBeenCalled();
  expect(editor.getState().canUndo).toBe(false);
});

it("ends the drag when the pointer is cancelled or the window loses focus", async () => {
  const { editor } = await open();
  drag("south", chip("east"), false);
  fireEvent.pointerCancel(chip("east"));
  expect(root().hasAttribute("data-swapping")).toBe(false);
  drag("south", chip("east"), false);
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
  drag("south", chip("east"), false);
  view.unmount();
  const removed = remove.mock.calls.map(([type]) => type);
  for (const type of ["pointermove", "pointerup", "pointercancel", "blur"])
    expect(removed).toContain(type);
});

it("cannot drag while the profile cannot be edited", async () => {
  const { editor } = await open({
    ...paint,
    defaultLayer: "tools",
    layers: { ...paint.layers, tools: {} },
  } as Profile);
  expect(editor.getState().readOnly).toBe("defaultLayer");
  drag("south", chip("east"), false);
  expect(root().hasAttribute("data-swapping")).toBe(false);
  expect(chip("south").hasAttribute("data-dragging")).toBe(false);
  fireEvent.pointerUp(chip("east"));
  expect(editor.getState().canUndo).toBe(false);
  expect(base(editor).layers.base).toEqual(paint.layers.base);
});

it("swaps the function set in its view, and leaves the usual keys alone", async () => {
  const { editor } = await open();
  await act(async () => editor.getState().setView("function"));
  // north is in the set, east is not (it shows greyed): the binding moves.
  drag("north", chip("east"));
  const draft = base(editor);
  expect(draft.layers.base).toEqual(paint.layers.base);
  expect(draft.functionSet).toEqual({
    south: { tap: keys("F1") },
    east: { tap: keys("F2") },
  });
  act(() => {
    editor.getState().undo();
  });
  expect(base(editor).functionSet).toEqual(paint.functionSet);
  // A greyed key dragged onto one the set binds: that binding moves to it.
  drag("east", chip("south"));
  expect(base(editor).functionSet).toEqual({
    east: { tap: keys("F1") },
    north: { tap: keys("F2") },
  });
  expect(base(editor).layers.base).toEqual(paint.layers.base);
});

it("takes a greyed key of the function set that a usual script owns", async () => {
  const { editor } = await open();
  act(() =>
    editor.setState({
      registrations: [
        {
          id: 4,
          control: "west",
          gesture: "press",
          scope: "base",
          observe: false,
          claim: true,
          priority: 0,
          timing: {},
        },
      ],
    }),
  );
  // The usual view: west is the script's.
  drag("north", chip("west"));
  expect(editor.getState().canUndo).toBe(false);
  // The function set binds west itself; the script does not reach it there.
  await act(async () => editor.getState().setView("function"));
  drag("north", chip("west"));
  expect(base(editor).functionSet).toEqual({
    south: { tap: keys("F1") },
    west: { tap: keys("F2") },
  });
});
