import type { Profile, ProfileBinding } from "../../shared/generated/schema";
import { baseBinding, usedGestures } from "../editor/editor-model";
import {
  type BindingControl,
  type DirectionGroup,
  directionControls,
  setAnalogSettings,
  setControlBinding,
} from "./analog-editor";

export type AnalogPreset = "arrows" | "wasd" | "scroll";

/** Keys each preset sends for up, right, down and left. */
export const presetKeys: Record<AnalogPreset, readonly string[]> = {
  scroll: ["WheelUp", "WheelRight", "WheelDown", "WheelLeft"],
  arrows: ["Up", "Right", "Down", "Left"],
  // Physical positions, so the preset works on any keyboard layout.
  wasd: ["KeyW", "KeyD", "KeyS", "KeyA"],
};

export interface PresetChange {
  control: BindingControl;
  binding: ProfileBinding;
}

/**
 * Cardinal bindings of the edited key set that a preset would replace: any
 * with a gesture or a block (ADR-0012 asks before a block is replaced). A
 * display name alone is kept by the preset, so it is not a change.
 */
export function presetChanges(
  profile: Profile,
  group: DirectionGroup,
): PresetChange[] {
  return directionControls(group, "standard")
    .map((control) => ({ control, binding: baseBinding(profile, control) }))
    .filter(
      ({ binding }) => usedGestures(binding).length > 0 || !!binding.block,
    );
}

/**
 * The direction mode a preset switches to: a stick sends one direction at a
 * time (the only direction mode the drawer offers) and a d-pad
 * presses its four buttons on their own.
 */
export function presetMode(group: DirectionGroup) {
  return group === "dpad" ? "buttons" : "fourWay";
}

// Only the four cardinal bindings of the edited key set are replaced; their
// labels stay. Analog settings are profile-wide, so only the mode changes.
export function applyAnalogPreset(
  profile: Profile,
  group: DirectionGroup,
  preset: AnalogPreset,
): Profile {
  let next = setAnalogSettings(profile, group, {
    ...profile.analog?.[group],
    mode: presetMode(group),
  });
  const keys = presetKeys[preset];
  directionControls(group, "standard").forEach((control, index) => {
    const label = baseBinding(profile, control).label;
    next = setControlBinding(next, control, {
      ...(label === undefined ? {} : { label }),
      press:
        preset === "scroll" && group !== "dpad"
          ? {
              type: "keys",
              keys: keys[index] ?? "WheelUp",
              mode: "tap",
              repeat: { style: "tap", delayMs: 0, minRateHz: 2, rateHz: 24 },
            }
          : { type: "keys", keys: keys[index] ?? "Up", mode: "hold" },
    });
  });
  return next;
}

// Recognize the preset from the four bindings so exported profiles need no
// extra metadata. Leave individually tuned or scripted directions alone.
export function scrollRates(profile: Profile, group: "ls" | "rs") {
  let rates: { minRateHz: number; rateHz: number } | undefined;
  for (const [i, control] of directionControls(group, "standard").entries()) {
    const action = baseBinding(profile, control).press;
    if (
      action?.type !== "keys" ||
      action.keys !== presetKeys.scroll[i] ||
      action.mode !== "tap" ||
      action.repeat?.style !== "tap"
    )
      return;
    const { minRateHz, rateHz } = action.repeat;
    if (!minRateHz || !rateHz || rateHz > 25 || minRateHz > rateHz) return;
    if (rates && (rates.minRateHz !== minRateHz || rates.rateHz !== rateHz))
      return;
    rates = { minRateHz, rateHz };
  }
  return rates;
}
export function setScrollRates(
  profile: Profile,
  group: "ls" | "rs",
  rates: { minRateHz: number; rateHz: number },
) {
  if (!scrollRates(profile, group)) return profile;
  let next = profile;
  for (const control of directionControls(group, "standard")) {
    const binding = baseBinding(profile, control);
    const press = binding.press;
    if (press?.type !== "keys") return profile;
    next = setControlBinding(next, control, {
      ...binding,
      press: { ...press, repeat: { ...press.repeat, ...rates } },
    });
  }
  return next;
}
