import { useState } from "react";
import {
  chordModifiers,
  modifierOrder,
  mouseButtons,
  normaliseChord,
} from "../editor/shortcut-keys";
import { chordKeys } from "../ui/Keycaps";
import { MAX_CAPTURE_KEYS } from "./capture-recorder";

const choices = [
  ..."ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-=[];'\\,./`",
  "Space",
  "Tab",
  "Enter",
  "Esc",
  "Backspace",
  "Delete",
  "Up",
  "Down",
  "Left",
  "Right",
  "Home",
  "End",
  "PageUp",
  "PageDown",
  ...Array.from({ length: 20 }, (_, i) => `F${i + 1}`),
  ...mouseButtons,
];

export function MacShortcut({
  value,
  onChange,
  en,
}: {
  value: string;
  onChange: (chord: string) => void;
  en: boolean;
}) {
  const [open, setOpen] = useState(false);
  const current = normaliseChord(value)?.split("+") ?? [];
  const [mods, setMods] = useState(() =>
    modifierOrder.filter((m) => current.includes(m)),
  );
  const [key, setKey] = useState(
    () => choices.find((k) => current.includes(k)) ?? "",
  );
  const [option, setOption] = useState(() =>
    /^(ralt|altright|altgr)$/i.test(chordModifiers(value).Alt ?? "")
      ? "RAlt"
      : "LAlt",
  );
  const parts = [
    ...mods.map((m) => (m === "Alt" ? option : m)),
    ...(key ? [key] : []),
  ];
  return (
    <div className="mac-shortcut">
      <button
        type="button"
        className="btn-ghost drawer-link"
        aria-expanded={open}
        onClick={() => setOpen(!open)}
      >
        {en ? "Choose shortcut manually" : "手动设置快捷键"}
      </button>
      {open && (
        <>
          <div>
            {en
              ? "Choose keys without triggering a system shortcut."
              : "直接选择按键，避免触发其他应用的全局快捷键。"}
          </div>
          {modifierOrder.map((m) => (
            <label key={m}>
              <input
                type="checkbox"
                checked={mods.includes(m)}
                onChange={() =>
                  setMods(
                    modifierOrder.filter((name) =>
                      name === m ? !mods.includes(m) : mods.includes(name),
                    ),
                  )
                }
              />
              {chordKeys(m)[0]}
            </label>
          ))}
          {mods.includes("Alt") && (
            <select
              aria-label={en ? "Option key" : "Option 位置"}
              value={option}
              onChange={(e) => setOption(e.target.value)}
            >
              <option value="LAlt">{en ? "Left Option" : "左 Option"}</option>
              <option value="RAlt">{en ? "Right Option" : "右 Option"}</option>
            </select>
          )}
          <select
            aria-label={en ? "Main key" : "主键"}
            value={key}
            onChange={(e) => setKey(e.target.value)}
          >
            <option value="">{en ? "Modifiers only" : "仅修饰键"}</option>
            {choices.map((k) => (
              <option key={k} value={k}>
                {chordKeys(k, en ? "en" : "zh-CN")[0]}
              </option>
            ))}
          </select>
          <button
            className="btn"
            type="button"
            disabled={!parts.length || parts.length > MAX_CAPTURE_KEYS}
            onClick={() => {
              onChange(parts.join("+"));
              setOpen(false);
            }}
          >
            {en ? "Apply shortcut" : "应用快捷键"}
          </button>
          {parts.length > MAX_CAPTURE_KEYS &&
            (en ? "Choose up to three keys" : "最多选择三个键")}
        </>
      )}
    </div>
  );
}

export function isMacDrag(value: unknown) {
  if (typeof value !== "string" || !navigator.platform?.startsWith("Mac"))
    return false;
  const key = normaliseChord(value)?.split("+").at(-1);
  return mouseButtons.some((button) => button === key);
}
