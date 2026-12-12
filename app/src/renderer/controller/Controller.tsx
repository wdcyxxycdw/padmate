import {
  type CSSProperties,
  Fragment,
  type ReactNode,
  useEffect,
  useId,
  useRef,
  useState,
} from "react";
import { createPortal } from "react-dom";
import type { DeviceInfo } from "../../shared/api";
import {
  defaultFunctionKey,
  type FunctionKey,
  isFunctionKey,
  type KeyView,
} from "../editor/editor-model";
import type { Translate } from "../i18n";
import type { Language, PadInput } from "../state/store";
import { Icon } from "../ui/Icon";
import { Keycaps } from "../ui/Keycaps";
import { type ChipSwap, useChipSwap } from "./chip-swap";
import { calloutOf, stickPress } from "./control-callout";
import {
  type Callout,
  controllerCallouts,
  diagramHasControl,
  type ModelInfo,
  withArrangement,
} from "./controller-callouts";
import {
  type ChipInfo,
  type ChipSegment,
  functionKeyChip,
} from "./controller-chips";
import { covers, joyConKind } from "./controller-joycon-layout";
import { wideRowsOf } from "./controller-layout";
import {
  type ControllerFamily,
  controllerLabels,
  controlStrength,
  familyName,
  stickPush,
  triggerValue,
} from "./controller-model";
import { createControllerScene } from "./controller-scene";
import { stageKey } from "./controller-stage";
import { PadIcon, type PadIconSpec, padIcon, stickMoveIcon } from "./pad-icon";
import "./controller-3d.css";

const tx = (language: Language, zh: string, en: string) =>
  language === "en" ? en : zh;

interface ControllerProps {
  info: DeviceInfo;
  input?: PadInput;
  t: Translate;
  language?: Language;
  selectedControl?: string;
  onSelectControl?: (control: string) => void;
  /** A chip was right-clicked: it is selected first, then this runs. */
  onMenuControl?: (control: string) => void;
  /** What each chip shows; computed from the profile draft by ControllerWorkspace. */
  chips?: Record<string, ChipInfo>;
  /**
   * Whether a chip can be dragged onto another and be a drop target (the swap
   * of two keys). Without a set it asks about the dragged chip, in the set on
   * show; with one, about the chip as a drop target in that set. Both this and
   * onSwapControls turn dragging on.
   */
  canSwap?: (control: string, set?: KeyView) => boolean;
  /**
   * A chip was dropped on another: swap what the dragged control does in the
   * set on show with what the target does in the set given.
   */
  onSwapControls?: (from: string, to: string, set: KeyView) => void;
  /**
   * What each control that takes part in a swap does in each of the two sets.
   * While dragging, its chip shows both as halves. Left out for a controller
   * with no function key: the chips are not split then.
   */
  swapSets?: Record<string, SwapSets>;
  /** The set on show, where a drag comes from; the usual one by default. */
  view?: KeyView;
  /** Show the bottom hint (only while no drawer or editor notice is open). */
  hint?: boolean;
  /** The function key (ADR-0012), whose chip is only a tag; Menu by default. */
  functionKey?: FunctionKey;
  /**
   * Makes the scene. The app has one controller at a time and the default
   * shares one stage; a page that shows several (tests/preview) gives each
   * its own (createSceneWithOwnStage).
   */
  createScene?: typeof createControllerScene;
}

interface SwapSets {
  normal: ChipInfo;
  function: ChipInfo;
}

/** Printed face colors, matched by the label the controller reports. */
const faceColors: Partial<Record<ControllerFamily, Record<string, string>>> = {
  xbox: { A: "green", B: "red", X: "blue", Y: "yellow" },
  playstation: { "×": "ps-blue", "○": "red", "□": "pink", "△": "green" },
};

const glyphPaths: Record<string, ReactNode> = {
  view: (
    <>
      <rect x="3" y="7" width="12" height="12" rx="2" />
      <path d="M9 7V5h12v12h-2" />
    </>
  ),
  menu: <path d="M5 7h14M5 12h14M5 17h14" />,
  guide: <circle cx="12" cy="12" r="8" />,
  home: <path d="M4 11 12 4l8 7v9H4Z" />,
  capture: (
    <>
      <rect x="4" y="4" width="16" height="16" rx="3" />
      <circle cx="12" cy="12" r="4" />
    </>
  ),
  share: <path d="M12 15V4M8 8l4-4 4 4M5 13v6h14v-6" />,
  touchpad: <rect x="3" y="6" width="18" height="12" rx="3" />,
};

