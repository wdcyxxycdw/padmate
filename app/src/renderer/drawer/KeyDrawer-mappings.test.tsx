// @vitest-environment jsdom
// The three mappings of the key drawer and the two actions (ADR-0013): 点按,
// 长按 and 双击; a shortcut or a script; a shortcut written held, never
// repeated; a mapping deleted for good, the last one too.
import {
  cleanup,
  fireEvent,
  render,
  screen,
  within,
} from "@testing-library/react";
import { useState } from "react";
import { afterEach, describe, expect, it } from "vitest";
import type {
  Profile,
  ProfileAction,
  ProfileBinding,
} from "../../shared/generated/schema";
import { savedForm } from "../editor/editor-model";
import { MacroContext, type MacroContextValue } from "../state/macro-context";
import type { Language } from "../state/store";
import { fakeCapture, shortcutValue } from "../testing/capture-fixture";
import { editorAPIFixture } from "../testing/editor-api-fixture";
import { BindingFields } from "./BindingEditor";

afterEach(cleanup);

function Draft({
  initial = {},
  language = "zh-CN",
  macros = { list: null, failing: new Set() },
}: {
  initial?: ProfileBinding;
  language?: Language;
  macros?: MacroContextValue;
}) {
  const [value, setValue] = useState<ProfileBinding>(initial);
  return (
    <MacroContext value={macros}>
      <BindingFields value={value} onChange={setValue} language={language} />
      <output data-testid="draft">{JSON.stringify(value)}</output>
    </MacroContext>
  );
}
const draft = (): ProfileBinding =>
  JSON.parse(screen.getByTestId("draft").textContent ?? "{}");

function captureAPI() {
  const api = editorAPIFixture();
  return { api, ...fakeCapture(api) };
}

const cards = () =>
  [...document.querySelectorAll(".drawer-gesture-head")].map(
    (head) => head.querySelector(".drawer-gesture-name")?.textContent,
  );
/** Opens a card, unless it is open already (a click on it would close it). */
const open = (name: RegExp) => {
  const head = screen.getByRole("button", { name });
  if (head.getAttribute("aria-expanded") !== "true") fireEvent.click(head);
};
const keys = (text: string) => ({ type: "keys", keys: text }) as const;
/** Deletes the open mapping; the 长按 and 双击 of a file ask first. */
const confirmRemove = () => {
  fireEvent.click(screen.getByRole("button", { name: "删除此映射" }));
  fireEvent.click(screen.getByRole("button", { name: "删除" }));
};

