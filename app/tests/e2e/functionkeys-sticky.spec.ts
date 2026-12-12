import { readFile, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { type ElectronApplication, expect, test } from "@playwright/test";
import type { PadsListResult } from "../../src/shared/pads";
import { editorFixture } from "./editor-fixture";
import { FixtureClient } from "./fixture-client";
import { cleanup, launch } from "./helpers";

// The sticky function key: with the switch of Settings → 手柄设置 on, a tap on
// the function key (Start on the fake pad) makes the next key use the function
// set, once. With it off, the tap does nothing and the keys stay as they were.

/** The name of the fake controller. */
const FAKE_PAD = "padmate IPC fake gamepad";

const tap = (keys: string) => ({ type: "keys", keys, mode: "tap" });

/** The chords the daemon says it would type since the events were cleared. */
function chords(client: FixtureClient): string[] {
  return client.events
    .filter((event) => event.topic === "output.preview")
    .map((event) => String(event.data.chord));
}

/** Presses and releases a control, with nothing pressed in between. */
async function click(client: FixtureClient, control: string) {
  await client.call("fake.press", { control });
  await client.call("fake.release", { control });
}

test("the sticky function key switch of Settings → 手柄设置 is written to config.json, and a tap on the function key makes the next key use the function set once; off, the tap does nothing", async () => {
  test.setTimeout(120000);
  const f = await editorFixture();
  await writeFile(
    join(f.path, "data", "profiles", "paint", "profile.json"),
    JSON.stringify({
      schemaVersion: 1,
      name: "Sticky",
      layers: {
        base: {
          south: { label: "Undo", press: tap("F18") },
          east: { press: tap("F20") },
        },
      },
      functionSet: { east: { press: tap("F21") } },
    }),
  );
  let app: ElectronApplication | undefined;
  let client: FixtureClient | undefined;
  try {
    const opened = await launch(f);
    app = opened.app;
    const page = opened.page;
    const live = await FixtureClient.connect(f);
    client = live;
    const configFile = join(f.path, "data", "config.json");
    const key = (await live.call<PadsListResult>("pads.list")).pads[0].key;
    const sticky = async () =>
      JSON.parse(await readFile(configFile, "utf8")).devices?.[key]
        ?.functionKeySticky;

    // Off by default: a tap on the function key does nothing, and East is
    // what it was.
    live.events.length = 0;
    await click(live, "start");
    await click(live, "east");
    await expect.poll(() => chords(live)).toContain("F20");
    expect(chords(live)).toEqual(["F20"]);

    await page.getByRole("button", { name: "设置", exact: true }).click();
    await page.getByRole("button", { name: "打开手柄设置" }).click();
    const section = page.getByRole("region", { name: FAKE_PAD });
    const toggle = section.getByRole("switch", { name: "功能键粘滞" });
    await expect(toggle).toHaveAttribute("aria-checked", "false");
    await toggle.click();
    await expect(page.locator(".page-autosave")).toHaveAttribute(
      "data-state",
      "saved",
    );
    await expect(toggle).toHaveAttribute("aria-checked", "true");
    await expect.poll(sticky).toBe(true);

    // On: tap the function key, then East uses the function set; the next
    // East is the usual one again, because the tap served once.
    live.events.length = 0;
    await click(live, "start");
    await click(live, "east");
    await expect.poll(() => chords(live)).toContain("F21");
    await click(live, "east");
    await expect.poll(() => chords(live)).toContain("F20");
    expect(chords(live)).toEqual(["F21", "F20"]);

    // Holding the function key still works as it did.
    live.events.length = 0;
    await live.call("fake.press", { control: "start" });
    await click(live, "east");
    await live.call("fake.release", { control: "start" });
    await expect.poll(() => chords(live)).toContain("F21");
    // And the release of a hold is no tap: East is the usual one now.
    await click(live, "east");
    await expect.poll(() => chords(live)).toContain("F20");
    expect(chords(live)).toEqual(["F21", "F20"]);

    // Off again: the member leaves config.json, and a tap does nothing.
    await toggle.click();
    await expect(toggle).toHaveAttribute("aria-checked", "false");
    await expect.poll(sticky).toBeUndefined();
    live.events.length = 0;
    await click(live, "start");
    await click(live, "east");
    await expect.poll(() => chords(live)).toContain("F20");
    expect(chords(live)).toEqual(["F20"]);
  } finally {
    client?.close();
    await cleanup(f, app);
  }
});
