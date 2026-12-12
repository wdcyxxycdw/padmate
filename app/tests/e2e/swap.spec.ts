import { writeFile } from "node:fs/promises";
import { join } from "node:path";
import {
  type ElectronApplication,
  expect,
  type Locator,
  type Page,
  test,
} from "@playwright/test";
import type { ProfileDocument } from "../../src/shared/api";
import { editorFixture } from "./editor-fixture";
import { FixtureClient } from "./fixture-client";
import { cleanup, launch } from "./helpers";

// Dragging one key's chip onto a half of another's swaps the two bindings, in
// the normal set or the function set, saved at once and undone in one step
// (ADR-0013). No script owns a key in this profile.

const tap = (keys: string) => ({ type: "keys", keys, mode: "tap" });

const south = { label: "Undo", press: tap("F18") };
const east = { label: "Redo", press: tap("F20") };
const west = {
  label: "Hold",
  press: { type: "keys", keys: "F19", mode: "hold" },
};

/** profile.json of the paint profile, as the daemon has it on disk. */
async function onDisk(client: FixtureClient) {
  return JSON.parse(
    (await client.call<ProfileDocument>("profiles.get", { id: "paint" })).text,
  );
}

/** The chords the daemon says it would type since the events were cleared. */
function chords(client: FixtureClient): string[] {
  return client.events
    .filter((event) => event.topic === "output.preview")
    .map((event) => String(event.data.chord));
}

async function center(locator: Locator): Promise<{ x: number; y: number }> {
  const box = await locator.boundingBox();
  if (!box) throw new Error("no bounding box");
  return { x: box.x + box.width / 2, y: box.y + box.height / 2 };
}

/** Moves the mouse from one point to another in steps, like a hand. */
async function moveTo(page: Page, to: { x: number; y: number }) {
  await page.mouse.move(to.x, to.y, { steps: 12 });
}

/** Presses a control, waits for its chord, and lets go. */
async function chordOf(client: FixtureClient, control: string) {
  client.events.length = 0;
  await client.call("fake.press", { control });
  await expect.poll(() => chords(client).length).toBeGreaterThan(0);
  const seen = [...new Set(chords(client))];
  await client.call("fake.release", { control });
  return seen;
}

async function profileFile(
  f: { path: string },
  base: unknown,
  functionSet?: unknown,
) {
  await writeFile(
    join(f.path, "data", "profiles", "paint", "profile.json"),
    JSON.stringify({
      schemaVersion: 1,
      name: "Swap",
      layers: { base },
      ...(functionSet ? { functionSet } : {}),
    }),
  );
}

/** The chords of one press of a control while the function key (Start) is held. */
async function chordOfWithFunctionKey(client: FixtureClient, control: string) {
  client.events.length = 0;
  await client.call("fake.press", { control: "start" });
  await client.call("fake.press", { control });
  await expect.poll(() => chords(client).length).toBeGreaterThan(0);
  const seen = [...new Set(chords(client))];
  await client.call("fake.release", { control });
  await client.call("fake.release", { control: "start" });
  return seen;
}

/** Drags the chip of one key onto a half of another's, and lets go. */
async function dragOnto(page: Page, from: Locator, half: Locator) {
  const start = await center(from);
  await page.mouse.move(start.x, start.y);
  await page.mouse.down();
  // Past the threshold first: the halves are there only once the drag is on.
  await page.mouse.move(start.x + 10, start.y + 10, { steps: 3 });
  await expect(half).toBeVisible();
  await moveTo(page, await center(half));
  // While dragging: the chip stays where it is, every key is split in two,
  // and the half under the pointer is the one it is over.
  await expect(page.locator("[data-drag-source]")).toHaveCount(1);
  await expect(page.locator("[data-swap-set]").first()).toBeVisible();
  await expect(half).toHaveAttribute("data-drop-over", /.*/);
  await page.mouse.up();
  await expect(page.locator("[data-drag-source]")).toHaveCount(0);
  await expect(page.locator("[data-drop-over]")).toHaveCount(0);
}

const fnSouth = { label: "Zoom", press: tap("F22") };
const fnEast = { label: "Next", press: tap("F21") };
const fnWest = { label: "Prev", press: tap("F23") };