describe("the mappings on offer", () => {
  it("are one 点按, with no menu to add another action", () => {
    captureAPI();
    render(<Draft initial={{ press: keys("F13") }} />);
    expect(screen.getByText("映射")).toBeDefined();
    expect(screen.queryByText("手势")).toBeNull();
    expect(cards()).toEqual(["点按"]);
    expect(screen.queryByTestId("add-gesture")).toBeNull();
    expect(screen.queryByText("添加其他动作")).toBeNull();
    cleanup();
    // An unset key has the empty 点按, ready to record.
    render(<Draft />);
    expect(cards()).toEqual(["点按"]);
    expect(screen.getByRole("group", { name: "快捷键" })).toBeDefined();
    expect(screen.queryByTestId("add-gesture")).toBeNull();
  });

  it("are called Tap in English, with no menu to add another action", () => {
    captureAPI();
    render(<Draft language="en" initial={{ tap: keys("F13") }} />);
    expect(cards()).toEqual(["Tap"]);
    expect(
      screen.queryByRole("button", { name: "Add another action" }),
    ).toBeNull();
    expect(screen.queryByTestId("add-gesture")).toBeNull();
  });

  it("show a press and a tap of the file both as 点按", () => {
    captureAPI();
    render(<Draft initial={{ press: keys("F13") }} />);
    expect(cards()).toEqual(["点按"]);
    cleanup();
    render(<Draft initial={{ tap: keys("F13"), hold: keys("F14") }} />);
    expect(cards()).toEqual(["点按", "长按"]);
  });

  it("show a 长按 and a 双击 of the file read-only, after the 点按", () => {
    captureAPI();
    const initial: ProfileBinding = {
      doubleTap: keys("F15"),
      hold: keys("F14"),
      tap: keys("F13"),
    };
    render(<Draft initial={initial} />);
    expect(cards()).toEqual(["点按", "长按", "双击"]);
    open(/^长按/);
    expect(screen.queryByTestId("action-type")).toBeNull();
    expect(screen.getByTestId("readonly-mapping").textContent).toContain(
      "（在配置文件中设置）",
    );
    open(/^双击/);
    expect(screen.queryByTestId("action-type")).toBeNull();
    expect(screen.getByTestId("readonly-mapping").textContent).toContain(
      "（在配置文件中设置）",
    );
    expect(draft()).toEqual(initial);
    cleanup();
    render(
      <Draft language="en" initial={{ tap: keys("F13"), hold: keys("F14") }} />,
    );
    expect(cards()).toEqual(["Tap", "Hold"]);
    open(/^Hold/);
    expect(screen.getByTestId("readonly-mapping").textContent).toContain(
      "(set in the file)",
    );
  });

  it("show an empty 点按 on a key that has only mappings of the file the drawer does not offer", () => {
    captureAPI();
    const initial: ProfileBinding = {
      release: keys("F13"),
      tripleTap: keys("F14"),
      quadTap: keys("F15"),
    };
    render(<Draft initial={initial} />);
    // release, triple and quadruple tap are no cards, but 点按 is.
    expect(cards()).toEqual(["点按"]);
    expect(draft()).toEqual(initial);
  });

  it("keep the mappings of the file that are not offered when the others change", async () => {
    const { record } = captureAPI();
    const initial: ProfileBinding = {
      press: keys("F13"),
      release: keys("F14"),
      tripleTap: keys("F15"),
    };
    render(<Draft initial={initial} />);
    expect(cards()).toEqual(["点按"]);
    await record("Ctrl+K");
    expect(draft()).toEqual({
      press: keys("Ctrl+K"),
      release: keys("F14"),
      tripleTap: keys("F15"),
    });
    // The save of such a key does not throw, and leaves them as they are.
    const profile: Profile = {
      schemaVersion: 1,
      name: "p",
      layers: { base: { south: draft() } },
    };
    expect(() => savedForm(profile)).not.toThrow();
    expect(savedForm(profile).layers.base.south).toEqual(draft());
  });

  it("keep a 长按 and a 双击 of the file when the 点按 is recorded, and when it is saved", async () => {
    const { record } = captureAPI();
    const initial: ProfileBinding = {
      tap: keys("F13"),
      hold: keys("F14"),
      doubleTap: keys("F15"),
    };
    render(<Draft initial={initial} />);
    await record("Ctrl+K");
    expect(draft()).toEqual({ ...initial, tap: keys("Ctrl+K") });
    const profile: Profile = {
      schemaVersion: 1,
      name: "p",
      layers: { base: { south: draft() } },
    };
    expect(savedForm(profile).layers.base.south).toEqual(draft());
  });
});