/** Icon for a system button whose printed name is too long for a badge. */
function systemGlyph(
  control: string,
  label: string,
  family: ControllerFamily,
): ReactNode {
  if (
    !["back", "start", "guide", "misc1", "touchpad"].includes(control) ||
    Array.from(label).length <= 2 ||
    // A misc button other than Capture keeps its name, e.g. 附加键 1.
    (control === "misc1" && label !== "Capture")
  )
    return undefined;
  const name =
    control === "touchpad"
      ? "touchpad"
      : control === "start"
        ? "menu"
        : control === "back"
          ? family === "playstation"
            ? "share"
            : "view"
          : label === "Capture"
            ? "capture"
            : label === "Home"
              ? "home"
              : "guide";
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.3"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      {glyphPaths[name]}
    </svg>
  );
}

/**
 * The physical control's badge: its icon (ADR-0013, pad-icon.tsx) in the
 * printed face color, or where the icon sets have none its printed label.
 */
function Glyph({
  control,
  label,
  labels,
  family,
}: {
  control: string;
  label: string;
  labels: Record<string, string>;
  family: ControllerFamily;
}) {
  const art = padIcon(control, family, labels);
  if (art)
    return (
      <span
        className="stage-glyph"
        data-icon="true"
        data-face={faceColors[family]?.[label]}
        aria-hidden="true"
      >
        <PadIcon name={art.name} />
      </span>
    );
  const icon = systemGlyph(control, label, family);
  return (
    <span
      className="stage-glyph"
      data-shape={
        /shoulder|trigger/.test(control)
          ? "rect"
          : control.startsWith("dpad.")
            ? "arrow"
            : "round"
      }
      data-face={faceColors[family]?.[label]}
      aria-hidden="true"
    >
      {icon ?? Array.from(label).slice(0, 3).join("")}
    </span>
  );
}

function Segment({
  segment,
  language,
}: {
  segment: ChipSegment;
  language: Language;
}) {
  return (
    <>
      {segment.gesture && <span>{segment.gesture}</span>}
      {segment.script && (
        <span className="stage-script-tag">
          {tx(language, "脚本", "Script")}
        </span>
      )}
      {segment.macro && (
        <Icon
          name={segment.missing ? "warn" : "script"}
          size={11}
          stroke={2.2}
          className={`stage-macro-icon${segment.missing ? " stage-macro-missing" : ""}`}
        />
      )}
      {segment.keys && <Keycaps keys={segment.keys} language={language} />}
      {segment.chords?.map((chord, index) => (
        // biome-ignore lint/suspicious/noArrayIndexKey: Two directions may send the same chord.
        <Fragment key={index}>
          {index > 0 && segment.divider && <span>{segment.divider}</span>}
          <Keycaps keys={chord} language={language} />
        </Fragment>
      ))}
      {segment.text && (
        <span
          className="stage-chip-detail-text"
          data-missing={segment.missing || undefined}
        >
          {segment.text}
        </span>
      )}
      {segment.hold && <span>{tx(language, "长按", "Hold")}</span>}
    </>
  );
}

/** The tooltip lines of a chip: what it does, and why it cannot be edited. */
function chipNotes(chip: ChipInfo, language: Language): string[] {
  return [
    chip.summary,
    // A script-only chip already says so on its second line.
    chip.scriptOwned && chip.state !== "script"
      ? tx(language, "由脚本接管", "Handled by a script")
      : "",
    chip.state === "locked"
      ? tx(language, "只能在配置文件中修改", "Only editable in the file")
      : "",
  ].filter(Boolean);
}

/** What a chip button holds: badge, title and keys, then the marks. */
function ChipBody({
  glyph,
  chip,
  language,
  percent,
}: {
  glyph: ReactNode;
  chip: ChipInfo;
  language: Language;
  /** A trigger's pull, 0–1, shown as a percentage while it is pulled. */
  percent?: number;
}) {
  return (
    <>
      {glyph}
      <span className="stage-chip-text">
        <span className="stage-chip-title">
          {chip.titleKeys ? (
            <Segment segment={chip.titleKeys} language={language} />
          ) : (
            chip.title
          )}
        </span>
        {chip.detail.length > 0 && (
          <span className="stage-chip-detail">
            {chip.detail.map((segment, index) => (
              // biome-ignore lint/suspicious/noArrayIndexKey: Segments are positional parts of one line.
              <Fragment key={index}>
                {index > 0 && <span className="stage-sep">·</span>}
                <Segment segment={segment} language={language} />
              </Fragment>
            ))}
          </span>
        )}
      </span>
      {percent !== undefined && percent > 0 && (
        <span className="stage-chip-pct">{Math.round(percent * 100)}%</span>
      )}
      {chip.state === "locked" && (
        <span className="stage-chip-lock">
          <Icon name="lock" size={12} stroke={2} />
        </span>
      )}
      {chip.scriptOwned && (
        <span className="stage-chip-script" data-testid="script-ownership">
          S
        </span>
      )}
    </>
  );
}