test("dragging South onto the Normal half of East swaps their bindings on disk and in the daemon, touches no other key, and Ctrl+Z takes both back", async () => {
  test.setTimeout(90000);
  const f = await editorFixture();
  await profileFile(f, { south, east, west });
  let app: ElectronApplication | undefined;
  let client: FixtureClient | undefined;
  try {
    const opened = await launch(f);
    app = opened.app;
    const page = opened.page;
    const live = await FixtureClient.connect(f);
    client = live;

    const from = page.locator('button[data-callout="south"]');
    const to = page.locator('button[data-callout="east"]');
    const half = to.locator('[data-swap-set="normal"]');
    await expect(from).toBeVisible();
    await expect(to).toBeVisible();
    const before = await onDisk(live);
    expect(before.layers.base).toEqual({ south, east, west });

    const start = await center(from);
    await page.mouse.move(start.x, start.y);
    await page.mouse.down();
    // Past the threshold first: the halves are there only once the drag is on.
    await page.mouse.move(start.x + 10, start.y + 10, { steps: 3 });
    await expect(half).toBeVisible();
    await moveTo(page, await center(half));
    // While dragging: South stays where it is and is the source, every key is
    // split in two, and the Normal half of East is the one it is over.
    await expect(page.locator("[data-drag-source]")).toHaveCount(1);
    await expect(
      from.locator('[data-swap-set="normal"][data-drag-source]'),
    ).toHaveCount(1);
    await expect(page.locator("[data-swap-set]").first()).toBeVisible();
    await expect(half).toHaveAttribute("data-drop-over", /.*/);
    await page.screenshot({
      path: test.info().outputPath("swap-dragging.png"),
    });
    await page.mouse.up();

    // Released: the markers go, no drawer opens, and the swap is saved.
    await expect(page.locator("[data-drag-source]")).toHaveCount(0);
    await expect(page.locator("[data-swap-set]")).toHaveCount(0);
    await expect(page.locator("[data-drop-over]")).toHaveCount(0);
    await expect(page.getByTestId("mapping-editor")).toBeHidden();
    await expect
      .poll(async () => (await onDisk(live)).layers.base.south)
      .toEqual(east);
    const swapped = await onDisk(live);
    expect(swapped.layers.base.east).toEqual(south);
    // The key nobody touched is word for word what it was.
    expect(swapped.layers.base.west).toEqual(west);
    expect(Object.keys(swapped.layers.base).sort()).toEqual([
      "east",
      "south",
      "west",
    ]);
    await expect(from).toContainText("Redo");
    await expect(to).toContainText("Undo");
    await page.screenshot({ path: test.info().outputPath("swap-done.png") });

    // The daemon uses them at once: South types what East did, and the other
    // way round.
    expect(await chordOf(live, "south")).toEqual(["F20"]);
    expect(await chordOf(live, "east")).toEqual(["F18"]);

    // One Ctrl+Z restores both.
    await from.focus();
    await page.keyboard.press("Control+Z");
    await expect
      .poll(async () => (await onDisk(live)).layers.base.south)
      .toEqual(south);
    const undone = await onDisk(live);
    expect(undone.layers.base.east).toEqual(east);
    expect(undone.layers.base.west).toEqual(west);
    await expect(page.getByTestId("mapping-editor")).toBeHidden();
  } finally {
    client?.close();
    await cleanup(f, app);
  }
});

test("a key let go on a function key, or dragged back to its own half, changes nothing", async () => {
  test.setTimeout(90000);
  const f = await editorFixture();
  await profileFile(f, { south, east, west });
  let app: ElectronApplication | undefined;
  let client: FixtureClient | undefined;
  try {
    const opened = await launch(f);
    app = opened.app;
    const page = opened.page;
    const live = await FixtureClient.connect(f);
    client = live;

    const from = page.locator('button[data-callout="south"]');
    // Start is the function key of the fake pad: a tag, not a key.
    const tag = page.locator('[data-callout="start"]');
    await expect(tag).toHaveText(/功能键/);
    const revision = (
      await live.call<ProfileDocument>("profiles.get", { id: "paint" })
    ).revision;

    const start = await center(from);
    await page.mouse.move(start.x, start.y);
    await page.mouse.down();
    await moveTo(page, await center(tag));
    await expect(page.locator("[data-drag-source]")).toHaveCount(1);
    await expect(page.locator("[data-drop-over]")).toHaveCount(0);
    await page.mouse.up();
    await expect(page.locator("[data-drag-source]")).toHaveCount(0);

    // Out into the open and back onto itself.
    await page.mouse.move(start.x, start.y);
    await page.mouse.down();
    await moveTo(page, { x: start.x + 40, y: start.y + 40 });
    // The middle of the chip is where its halves meet: aim at its own half.
    await moveTo(page, await center(from.locator('[data-swap-set="normal"]')));
    await expect(
      from.locator('[data-swap-set="normal"][data-drag-source]'),
    ).toHaveCount(1);
    // Over its own half: nothing to do.
    await page.mouse.up();
    await expect(page.locator("[data-drag-source]")).toHaveCount(0);
    // A drag is not a click: no drawer.
    await expect(page.getByTestId("mapping-editor")).toBeHidden();

    await page.waitForTimeout(500);
    const after = await live.call<ProfileDocument>("profiles.get", {
      id: "paint",
    });
    expect(after.revision).toBe(revision);
    expect(JSON.parse(after.text).layers.base).toEqual({ south, east, west });
  } finally {
    client?.close();
    await cleanup(f, app);
  }
});

