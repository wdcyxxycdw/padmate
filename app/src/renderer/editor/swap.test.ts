import { describe, expect, it } from "vitest";
import type { Profile } from "../../shared/generated/schema";
import { bindingAt, swapView } from "./editor-model";
import { swapBindings, swapKey } from "./swap";

const keys = (text: string) => ({ type: "keys" as const, keys: text });

const base = (layer: Record<string, unknown>): Profile =>
  ({
    schemaVersion: 1,
    name: "Swap",
    layers: { base: layer },
  }) as Profile;

describe("swapKey", () => {
  it.each([
    ["south", "start", "south"],
    ["dpad.up", "start", "dpad.up"],
    ["leftshoulder", "start", "leftshoulder"],
    ["lefttrigger", "start", "lt"],
    ["righttrigger", "start", "rt"],
    ["leftstick.press", "start", "leftstick"],
    ["rightstick.press", "start", "rightstick"],
    ["paddle1", "start", "paddle1"],
    ["touchpad", "start", "touchpad"],
    ["misc1", "start", "misc1"],
    // Menu is the function key by default; View is a key then.
    ["back", "start", "back"],
    ["back", "leftshoulder", "back"],
  ])("%s with %s as function key swaps %s", (control, functionKey, want) => {
    expect(swapKey(control, functionKey as "start")).toBe(want);
  });

  it.each([
    ["leftstick", "start"],
    ["rightstick", "start"],
    ["start", "start"],
    ["back", "back"],
    ["leftshoulder", "leftshoulder"],
    ["lefttrigger", "lt"],
    ["righttrigger", "rt"],
    ["guide", "start"],
  ])("%s with %s as function key takes no part", (control, functionKey) => {
    expect(swapKey(control, functionKey as "start")).toBeNull();
  });

  it("lets the other trigger and the stick press through when one is the function key", () => {
    expect(swapKey("righttrigger", "lt")).toBe("rt");
    expect(swapKey("leftstick.press", "lt")).toBe("leftstick");
  });
});

describe("swapBindings", () => {
  const both = base({
    east: { press: keys("Space") },
    south: { label: "Undo", tap: keys("Ctrl+Z"), haptic: { type: "tick" } },
    north: { tap: keys("B") },
  });

  it("swaps the whole bindings of two keys, in place", () => {
    const next = swapBindings(both, "south", "east");
    expect(bindingAt(next, "base", "south")).toEqual({
      press: keys("Space"),
    });
    expect(bindingAt(next, "base", "east")).toEqual(
      bindingAt(both, "base", "south"),
    );
    // The other keys and the order of the file stay.
    expect(Object.keys(next.layers.base)).toEqual(["east", "south", "north"]);
    expect(next.layers.base.north).toEqual(both.layers.base.north);
    // The input is not touched.
    expect(bindingAt(both, "base", "south").label).toBe("Undo");
  });

  it("is its own inverse", () => {
    expect(
      swapBindings(swapBindings(both, "south", "east"), "east", "south"),
    ).toEqual(both);
  });

  it("moves the binding to a key with none, and removes it from where it was", () => {
    const next = swapBindings(both, "south", "west");
    expect(bindingAt(next, "base", "west")).toEqual(
      bindingAt(both, "base", "south"),
    );
    expect("south" in next.layers.base).toBe(false);
    // The other direction.
    const back = swapBindings(both, "west", "east");
    expect(bindingAt(back, "base", "west")).toEqual({ press: keys("Space") });
    expect("east" in back.layers.base).toBe(false);
  });

  it("returns the profile itself when both keys are empty or the same", () => {
    expect(swapBindings(both, "west", "dpad.up")).toBe(both);
    expect(swapBindings(both, "south", "south")).toBe(both);
    // An empty binding counts as none.
    const hollow = base({ west: {} });
    expect(swapBindings(hollow, "west", "dpad.up")).toBe(hollow);
  });

  it("matches aliases written in the file and writes the canonical name in place", () => {
    const aliased = base({
      a: { tap: keys("A1") },
      b: { tap: keys("B1") },
      dpup: { tap: keys("Up") },
    });
    const next = swapBindings(aliased, "south", "east");
    expect(Object.keys(next.layers.base)).toEqual(["south", "east", "dpup"]);
    expect(next.layers.base.south).toEqual({ tap: keys("B1") });
    expect(next.layers.base.east).toEqual({ tap: keys("A1") });
    const up = swapBindings(aliased, "dpad.up", "south");
    expect(bindingAt(up, "base", "dpup")).toEqual({ tap: keys("A1") });
    expect(bindingAt(up, "base", "a")).toEqual({ tap: keys("Up") });
  });

  it("swaps only the button of a trigger, not its analog settings", () => {
    const profile = {
      ...base({
        lt: { press: keys("Q") },
        "lt.full": { press: keys("W") },
        "lefttrigger+": { press: keys("E") },
        south: { tap: keys("S") },
      }),
      analog: { lt: { press: 0.4 } },
    } as unknown as Profile;
    const next = swapBindings(profile, "lt", "south");
    expect(next.layers.base.lt).toEqual({ tap: keys("S") });
    expect(next.layers.base.south).toEqual({ press: keys("Q") });
    expect(next.layers.base["lt.full"]).toEqual({ press: keys("W") });
    expect(next.layers.base["lefttrigger+"]).toEqual({ press: keys("E") });
    expect(next.analog).toEqual(profile.analog);
  });

  it("swaps the click of a stick, not its directions", () => {
    const profile = base({
      leftstick: { tap: keys("L3") },
      "ls.up": { press: keys("W") },
      south: { tap: keys("S") },
    });
    const next = swapBindings(profile, "leftstick", "south");
    expect(next.layers.base.leftstick).toEqual({ tap: keys("S") });
    expect(next.layers.base.south).toEqual({ tap: keys("L3") });
    expect(next.layers.base["ls.up"]).toEqual({ press: keys("W") });
  });

  it("takes minRateHz out where the key has no depth, and keeps it where it has", () => {
    const repeat = { delayMs: 300, rateHz: 10, minRateHz: 2 };
    const profile = base({
      lt: { press: { type: "keys", keys: "Q", mode: "hold", repeat } },
      south: { press: { type: "keys", keys: "S", mode: "hold", repeat } },
    });
    const next = swapBindings(profile, "lt", "south");
    const moved = (key: string) =>
      (bindingAt(next, "base", key).press as unknown as { repeat: object })
        .repeat;
    // lt has depth: south's binding keeps it there; south does not.
    expect(moved("lt")).toEqual(repeat);
    expect(moved("south")).toEqual({ delayMs: 300, rateHz: 10 });
  });

  it("does not touch the function set of the base view", () => {
    const profile = {
      ...base({ south: { tap: keys("S") }, east: { tap: keys("E") } }),
      functionSet: { south: { tap: keys("F") } },
    } as unknown as Profile;
    const next = swapBindings(profile, "south", "east");
    expect(next.functionSet).toEqual(profile.functionSet);
  });

  it("swaps the function set through swapView, and leaves the base alone", () => {
    const profile = {
      ...base({ south: { tap: keys("S") }, east: { tap: keys("E") } }),
      functionSet: { south: { tap: keys("F") } },
    } as unknown as Profile;
    const next = swapView(
      swapBindings(swapView(profile, "function"), "south", "east"),
      "function",
    );
    expect(next.layers.base).toEqual(profile.layers.base);
    // east had nothing in the set: south's binding moved there.
    expect(next.functionSet).toEqual({ east: { tap: keys("F") } });
  });
});