/**
 * What a chip shows while a key is dragged: its two sets side by side, the
 * usual one on the left and the function set on the right, over the chip
 * itself (which keeps its size, so nothing moves). Each half is a drop place.
 */
function Halves({
  control,
  sets,
  language,
  swap,
}: {
  control: string;
  sets: SwapSets;
  language: Language;
  swap: ChipSwap;
}) {
  return (
    <span className="stage-split" aria-hidden="true">
      {(["normal", "function"] as const).map((set) => {
        const chip = sets[set];
        const mark =
          set === "normal"
            ? tx(language, "平时", "Normal")
            : tx(language, "功能键", "Function key");
        return (
          <span
            key={set}
            className="stage-half"
            data-state={chip.state}
            title={`${mark} · ${chip.title}`}
            {...swap.half(control, set)}
          >
            <span className="stage-half-mark">{mark}</span>
            <span className="stage-half-title">
              {chip.titleKeys ? (
                <Segment segment={chip.titleKeys} language={language} />
              ) : (
                chip.title
              )}
            </span>
          </span>
        );
      })}
    </span>
  );
}

function Chip({
  callout,
  chip,
  labels,
  family,
  strength,
  selected,
  language,
  swap,
  sets,
  onSelect,
  onMenu,
}: {
  callout: Callout;
  chip: ChipInfo;
  labels: Record<string, string>;
  family: ControllerFamily;
  strength: number;
  selected: boolean;
  language: Language;
  swap: ChipSwap;
  /** Both sets of the control while it is split by a drag. */
  sets?: SwapSets;
  onSelect?: (control: string) => void;
  onMenu?: (control: string) => void;
}) {
  const trigger = callout.control.endsWith("trigger");
  const name = `${callout.label} · ${chip.title}`;
  const notes = chipNotes(chip, language);
  const position = {
    "data-callout": callout.control,
    "data-placement": callout.placement,
    "data-side": callout.side,
    "data-raised": callout.raised || undefined,
    "data-hang": callout.hang || undefined,
    "data-state": chip.state,
    "data-active": strength > 0,
    style: {
      "--slot": callout.slot ?? 0,
      "--slot-compact": callout.slotCompact,
      "--slot-mini": callout.slotMini,
      "--offset": callout.offset ?? 0,
    } as CSSProperties,
  };
  // View and Menu only switch sets (ADR-0012): tagged, and nothing to open.
  if (chip.state === "function")
    return (
      <div
        className="stage-chip"
        role="img"
        aria-label={name}
        title={`${name}\n${chip.summary}`}
        {...position}
      >
        <Glyph
          control={callout.control}
          label={callout.label}
          labels={labels}
          family={family}
        />
        <span className="stage-chip-text">
          <span className="stage-chip-title">{chip.title}</span>
        </span>
      </div>
    );
  return (
    <button
      type="button"
      className="stage-chip"
      {...position}
      {...swap.props(callout.control)}
      data-split={sets ? true : undefined}
      data-missing={chip.missing || undefined}
      data-inherited={chip.inherited || undefined}
      aria-label={name}
      aria-pressed={selected}
      title={notes.length ? `${name}\n${notes.join(" · ")}` : name}
      onClick={() => {
        if (!swap.eatClick()) onSelect?.(callout.control);
      }}
      onContextMenu={(event) => {
        // The drawer's key menu replaces the browser menu (also Shift+F10).
        event.preventDefault();
        onSelect?.(callout.control);
        onMenu?.(callout.control);
      }}
    >
      <ChipBody
        glyph={
          <Glyph
            control={callout.control}
            label={callout.label}
            labels={labels}
            family={family}
          />
        }
        chip={chip}
        language={language}
        percent={trigger ? strength : undefined}
      />
      {sets && (
        <Halves
          control={callout.control}
          sets={sets}
          language={language}
          swap={swap}
        />
      )}
    </button>
  );
}