describe("a tap that is a press or a tap", () => {
  it("is a press when it is the only mapping of a key that was never set", async () => {
    const { record } = captureAPI();
    render(<Draft />);
    expect(cards()).toEqual(["点按"]);
    expect(draft()).toEqual({});
    await record("Ctrl+Z");
    expect(draft()).toEqual({ press: keys("Ctrl+Z") });
  });

  it("is a press again when the 双击 beside it is deleted, with its action and place", () => {
    captureAPI();
    render(
      <Draft
        initial={{
          label: "撤销",
          tap: keys("F13"),
          haptic: "tick",
          doubleTap: keys("F14"),
        }}
      />,
    );
    open(/^双击/);
    confirmRemove();
    expect(draft()).toEqual({
      label: "撤销",
      press: keys("F13"),
      haptic: "tick",
    });
    expect(Object.keys(draft())).toEqual(["label", "press", "haptic"]);
    expect(cards()).toEqual(["点按"]);
  });

  it("is a press again when the 长按 beside it is deleted, and keeps being a tap while another is left", async () => {
    const { record } = captureAPI();
    render(
      <Draft
        initial={{
          tap: keys("F13"),
          hold: keys("F14"),
          doubleTap: keys("F15"),
        }}
      />,
    );
    open(/^长按/);
    confirmRemove();
    // The 双击 is still there: the 点按 stays a tap.
    expect(draft()).toEqual({ tap: keys("F13"), doubleTap: keys("F15") });
    open(/^双击/);
    confirmRemove();
    expect(draft()).toEqual({ press: keys("F13") });
    // A shortcut recorded now is a press of its own.
    open(/^点按/);
    await record("F16");
    expect(draft()).toEqual({ press: keys("F16") });
  });

  it("is written as a tap when it is recorded on a key that has a 长按", async () => {
    const { record } = captureAPI();
    render(<Draft initial={{ hold: keys("F14") }} />);
    expect(cards()).toEqual(["点按", "长按"]);
    await record("F13");
    expect(draft()).toEqual({ hold: keys("F14"), tap: keys("F13") });
    expect(cards()).toEqual(["点按", "长按"]);
  });

  it('writes the shortcut that moves as a plain one: mode "tap" and a repeat of a tap are dropped', () => {
    captureAPI();
    render(
      <Draft
        initial={{
          tap: {
            type: "keys",
            keys: "Ctrl+Z",
            mode: "tap",
            repeat: { style: "typematic", delayMs: 300, rateHz: 10 },
          },
          hold: keys("Ctrl+Y"),
        }}
      />,
    );
    open(/^长按/);
    confirmRemove();
    expect(draft()).toEqual({ press: keys("Ctrl+Z") });
  });

  it("moves a script with it", () => {
    captureAPI();
    const macros = {
      list: {
        macros: [{ file: "复制全部.ts", name: "复制全部", usedBy: [] }],
        missing: [],
      },
      failing: new Set<string>(),
    };
    render(
      <Draft
        macros={macros}
        initial={{
          tap: { type: "macro", file: "复制全部.ts" },
          doubleTap: keys("F14"),
        }}
      />,
    );
    open(/^双击/);
    confirmRemove();
    expect(draft()).toEqual({ press: { type: "macro", file: "复制全部.ts" } });
  });

  it("is not moved when the 点按 beside a 长按 is edited", async () => {
    const { record } = captureAPI();
    // A press and a hold together, as an old file may have them.
    render(<Draft initial={{ press: keys("F13"), hold: keys("F14") }} />);
    await record("F15");
    expect(draft()).toEqual({ press: keys("F15"), hold: keys("F14") });
  });

  it("stays a press when its action cannot be a tap's", () => {
    // Key hints and precision are held with the button: a tap would be an
    // error of the daemon.
    captureAPI();
    const hints = { type: "hud", op: "hints" } as const;
    render(
      <Draft
        initial={{ press: hints, hold: keys("F14"), doubleTap: keys("F15") }}
      />,
    );
    open(/^长按/);
    confirmRemove();
    expect(draft()).toEqual({ press: hints, doubleTap: keys("F15") });
  });
});

