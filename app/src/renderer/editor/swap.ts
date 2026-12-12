// Dragging one key's chip onto another's swaps what the two keys do
// (ADR-0013). The model of it: which chips take part, and the swap itself.
import type { Profile, ProfileBinding } from "../../shared/generated/schema";
import {
  bindingAt,
  canonicalControl,
  type FunctionKey,
  hasDepth,
  isIgnoredControl,
  setBinding,
  withoutMinRate,
} from "./editor-model";

/**
 * The binding key a chip swaps (the key its drawer edits), or null for a chip
 * that does not take part: a stick's movement cell, the function key and the
 * Xbox button. A trigger swaps only its button (lt, rt), never its analog
 * settings; the press cell of a stick swaps the stick's own binding.
 */
export function swapKey(
  control: string,
  functionKey: FunctionKey,
): string | null {
  if (control === "leftstick" || control === "rightstick") return null;
  if (isIgnoredControl(control, functionKey)) return null;
  if (control === "lefttrigger") return "lt";
  if (control === "righttrigger") return "rt";
  if (control === "leftstick.press") return "leftstick";
  if (control === "rightstick.press") return "rightstick";
  return canonicalControl(control);
}

const isEmpty = (binding: ProfileBinding) => Object.keys(binding).length === 0;

/**
 * profile with the whole bindings of keys a and b (swapKey results) swapped in
 * its base layer: every gesture, label, haptic, timing and policy. A key with
 * nothing hands its place over: the other binding moves and its old place is
 * emptied. The profile itself when there is nothing to swap. Use swapView to
 * swap in the function set.
 */
export function swapBindings(profile: Profile, a: string, b: string): Profile {
  if (canonicalControl(a) === canonicalControl(b)) return profile;
  const first = bindingAt(profile, "base", a);
  const second = bindingAt(profile, "base", b);
  if (isEmpty(first) && isEmpty(second)) return profile;
  // The daemon refuses minRateHz on a key without depth.
  const moved = (binding: ProfileBinding, to: string) =>
    hasDepth(to) ? binding : withoutMinRate(binding);
  return setBinding(
    setBinding(profile, "base", a, moved(second, a)),
    "base",
    b,
    moved(first, b),
  );
}