/**
 * A stick: one callout (one leader to the cap on the model) of two cells, two
 * slots tall. The top cell is its movement (id leftstick), the bottom its
 * press (leftstick.press). Each is a button with its own state, lamp, badges,
 * drawer and context menu.
 */
function StickChip({
  callout,
  move,
  press,
  labels,
  family,
  input,
  selectedControl,
  language,
  swap,
  sets,
  onSelect,
  onMenu,
}: {
  callout: Callout;
  move: ChipInfo;
  press: ChipInfo;
  labels: Record<string, string>;
  family: ControllerFamily;
  input?: PadInput;
  selectedControl?: string;
  language: Language;
  swap: ChipSwap;
  /** Both sets of the press cell while it is split by a drag. */
  sets?: SwapSets;
  onSelect?: (control: string) => void;
  onMenu?: (control: string) => void;
}) {
  const cells: {
    part: "move" | "press";
    control: string;
    prefix: string;
    word: string;
    icon?: PadIconSpec;
    chip: ChipInfo;
    lit: boolean;
  }[] = [
    {
      part: "move",
      control: callout.control,
      prefix: callout.control === "leftstick" ? "LS" : "RS",
      word: tx(language, "旋转", "Move"),
      // The stick turning both ways, and its click (ADR-0013).
      icon: stickMoveIcon(callout.control === "leftstick" ? "l" : "r"),
      chip: move,
      // Pushed past drift; the click is the other cell's.
      lit: stickPush(callout.control, input) > 0,
    },
    {
      part: "press",
      control: stickPress(callout.control),
      // The click is printed L3 / R3 on a PlayStation pad.
      prefix: callout.label,
      word: tx(language, "点按", "Press"),
      icon: padIcon(callout.control, family, labels),
      chip: press,
      lit: !!input?.buttons[callout.control],
    },
  ];
  return (
    <div
      className="stage-stick"
      data-callout-group={callout.control}
      data-placement={callout.placement}
      data-hang={callout.hang || undefined}
      style={
        {
          "--slot": callout.slot ?? 0,
          "--slot-compact": callout.slotCompact,
          "--slot-mini": callout.slotMini,
          "--span": callout.span ?? 2,
        } as CSSProperties
      }
    >
      {cells.map((cell) => {
        const name = `${cell.prefix} ${cell.word} · ${cell.chip.title}`;
        const notes = chipNotes(cell.chip, language);
        const dragProps = swap.props(cell.control);
        return (
          <button
            key={cell.control}
            type="button"
            className="stage-chip stage-cell"
            data-callout={cell.control}
            data-cell={cell.part}
            data-column={callout.placement}
            data-state={cell.chip.state}
            data-active={cell.lit}
            data-missing={cell.chip.missing || undefined}
            data-inherited={cell.chip.inherited || undefined}
            aria-label={name}
            aria-pressed={selectedControl === cell.control}
            title={notes.length ? `${name}\n${notes.join(" · ")}` : name}
            {...dragProps}
            data-split={cell.part === "press" && sets ? true : undefined}
            onClick={() => {
              if (!swap.eatClick()) onSelect?.(cell.control);
            }}
            onContextMenu={(event) => {
              // The movement opens the stick's parameter menu, the press the
              // key's actions: the drawer of the selected cell decides.
              event.preventDefault();
              onSelect?.(cell.control);
              onMenu?.(cell.control);
            }}
          >
            <ChipBody
              glyph={
                <span className="stage-glyph" data-icon="true">
                  {cell.icon && <PadIcon name={cell.icon.name} />}
                </span>
              }
              chip={cell.chip}
              language={language}
            />
            {cell.part === "press" && sets && (
              <Halves
                control={cell.control}
                sets={sets}
                language={language}
                swap={swap}
              />
            )}
          </button>
        );
      })}
    </div>
  );
}