describe("deleting a mapping", () => {
  it("clears the 点按 and leaves its card, empty and ready to record", () => {
    captureAPI();
    render(<Draft initial={{ press: keys("F13") }} />);
    fireEvent.click(screen.getByRole("button", { name: "删除此映射" }));
    expect(draft()).toEqual({});
    expect(cards()).toEqual(["点按"]);
    expect(screen.getByTestId("action-type")).toBeDefined();
    expect(screen.getByRole("group", { name: "快捷键" })).toBeDefined();
    expect(screen.queryByTestId("add-gesture")).toBeNull();
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: /^点按/ }),
    );
    // Nothing more is said, and an empty card has nothing to delete.
    expect(screen.queryByText(/尚未设置/)).toBeNull();
    expect(document.querySelector(".drawer-empty")).toBeNull();
    expect(screen.queryByRole("button", { name: "删除此映射" })).toBeNull();
  });

  it("keeps the label and the other settings of the key", () => {
    captureAPI();
    render(
      <Draft initial={{ label: "撤销", haptic: "tick", press: keys("F13") }} />,
    );
    fireEvent.click(screen.getByRole("button", { name: "删除此映射" }));
    expect(draft()).toEqual({ label: "撤销", haptic: "tick" });
    expect(cards()).toEqual(["点按"]);
  });

  it("has nothing to delete on the empty 点按 of a key that was never set", () => {
    captureAPI();
    render(<Draft />);
    expect(cards()).toEqual(["点按"]);
    expect(screen.queryByRole("button", { name: "删除此映射" })).toBeNull();
    expect(draft()).toEqual({});
  });

  it("can be set again after it is cleared", async () => {
    const { record } = captureAPI();
    render(<Draft />);
    await record("F13");
    expect(draft()).toEqual({ press: keys("F13") });
    fireEvent.click(screen.getByRole("button", { name: "删除此映射" }));
    expect(cards()).toEqual(["点按"]);
    await record("F14");
    expect(draft()).toEqual({ press: keys("F14") });
    fireEvent.click(screen.getByRole("button", { name: "删除此映射" }));
    expect(cards()).toEqual(["点按"]);
    expect(draft()).toEqual({});
  });

  it("asks first for a 长按 or 双击 of the file, a shortcut included", () => {
    captureAPI();
    render(<Draft initial={{ tap: keys("F13"), hold: keys("Ctrl+K") }} />);
    open(/^长按/);
    fireEvent.click(screen.getByRole("button", { name: "删除此映射" }));
    const dialog = screen.getByRole("dialog", { name: "删除此映射？" });
    expect(dialog.textContent).toContain("此按键的长按为「");
    expect(draft().hold).toEqual(keys("Ctrl+K"));
    fireEvent.click(screen.getByRole("button", { name: "取消" }));
    expect(draft().hold).toEqual(keys("Ctrl+K"));
    fireEvent.click(screen.getByRole("button", { name: "删除此映射" }));
    fireEvent.click(screen.getByRole("button", { name: "删除" }));
    expect(draft()).toEqual({ press: keys("F13") });
  });

  it("asks first for an action the editor cannot set again", () => {
    captureAPI();
    render(
      <Draft
        initial={{
          tap: keys("F13"),
          hold: { type: "profile", profile: "photo" },
        }}
      />,
    );
    open(/^长按/);
    fireEvent.click(screen.getByRole("button", { name: "删除此映射" }));
    expect(screen.getByRole("dialog", { name: "删除此映射？" })).toBeDefined();
    expect(draft().hold).toEqual({ type: "profile", profile: "photo" });
    fireEvent.click(screen.getByRole("button", { name: "删除" }));
    expect(draft()).toEqual({ press: keys("F13") });
  });

  it("is said in English", () => {
    captureAPI();
    render(<Draft language="en" initial={{ press: keys("F13") }} />);
    fireEvent.click(
      screen.getByRole("button", { name: "Remove this mapping" }),
    );
    expect(draft()).toEqual({});
    expect(cards()).toEqual(["Tap"]);
  });
});

