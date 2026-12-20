import { execFile } from "node:child_process";
import { mkdtemp, readdir, readFile, rm, stat } from "node:fs/promises";
import { basename, join } from "node:path";
import { promisify } from "node:util";
import {
  app,
  type BrowserWindow,
  dialog,
  Menu,
  nativeImage,
  Tray,
} from "electron";
import type { InstalledApp } from "../shared/api";
import type { EditorHandler } from "./library-handlers";
import { validateToggle } from "./security";

const run = promisify(execFile);
const bundles = new Map<string, InstalledApp>();
// Only Main supplies paths, from a known application directory or the
// native picker. Profile rules match the executable's name, never a title.
async function program(path: string) {
  if (!path.endsWith(".app")) throw new Error("Select an application");
  const contents = join(path, "Contents");
  const { stdout } = await run(
    "/usr/bin/plutil",
    [
      "-extract",
      "CFBundleExecutable",
      "raw",
      "-o",
      "-",
      join(contents, "Info.plist"),
    ],
    { timeout: 2000, maxBuffer: 4096 },
  );
  const exe = stdout.trim();
  if (
    !exe ||
    exe === "." ||
    exe === ".." ||
    /[\\/:*?"<>|]/.test(exe) ||
    !(await stat(join(contents, "MacOS", exe))).isFile()
  )
    throw new Error("Invalid application");
  const item = { name: basename(path, ".app"), exe, path };
  bundles.set(path, item);
  return item;
}
// Read the bundle icon directly. getFileIcon on .app directories can
// terminate the Electron main process on macOS.
async function bundleIcon(path: string) {
  try {
    const { stdout } = await run(
      "/usr/bin/plutil",
      [
        "-extract",
        "CFBundleIconFile",
        "raw",
        "-o",
        "-",
        join(path, "Contents/Info.plist"),
      ],
      { timeout: 2000, maxBuffer: 4096 },
    );
    let name = stdout.trim();
    if (!name || basename(name) !== name) return "";
    if (!name.endsWith(".icns")) name += ".icns";
    const dir = await mkdtemp(join(app.getPath("temp"), "padmate-icon-"));
    try {
      const out = join(dir, "icon.png");
      await run(
        "/usr/bin/sips",
        [
          "-s",
          "format",
          "png",
          "--resampleHeightWidth",
          "96",
          "96",
          join(path, "Contents/Resources", name),
          "--out",
          out,
        ],
        { timeout: 3000 },
      );
      return `data:image/png;base64,${await readFile(out, "base64")}`;
    } finally {
      await rm(dir, { recursive: true, force: true });
    }
  } catch {
    return "";
  }
}
const icons = new Map<string, Promise<string>>();
const lanes = Array.from({ length: 4 }, () => Promise.resolve(""));
function cachedIcon(path: string) {
  const found = icons.get(path);
  if (found) return found;
  const index = icons.size % lanes.length;
  const result = lanes[index].then(() => bundleIcon(path));
  lanes[index] = result;
  icons.set(path, result);
  return result;
}
let scan: Promise<InstalledApp[]> | undefined;
async function installed() {
  const paths: string[] = [];
  for (const dir of [
    "/Applications",
    "/System/Applications",
    "/System/Applications/Utilities",
    join(app.getPath("home"), "Applications"),
  ]) {
    for (const name of await readdir(dir).catch(() => []))
      if (name.endsWith(".app")) paths.push(join(dir, name));
  }
  const result: InstalledApp[] = [];
  await Promise.all(
    Array.from({ length: 4 }, async () => {
      while (paths.length) {
        const path = paths.pop();
        if (!path) break;
        try {
          result.push(await program(path));
        } catch {
          /* Ignore incomplete bundles. */
        }
      }
    }),
  );
  return result.sort((a, b) => a.name.localeCompare(b.name));
}
export function macHandlers(
  window: () => BrowserWindow | undefined,
  installedBuild: boolean,
): Record<string, EditorHandler> {
  const handlers: Record<string, EditorHandler> = {
    appsInstalled: {
      count: 0,
      run: () => {
        scan = installed();
        return scan;
      },
    },
    appBrowse: {
      count: 0,
      run: async () => {
        const owner = window();
        if (!owner) throw new Error("UI closed");
        const result = await dialog.showOpenDialog(owner, {
          properties: ["openFile"],
          filters: [{ name: "Application", extensions: ["app"] }],
        });
        if (result.canceled) return null;
        return program(result.filePaths[0]);
      },
    },
    appIcon: {
      count: 1,
      run: async (path) =>
        typeof path === "string" && bundles.has(path) ? cachedIcon(path) : "",
    },
    appPath: {
      count: 1,
      run: async (exe) => {
        if (typeof exe !== "string") return "";
        scan ??= installed();
        await scan;
        return (
          Array.from(bundles.values()).find((item) => item.exe === exe)?.path ??
          ""
        );
      },
    },
  };
  if (installedBuild) {
    const state = () => {
      const enabled = app.getLoginItemSettings().openAtLogin;
      return { available: true, current: enabled, enabled, mode: "inject" };
    };
    handlers.startupGet = { count: 0, run: state };
    handlers.startupSet = {
      count: 1,
      run: (value) => {
        app.setLoginItemSettings({ openAtLogin: validateToggle(value) });
        return state();
      },
    };
  }
  return handlers;
}

let tray: Tray | undefined;
export function macMenu(
  show: () => void,
  call: (method: string) => Promise<unknown> | undefined,
  quit: () => void,
) {
  tray = new Tray(nativeImage.createEmpty());
  tray.setTitle("Padmate");
  const invoke = (method: string) => call(method)?.catch(() => show());
  const zh = app.getLocale().startsWith("zh");
  tray.setContextMenu(
    Menu.buildFromTemplate([
      { label: zh ? "打开 Padmate" : "Show Padmate", click: show },
      { type: "separator" },
      {
        label: zh ? "暂停映射" : "Pause mapping",
        click: () => invoke("engine.pause"),
      },
      {
        label: zh ? "恢复映射" : "Resume mapping",
        click: () => invoke("engine.resume"),
      },
      {
        label: zh ? "释放所有按键" : "Release all keys",
        click: () => invoke("engine.releaseAll"),
      },
      { type: "separator" },
      { label: zh ? "退出并停止映射" : "Quit and stop mapping", click: quit },
    ]),
  );
}