export function Controller({
  info,
  input,
  t,
  language = "zh-CN",
  selectedControl,
  onSelectControl,
  onMenuControl,
  chips,
  hint = false,
  functionKey = defaultFunctionKey,
  canSwap,
  onSwapControls,
  swapSets,
  view = "normal",
  createScene,
}: ControllerProps) {
  const stageHost = useRef<HTMLDivElement>(null);
  const root = useRef<HTMLFieldSetElement>(null);
  const swap = useChipSwap(root, canSwap, onSwapControls, view, !!swapSets);
  // Only while a key is dragged do the chips show both sets.
  const splitOf = (control: string) =>
    swap.swapping ? swapSets?.[control] : undefined;
  // The ghost shows what is dragged: the binding in the set on show, not the
  // usual one a greyed chip of the function set stands for.
  const ghost = swap.ghost && {
    ...swap.ghost,
    chip: swapSets?.[swap.ghost.from]?.[view] ?? chips?.[swap.ghost.from],
  };
  const callouts = useRef<SVGSVGElement>(null);
  const scene = useRef<ReturnType<typeof createControllerScene> | undefined>(
    undefined,
  );
  const [renderer, setRenderer] = useState("loading");
  // Where the model put the chips once it was built, for this model (a
  // Joy-Con's chips go where its leaders do not cross, controller-callouts).
  const [arranged, setArranged] = useState<{
    key: string;
    callouts: Callout[];
    frame?: { width: number; halfHeight: number };
  }>();
  const { type, buttonLabels, buttonMask, axisMask, vendor, product } = info;
  const modelKey = stageKey({
    type,
    buttonLabels,
    buttonMask,
    axisMask,
    vendor,
    product,
  });
  const stateId = useId();
  const hintId = useId();
  const labels = controllerLabels(
    info.type,
    info.buttonLabels,
    info.buttonMask,
    language,
  );
  const family = familyName(info.type);
  const base = controllerCallouts(info, language);
  const layout =
    arranged?.key === modelKey
      ? withArrangement(base, arranged.callouts)
      : base;
  // The chips of the row below share the width between the columns.
  const rowCount = layout.filter(
    (entry) => entry.placement === "bottom",
  ).length;
  // A Joy-Con's rows above and below are as wide as a column's chips where
  // there is room (controller-3d.css, controller-layout.ts).
  const joyConKindOfPad = joyConKind(info);
  const wide = !!joyConKindOfPad && covers(layout, joyConKindOfPad);
  const wideRows = wideRowsOf(layout);
  // The leader of a stick belongs to both its cells.
  const selectedCallout = selectedControl && calloutOf(selectedControl);
  // Leaders of unset controls are dashed; the scene reads this on each frame.
  // A stick's is dashed only when both its cells are unset.
  const unbound = layout
    .filter((callout) =>
      callout.span
        ? chips?.[callout.control]?.state === "unbound" &&
          chips?.[stickPress(callout.control)]?.state === "unbound"
        : chips?.[callout.control]?.state === "unbound",
    )
    .map((callout) => callout.control)
    .join(" ");
  const latest = useRef({ input, selectedCallout, unbound });
  latest.current = { input, selectedCallout, unbound };
  const instructions = tx(
    language,
    "点击标签即可编辑对应按键 · 按下手柄按键时，对应标签会亮起",
    "Click a label to edit that control · Press a button on the controller to light up its label",
  );
  const unavailable = t("controllerUnavailable");
  useEffect(() => {
    setRenderer("loading");
    // jsdom and environments without WebGL must not call unimplemented getContext.
    if (!stageHost.current || typeof WebGL2RenderingContext !== "function") {
      setRenderer("unavailable");
      return;
    }
    try {
      const modelInfo: ModelInfo = JSON.parse(modelKey);
      const current = latest.current;
      // The scene takes the session's canvas into the stage host (H2): the
      // first visit builds it, the next ones draw it at once. A replayed
      // effect (StrictMode) or another page only lets go of it.
      scene.current = (createScene ?? createControllerScene)(
        stageHost.current,
        modelInfo,
        (callouts, frame) => {
          setArranged({ key: modelKey, callouts, frame });
          setRenderer("webgl");
        },
        () => {
          scene.current?.dispose();
          scene.current = undefined;
          setRenderer("unavailable");
        },
        callouts.current ?? undefined,
        {
          input: current.input,
          selected: current.selectedCallout,
          unbound: current.unbound ? current.unbound.split(" ") : [],
        },
      );
    } catch {
      setRenderer("unavailable");
    }
    return () => {
      scene.current?.dispose();
      scene.current = undefined;
    };
  }, [modelKey, createScene]);
  useEffect(() => {
    scene.current?.update(
      input,
      selectedCallout,
      unbound ? unbound.split(" ") : [],
    );
  }, [input, selectedCallout, unbound]);
  // The first frame is drawn before the arranged layout is applied (the scene
  // hands it over with that frame): the chips then move, and the leaders,
  // which start on the chips as measured, are drawn again.
  const arrangedHere = arranged?.key === modelKey;
  useEffect(() => {
    if (!arrangedHere) return;
    const current = latest.current;
    scene.current?.update(
      current.input,
      current.selectedCallout,
      current.unbound ? current.unbound.split(" ") : [],
    );
  }, [arrangedHere]);
  return (
    <fieldset
      ref={root}
      className="controller-3d"
      aria-label={`${info.name} · ${t("controller")}`}
      aria-describedby={hintId}
      data-renderer={renderer}
      data-arranged={arrangedHere || undefined}
      data-selected-control={selectedControl}
      data-swapping={swap.swapping || undefined}
    >
      <div ref={stageHost} className="stage-host">
        <svg
          ref={callouts}
          className="controller-callouts"
          aria-hidden="true"
        />
        <div
          className="controller-labels"
          data-wide-rows={wide || undefined}
          data-wide-top={(wide && joyConKindOfPad !== "pair") || undefined}
          data-corners={(wide && wideRows.corners) || undefined}
          data-columns={(wide && wideRows.columns) || undefined}
          style={
            {
              "--row-count": rowCount,
              "--top-count": wideRows.tops,
              ...(wide && arranged?.key === modelKey && arranged.frame
                ? {
                    "--model-w": arranged.frame.width,
                    "--model-h": arranged.frame.halfHeight,
                  }
                : {}),
            } as CSSProperties
          }
        >
          {layout.map((callout) => {
            // Controls without chip data still get a chip named after them.
            const plain = (title: string): ChipInfo => ({
              title,
              detail: [],
              summary: "",
              state: "bound",
              scriptOwned: false,
            });
            // A stick is two cells in one chip.
            if (callout.span)
              return (
                <StickChip
                  key={callout.control}
                  callout={callout}
                  move={chips?.[callout.control] ?? plain(callout.label)}
                  press={
                    chips?.[stickPress(callout.control)] ?? plain(callout.label)
                  }
                  labels={labels}
                  family={family}
                  input={input}
                  selectedControl={selectedControl}
                  language={language}
                  swap={swap}
                  sets={splitOf(stickPress(callout.control))}
                  onSelect={onSelectControl}
                  onMenu={onMenuControl}
                />
              );
            // The same strength lights the control on the model (a pushed
            // stick counts once past the rest threshold).
            const strength = controlStrength(callout.control, input);
            return (
              <Chip
                key={callout.control}
                callout={callout}
                chip={
                  chips?.[callout.control] ??
                  (isFunctionKey(callout.control, functionKey)
                    ? functionKeyChip(language)
                    : plain(callout.label))
                }
                labels={labels}
                family={family}
                strength={strength}
                selected={selectedControl === callout.control}
                language={language}
                swap={swap}
                sets={splitOf(callout.control)}
                onSelect={onSelectControl}
                onMenu={onMenuControl}
              />
            );
          })}
        </div>
        {hint && <p className="controller-hint">{instructions}</p>}
      </div>
      {ghost &&
        createPortal(
          // In the body: a fixed box inside the picture is placed against it.
          <div
            className="stage-swap-ghost"
            style={{ left: ghost.x + 14, top: ghost.y + 14 }}
            aria-hidden="true"
          >
            {ghost.chip?.titleKeys ? (
              <Segment segment={ghost.chip.titleKeys} language={language} />
            ) : (
              (ghost.chip?.title ?? ghost.from)
            )}
          </div>,
          document.body,
        )}
      {renderer === "unavailable" && (
        <p className="controller-unavailable">{unavailable}</p>
      )}
      {/* One sentence is the group's description; the state of every control
          is a list of its own, read when the user goes into it. */}
      <p id={hintId} className="visually-hidden">
        {instructions}
      </p>
      <ul
        id={stateId}
        className="controller-accessible-state"
        aria-label={tx(language, "手柄按键状态", "Controller state")}
      >
        {Object.entries(labels)
          .filter(([control]) => diagramHasControl(control, info))
          .map(([control, label]) => (
            <li
              key={control}
              data-control={control}
              data-pressed={!!input?.buttons[control]}
            >
              {label}
              {input?.buttons[control] ? ` · ${t("pressed")}` : ""}
              {control.endsWith("trigger")
                ? ` ${Math.round(triggerValue(input?.axes[control]) * 100)}%`
                : ""}
            </li>
          ))}
      </ul>
    </fieldset>
  );
}