describe("the actions on offer", () => {
  const types = () =>
    within(screen.getByTestId("action-type"))
      .getAllByRole("radio")
      .map((radio) => radio.textContent);

  it("are a shortcut and a script on the 点按, and no more", () => {
    captureAPI();
    render(
      <Draft
        initial={{
          tap: keys("F13"),
          hold: keys("F14"),
          doubleTap: keys("F15"),
        }}
      />,
    );
    open(/^点按/);
    expect(types()).toEqual(["快捷键", "脚本"]);
    // The 长按 and 双击 of the file have no editor.
    for (const mapping of [/^长按/, /^双击/]) {
      open(mapping);
      expect(screen.queryByTestId("action-type"), String(mapping)).toBeNull();
    }
    for (const gone of ["输入文字", "精确模式", "按键提示"])
      expect(screen.queryByRole("radio", { name: gone })).toBeNull();
  });

  it("are a shortcut and a script in English", () => {
    captureAPI();
    render(<Draft language="en" initial={{ press: keys("F13") }} />);
    expect(types()).toEqual(["Shortcut", "Script"]);
  });

  it.each<[string, ProfileAction]>([
    ["a text", { type: "text", text: "你好" }],
    ["a precision action", { type: "mouse", op: "precision", factor: 0.5 }],
    ["key hints", { type: "hud", op: "hints" }],
    [
      "a sequence with a text step",
      { type: "sequence", steps: [{ keys: "A" }, { text: "x" }] },
    ],
  ])("show %s of the file on a 长按 read-only and keep it", (_, action) => {
    captureAPI();
    render(<Draft initial={{ hold: action }} />);
    const hold = screen.getByRole("button", { name: /^长按/ });
    // The card still says what the mapping does.
    expect(hold.textContent?.length).toBeGreaterThan(2);
    fireEvent.click(hold);
    expect(screen.queryByTestId("action-type")).toBeNull();
    expect(screen.getByTestId("readonly-mapping").textContent).toContain(
      "（在配置文件中设置）",
    );
    expect(draft()).toEqual({ hold: action });
  });

  it("let a script replace such an action once it is picked, not before", () => {
    captureAPI();
    const macros = {
      list: {
        macros: [{ file: "复制全部.ts", name: "复制全部", usedBy: [] }],
        missing: [],
      },
      failing: new Set<string>(),
    };
    const hints = { type: "hud", op: "hints" } as const;
    render(<Draft macros={macros} initial={{ press: hints }} />);
    fireEvent.click(
      within(screen.getByTestId("action-type")).getByRole("radio", {
        name: "脚本",
      }),
    );
    expect(draft().press).toEqual(hints);
    fireEvent.change(screen.getByRole("combobox", { name: "选择脚本" }), {
      target: { value: "复制全部.ts" },
    });
    expect(draft().press).toEqual({ type: "macro", file: "复制全部.ts" });
  });

  it("show a pointer jump of the file locked, as a profile switch is", () => {
    captureAPI();
    const jump = { type: "mouse", op: "jump", x: 0.5, y: 0.25 } as const;
    render(<Draft initial={{ tap: keys("F13"), hold: jump }} />);
    const hold = screen.getByRole("button", { name: /^长按/ });
    expect(hold.querySelector(".drawer-summary-locked")?.textContent).toBe(
      "指针跳到屏幕位置 50%，25%",
    );
    fireEvent.click(hold);
    expect(screen.queryByTestId("action-type")).toBeNull();
    expect(screen.getByTestId("readonly-mapping").textContent).toContain(
      "把指针移到屏幕位置（50%，25%）（在配置文件中设置）",
    );
    expect(draft().hold).toEqual(jump);
    fireEvent.click(screen.getByRole("button", { name: "删除此映射" }));
    expect(
      screen.getByRole("dialog", { name: "删除此映射？" }).textContent,
    ).toContain("此按键的长按当前会把指针移到屏幕位置（50%，25%）");
    expect(draft().hold).toEqual(jump);
  });
});