test("dragging South onto the Function key half of East swaps South's normal binding with East's function binding, and Ctrl+Z takes both back", async () => {
  test.setTimeout(90000);
  const f = await editorFixture();
  await profileFile(f, { south, east, west }, { south: fnSouth, east: fnEast });
  let app: ElectronApplication | undefined;
  let client: FixtureClient | undefined;
  try {
    const opened = await launch(f);
    app = opened.app;
    const page = opened.page;
    const live = await FixtureClient.connect(f);
    client = live;

    const from = page.locator('button[data-callout="south"]');
    const half = page.locator(
      'button[data-callout="east"] [data-swap-set="function"]',
    );
    await expect(from).toBeVisible();
    const before = await onDisk(live);
    expect(before.layers.base).toEqual({ south, east, west });
    expect(before.functionSet).toEqual({ south: fnSouth, east: fnEast });

    await dragOnto(page, from, half);
    await expect(page.getByTestId("mapping-editor")).toBeHidden();
    await expect
      .poll(async () => (await onDisk(live)).layers.base.south)
      .toEqual(fnEast);
    const swapped = await onDisk(live);
    expect(swapped.functionSet.east).toEqual(south);
    // Nothing else moved.
    expect(swapped.layers.base.east).toEqual(east);
    expect(swapped.layers.base.west).toEqual(west);
    expect(swapped.functionSet.south).toEqual(fnSouth);

    // The daemon uses them at once: South types what East's function binding
    // did, and East with Start held types what South did.
    expect(await chordOf(live, "south")).toEqual(["F21"]);
    expect(await chordOfWithFunctionKey(live, "east")).toEqual(["F18"]);

    // One Ctrl+Z restores both sets.
    await from.focus();
    await page.keyboard.press("Control+Z");
    await expect
      .poll(async () => (await onDisk(live)).layers.base.south)
      .toEqual(south);
    const undone = await onDisk(live);
    expect(undone.functionSet).toEqual({ south: fnSouth, east: fnEast });
    expect(undone.layers.base).toEqual({ south, east, west });
    await expect(page.getByTestId("mapping-editor")).toBeHidden();
  } finally {
    client?.close();
    await cleanup(f, app);
  }
});

test("dragging South onto its own Function key half swaps the two sets of South, and Ctrl+Z takes it back", async () => {
  test.setTimeout(90000);
  const f = await editorFixture();
  await profileFile(f, { south, east, west }, { south: fnSouth, west: fnWest });
  let app: ElectronApplication | undefined;
  let client: FixtureClient | undefined;
  try {
    const opened = await launch(f);
    app = opened.app;
    const page = opened.page;
    const live = await FixtureClient.connect(f);
    client = live;

    const from = page.locator('button[data-callout="south"]');
    const half = from.locator('[data-swap-set="function"]');
    await expect(from).toBeVisible();

    await dragOnto(page, from, half);
    await expect(page.getByTestId("mapping-editor")).toBeHidden();
    await expect
      .poll(async () => (await onDisk(live)).layers.base.south)
      .toEqual(fnSouth);
    const swapped = await onDisk(live);
    expect(swapped.functionSet.south).toEqual(south);
    expect(swapped.functionSet.west).toEqual(fnWest);
    expect(swapped.layers.base.east).toEqual(east);
    expect(swapped.layers.base.west).toEqual(west);

    expect(await chordOf(live, "south")).toEqual(["F22"]);
    expect(await chordOfWithFunctionKey(live, "south")).toEqual(["F18"]);

    await from.focus();
    await page.keyboard.press("Control+Z");
    await expect
      .poll(async () => (await onDisk(live)).layers.base.south)
      .toEqual(south);
    const undone = await onDisk(live);
    expect(undone.functionSet).toEqual({ south: fnSouth, west: fnWest });
    expect(undone.layers.base).toEqual({ south, east, west });
    await expect(page.getByTestId("mapping-editor")).toBeHidden();
  } finally {
    client?.close();
    await cleanup(f, app);
  }
});
