// Dragging one key's chip onto another's swaps what the two keys do
// (ADR-0013). The model of it: which chips take part, and the swap itself.
import type { Profile, ProfileBinding } from "../../shared/generated/schema";
import {
  BASE_LAYER,
  bindingAt,
  canonicalControl,
  type FunctionKey,
  functionSetId,
  hasDepth,
  isIgnoredControl,
  type KeyView,
  setBinding,
  withNewFunctionSet,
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

/** A key in one of the two sets of a profile: the usual one or the function set. */
export interface SwapEnd {
  key: string;
  set: KeyView;
}

/**
 * profile with the whole bindings at two places swapped: every gesture, label,
 * haptic, timing and policy. A place is a key (a swapKey result) in one of the
 * two sets, "normal" (the base layer) or "function" (the function set), so the
 * keys may be in different sets, and one key may swap its two sets. A place
 * with nothing hands its place over: the other binding moves and its old place
 * is emptied. The profile itself when there is nothing to swap. Works on the
 * whole profile, not on a swapView of it.
 */
export function swapAcross(
  profile: Profile,
  from: SwapEnd,
  to: SwapEnd,
): Profile {
  if (
    from.set === to.set &&
    canonicalControl(from.key) === canonicalControl(to.key)
  )
    return profile;
  const current =
    from.set === "function" || to.set === "function"
      ? withNewFunctionSet(profile)
      : profile;
  const layer = (set: KeyView) =>
    set === "function" ? functionSetId : BASE_LAYER;
  const first = bindingAt(current, layer(from.set), from.key);
  const second = bindingAt(current, layer(to.set), to.key);
  if (isEmpty(first) && isEmpty(second)) return profile;
  // The daemon refuses minRateHz on a key without depth.
  const moved = (binding: ProfileBinding, key: string) =>
    hasDepth(key) ? binding : withoutMinRate(binding);
  return setBinding(
    setBinding(current, layer(from.set), from.key, moved(second, from.key)),
    layer(to.set),
    to.key,
    moved(first, to.key),
  );
}