describe("a shortcut the drawer writes", () => {
  // An option is named by its name and the note after it.
  const mode = (name: string) =>
    within(screen.getByRole("radiogroup", { name: "发送方式" })).getByRole(
      "radio",
      { name: new RegExp(`^${name}`) },
    );
  const noMode = () =>
    expect(screen.queryByRole("radiogroup", { name: "发送方式" })).toBeNull();

  it("has no way to repeat", () => {
    captureAPI();
    render(<Draft initial={{ press: keys("F13") }} />);
    expect(screen.queryByRole("switch", { name: "连发" })).toBeNull();
    expect(screen.queryByRole("button", { name: "连点" })).toBeNull();
    expect(screen.queryByRole("textbox", { name: "每秒次数" })).toBeNull();
    cleanup();
    render(<Draft language="en" initial={{ press: keys("F13") }} />);
    expect(screen.queryByRole("switch", { name: "Repeat" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Turbo" })).toBeNull();
  });

  it("is sent 单次 or 同步, 单次 for a plain shortcut", () => {
    captureAPI();
    render(<Draft initial={{ press: keys("Ctrl+Z") }} />);
    expect(mode("单次").getAttribute("aria-checked")).toBe("true");
    expect(mode("同步").getAttribute("aria-checked")).toBe("false");
    cleanup();
    render(<Draft language="en" initial={{ press: keys("Ctrl+Z") }} />);
    const group = screen.getByRole("radiogroup", { name: "Send as" });
    expect(
      within(group).getByRole("radio", {
        name: "Once (sent once on press)",
      }),
    ).toBeDefined();
    expect(
      within(group).getByRole("radio", {
        name: "Sync (held while the button is held)",
      }),
    ).toBeDefined();
    cleanup();
    render(<Draft initial={{ press: keys("Ctrl+Z") }} />);
    expect(
      screen.getByRole("radio", { name: "单次（按下时发送一次）" }),
    ).toBeDefined();
    expect(
      screen.getByRole("radio", { name: "同步（随手柄键按下和松开）" }),
    ).toBeDefined();
  });

  it.each(["Shift", "Ctrl+Alt", "Space", "MouseLeft", "Ctrl+MouseLeft"])(
    "shows %s as 长按 by default",
    (text) => {
      captureAPI();
      render(<Draft initial={{ press: keys(text) }} />);
      expect(mode("同步").getAttribute("aria-checked")).toBe("true");
    },
  );

  it("shows an explicit mode as chosen", () => {
    captureAPI();
    render(
      <Draft
        initial={{ press: { type: "keys", keys: "Ctrl+Z", mode: "hold" } }}
      />,
    );
    expect(mode("同步").getAttribute("aria-checked")).toBe("true");
  });

  it("is not offered on a tap, a double tap, a list, a sequence or an empty shortcut", () => {
    captureAPI();
    for (const initial of [
      { tap: keys("Shift"), doubleTap: keys("F14") },
      { press: { type: "keys", keys: ["A", "B"], mode: "tap" } },
      { press: { type: "sequence", steps: [{ keys: "A" }, { wait: 50 }] } },
      { press: keys("") },
      {},
    ] as ProfileBinding[]) {
      render(<Draft initial={initial} />);
      noMode();
      if (initial.doubleTap) {
        open(/^双击/);
        noMode();
      }
      cleanup();
    }
  });

  it("writes no mode when the default is chosen, and the other mode when it is not", () => {
    captureAPI();
    render(<Draft initial={{ press: keys("Ctrl+Z") }} />);
    fireEvent.click(mode("同步"));
    expect(draft().press).toEqual({
      type: "keys",
      keys: "Ctrl+Z",
      mode: "hold",
    });
    fireEvent.click(mode("单次"));
    expect(draft().press).toEqual(keys("Ctrl+Z"));
    cleanup();
    render(<Draft initial={{ press: keys("Shift") }} />);
    fireEvent.click(mode("单次"));
    expect(draft().press).toEqual({ type: "keys", keys: "Shift", mode: "tap" });
    fireEvent.click(mode("同步"));
    expect(draft().press).toEqual(keys("Shift"));
  });

  it("keeps a chosen mode when the shortcut is recorded again, unless it is the default then", async () => {
    const { record } = captureAPI();
    render(<Draft initial={{ press: keys("Ctrl+Z") }} />);
    fireEvent.click(mode("同步"));
    await record("Ctrl+Y");
    expect(draft().press).toEqual({
      type: "keys",
      keys: "Ctrl+Y",
      mode: "hold",
    });
    // 长按 is the default of Shift: nothing to write.
    await record("Shift");
    expect(draft().press).toEqual(keys("Shift"));
    expect(mode("同步").getAttribute("aria-checked")).toBe("true");
  });

  it.each([
    ["a tap mode", { mode: "tap" }],
    ["a typematic repeat", { repeat: { style: "typematic", rateHz: 20 } }],
    [
      "a turbo",
      { mode: "tap", repeat: { style: "tap", delayMs: 0, rateHz: 12 } },
    ],
    [
      "a repeat that follows the depth",
      { repeat: { rateHz: 20, minRateHz: 3 } },
    ],
  ] as const)(
    "is written plain when a mapping that had %s is edited",
    async (_, extra) => {
      const { record } = captureAPI();
      render(
        <Draft
          initial={{ press: { type: "keys", keys: "Ctrl+K", ...extra } }}
        />,
      );
      // Opening it changes nothing.
      expect(draft().press).toMatchObject(extra);
      await record("Ctrl+L");
      expect(draft()).toEqual({ press: keys("Ctrl+L") });
    },
  );

  it("leaves the 长按 and 双击 of the file as they are when the 点按 is recorded", async () => {
    const { record } = captureAPI();
    const hold = {
      type: "keys",
      keys: "F14",
      mode: "tap",
      repeat: { style: "tap", rateHz: 8 },
    } as const;
    const doubleTap = { type: "keys", keys: "F15", mode: "tap" } as const;
    render(
      <Draft
        initial={{
          tap: { type: "keys", keys: "F13", mode: "tap" },
          hold,
          doubleTap,
        }}
      />,
    );
    await record("Ctrl+K");
    expect(draft().tap).toEqual(keys("Ctrl+K"));
    expect(draft().hold).toEqual(hold);
    expect(draft().doubleTap).toEqual(doubleTap);
  });

  it("is written as one held shortcut when a sequence goes down to one step", () => {
    captureAPI();
    render(
      <Draft
        initial={{ press: { type: "keys", keys: ["F13", "F14"], mode: "tap" } }}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "删除第 1 步" }));
    expect(draft().press).toEqual(keys("F14"));
    expect(shortcutValue()).toBe("F14");
  });

  it("is a list that taps while it has several steps", () => {
    captureAPI();
    render(<Draft initial={{ press: keys("F13") }} />);
    fireEvent.click(screen.getByRole("button", { name: "增加动作序列" }));
    fireEvent.click(screen.getByRole("menuitem", { name: "快捷键" }));
    expect(draft().press).toEqual({
      type: "keys",
      keys: ["F13", ""],
      mode: "tap",
    });
  });
});

describe("the advanced settings", () => {
  const fields = () => ({
    hold: screen.queryByLabelText("触发长按时间（ms）") !== null,
    multi: screen.queryByLabelText("连击间隔（ms）") !== null,
    policy: screen.queryByText("判定长按前按下其他按键时") !== null,
    press: screen.queryByLabelText("点按时长（ms）") !== null,
    gap: screen.queryByLabelText("点按间隔（ms）") !== null,
  });

  it("show the long-press delay and the multi-tap window only where the key has what they act on", () => {
    captureAPI();
    const cases: [ProfileBinding, ReturnType<typeof fields>][] = [
      [
        { press: keys("F13") },
        { hold: false, multi: false, policy: false, press: true, gap: true },
      ],
      [
        { tap: keys("F13"), hold: keys("F14") },
        { hold: true, multi: false, policy: true, press: true, gap: true },
      ],
      [
        { tap: keys("F13"), doubleTap: keys("F14") },
        { hold: false, multi: true, policy: false, press: true, gap: true },
      ],
      [
        { press: keys("F13"), tripleTap: keys("F14") },
        { hold: false, multi: true, policy: false, press: true, gap: true },
      ],
      [
        { press: keys("F13"), quadTap: keys("F14") },
        { hold: false, multi: true, policy: false, press: true, gap: true },
      ],
    ];
    for (const [initial, expected] of cases) {
      render(<Draft initial={initial} />);
      fireEvent.click(screen.getByText("高级"));
      expect(fields(), JSON.stringify(initial)).toEqual(expected);
      cleanup();
    }
  });

  it("show a value the file sets, and keep it when another changes", () => {
    captureAPI();
    render(
      <Draft
        initial={{
          press: keys("F13"),
          policy: "balanced",
          timing: { holdMs: 500, multiTapMs: 250 },
        }}
      />,
    );
    fireEvent.click(screen.getByText("高级"));
    expect(fields()).toEqual({
      hold: true,
      multi: true,
      policy: true,
      press: true,
      gap: true,
    });
    const field = screen.getByLabelText("点按时长（ms）");
    fireEvent.change(field, { target: { value: "40" } });
    fireEvent.blur(field);
    expect(draft().timing).toEqual({
      holdMs: 500,
      multiTapMs: 250,
      tapPressMs: 40,
    });
    expect(draft().policy).toBe("balanced");
  });

  it("show the hold fields only for a hold or a hold value, not for a multi-tap value", () => {
    captureAPI();
    render(
      <Draft initial={{ press: keys("F13"), timing: { multiTapMs: 250 } }} />,
    );
    fireEvent.click(screen.getByText("高级"));
    expect(fields()).toMatchObject({ hold: false, multi: true, policy: false });
  });

  it("name the scan code switch as the drawer does, and say it ignores the layout", () => {
    captureAPI();
    render(<Draft initial={{ press: keys("F13") }} />);
    fireEvent.click(screen.getByText("高级"));
    const row = screen
      .getByRole("switch", { name: "映射扫描码" })
      .closest(".drawer-option");
    expect(row?.textContent).toContain("不受输入法或键盘布局影响");
    expect(screen.queryByText("按物理位置")).toBeNull();
    cleanup();
    render(<Draft language="en" initial={{ press: keys("F13") }} />);
    fireEvent.click(screen.getByText("Advanced"));
    expect(screen.getByRole("switch", { name: "Map scan code" })).toBeDefined();
    expect(
      screen.getByText(/independent of the input method or layout/),
    ).toBeDefined();
  });
});
