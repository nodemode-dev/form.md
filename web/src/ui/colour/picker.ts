import "../../styles/colour-picker.css";
import { t } from "../../engine/i18n";
import { byId, setAttr, setText } from "../dom";
import { openLayer } from "../layers";
import { toast } from "../toast";
import { clamp, cssOf, fromHsv, hexaOf, parseHex, toHsv, type HSV, type RGB } from "./maths";
import { loadState, RECENT_MAX, savedFull, saveState } from "./store";
import {
  AXES,
  AXIS_LETTER,
  AXIS_NAME,
  CHANNELS,
  LAYOUT,
  SLIDER_SETS,
  VIEWS,
  axisValue,
  colourFrom,
  paintAxisField,
  paintAxisStrip,
  paintRing,
  paintTriangle,
  pickWheel,
  readChannels,
  trackOf,
  wheelMarks,
  wheelPart,
  writeChannels,
  type Axis,
  type SliderSet,
  type View,
} from "./views";

export interface PickerOptions {
  alpha?: boolean;
  label?: string;
  onInput?: (value: string) => void;
  onChange?: (value: string) => void;
  onCancel?: (value: string) => void;
  onClose?: () => void;
  restore?: string;
}

export interface PickerHandle {
  close(cancel?: boolean): void;
}

const WHEEL = 200;
const FIELD_PX = 150;
const STRIP_PX = 150;
const LONG_PRESS = 550;
const dpr = (): number => Math.max(1, Math.min(3, window.devicePixelRatio || 1));

const svg = (body: string, size = 14): string =>
  `<svg viewBox="0 0 24 24" width="${size}" height="${size}" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${body}</svg>`;
const I_EYE = svg('<path d="M19.4 4.6a2.1 2.1 0 0 0-3 0L14 7l-1-1-1.4 1.4 5 5L18 11l-1-1 2.4-2.4a2.1 2.1 0 0 0 0-3z"/><path d="M12.6 8.4 5 16v3h3l7.6-7.6"/>');
const I_X = svg('<path d="M6 6l12 12M18 6 6 18"/>', 12);
const I_PLUS = svg('<path d="M12 5v14M5 12h14"/>', 12);
const I_GRIP = '<svg viewBox="0 0 16 6" width="16" height="6" fill="currentColor" aria-hidden="true"><circle cx="2" cy="1.5" r="1"/><circle cx="6" cy="1.5" r="1"/><circle cx="10" cy="1.5" r="1"/><circle cx="14" cy="1.5" r="1"/><circle cx="2" cy="4.5" r="1"/><circle cx="6" cy="4.5" r="1"/><circle cx="10" cy="4.5" r="1"/><circle cx="14" cy="4.5" r="1"/></svg>';

const TEMPLATE = `
<div class="cp" hidden role="dialog" tabindex="-1" data-own-keys="">
  <div class="cp-head">
    <span class="cp-grip">${I_GRIP}</span>
    <span class="cp-title"></span>
    <button type="button" class="cp-ib cp-eye" aria-pressed="false">${I_EYE}</button>
    <button type="button" class="cp-ib cp-x">${I_X}</button>
  </div>
  <div class="cp-seg cp-tabs" role="tablist"></div>
  <div class="cp-panes">
    <section class="cp-pane" data-pane="wheel">
      <div class="cp-wheel"><canvas class="cp-ring"></canvas><canvas class="cp-tri"></canvas><i class="cp-mk is-ring"></i><i class="cp-mk is-tri"></i></div>
    </section>
    <section class="cp-pane" data-pane="field" hidden>
      <div class="cp-fieldrow">
        <div class="cp-field"><canvas width="${FIELD_PX}" height="${FIELD_PX}"></canvas><i class="cp-mk"></i></div>
        <div class="cp-strip"><canvas width="1" height="${STRIP_PX}"></canvas><i class="cp-smk"></i></div>
      </div>
      <div class="cp-axes" role="radiogroup"></div>
    </section>
    <section class="cp-pane" data-pane="sliders" hidden>
      <div class="cp-seg cp-sets" role="tablist"></div>
      <div class="cp-rows"></div>
    </section>
  </div>
  <div class="cp-row cp-alpha" hidden><span class="cp-rl">A</span><div class="cp-track is-alpha" role="slider" tabindex="0" aria-valuemin="0" aria-valuemax="100"><i class="cp-thumb"></i></div><input class="cp-num" type="text" inputmode="decimal" spellcheck="false"></div>
  <div class="cp-foot">
    <div class="cp-pair"><button type="button" class="cp-old"></button><i class="cp-new"></i></div>
    <label class="cp-hexrow"><span class="cp-hexl"></span><input class="cp-hex" type="text" maxlength="9" spellcheck="false" autocomplete="off"></label>
  </div>
  <div class="cp-lab"><span class="cp-recentl"></span></div>
  <div class="cp-recent"></div>
  <div class="cp-lab"><span class="cp-savedl"></span><button type="button" class="cp-ib cp-save">${I_PLUS}</button></div>
  <div class="cp-saved"></div>
</div>`;

type Phase = "live" | "commit";

function el<T extends HTMLElement = HTMLElement>(html: string): T {
  const tpl = document.createElement("template");
  tpl.innerHTML = html.trim();
  return tpl.content.firstElementChild as T;
}

function q<T extends Element = HTMLElement>(root: ParentNode, sel: string): T {
  const n = root.querySelector<T>(sel);
  if (!n) throw new Error(`colour picker: ${sel} missing`);
  return n;
}

const setVar = (node: HTMLElement, name: string, v: string): void => {
  if (node.style.getPropertyValue(name) !== v) node.style.setProperty(name, v);
};
const setOn = (node: Element, cls: string, on: boolean): void => {
  if (node.classList.contains(cls) !== on) node.classList.toggle(cls, on);
};
const setShown = (node: HTMLElement, shown: boolean): void => {
  if (node.hidden === shown) node.hidden = !shown;
};
const label = (node: Element, text: string, tip = true): void => {
  setAttr(node, "aria-label", text);
  if (tip) setAttr(node, "title", text);
};

function drag(node: HTMLElement, fn: (e: PointerEvent, phase: "start" | "move" | "end") => void): void {
  let on = -1;
  node.addEventListener("pointerdown", (e) => {
    if (e.button !== 0 || on !== -1) return;
    on = e.pointerId;
    try {
      node.setPointerCapture(e.pointerId);
    } catch {
      on = e.pointerId;
    }
    e.preventDefault();
    fn(e, "start");
  });
  node.addEventListener("pointermove", (e) => {
    if (e.pointerId === on) fn(e, "move");
  });
  const end = (e: PointerEvent): void => {
    if (e.pointerId !== on) return;
    on = -1;
    fn(e, "end");
  };
  node.addEventListener("pointerup", end);
  node.addEventListener("pointercancel", end);
}

interface Track {
  root: HTMLElement;
  set(p: number, gradient: string, text: string): void;
}

interface Row {
  set: SliderSet;
  i: number;
  row: HTMLElement;
  track: Track;
  num: HTMLInputElement;
}

type EyeDropperCtor = new () => { open(): Promise<{ sRGBHex: string }> };

class Picker {
  readonly root: HTMLElement;
  private st = loadState();
  private hsv: HSV = [0, 0, 0];
  private rgb: RGB = { r: 0, g: 0, b: 0 };
  private alpha = 1;
  private orig: { c: RGB; a: number } = { c: { r: 0, g: 0, b: 0 }, a: 1 };
  private emitted = "";
  private committed = "";
  private opts: PickerOptions | null = null;
  private anchor: HTMLElement | null = null;
  private layer: (() => void) | null = null;
  private moved = false;
  private ringPx = 0;
  private triKey = "";
  private fieldKey = "";
  private stripKey = "";
  private lockSv: number | null = null;
  private raf = 0;
  private readonly due = new Map<string, () => void>();
  private readonly seen = new IntersectionObserver((es) => {
    if (es.some((x) => !x.isIntersecting && x.target === this.anchor)) this.close(false);
  });
  private readonly title: HTMLElement;
  private readonly eye: HTMLButtonElement;
  private readonly tabs: HTMLButtonElement[] = [];
  private readonly panes: HTMLElement[];
  private readonly ring: HTMLCanvasElement;
  private readonly tri: HTMLCanvasElement;
  private readonly ringMk: HTMLElement;
  private readonly triMk: HTMLElement;
  private readonly field: HTMLCanvasElement;
  private readonly fieldMk: HTMLElement;
  private readonly strip: HTMLCanvasElement;
  private readonly stripMk: HTMLElement;
  private readonly axes: HTMLButtonElement[] = [];
  private readonly sets: HTMLButtonElement[] = [];
  private readonly rows: Row[] = [];
  private readonly alphaRow: HTMLElement;
  private readonly alphaTrack: Track;
  private readonly alphaNum: HTMLInputElement;
  private readonly old: HTMLElement;
  private readonly now: HTMLElement;
  private readonly hex: HTMLInputElement;
  private readonly recent: HTMLButtonElement[] = [];
  private readonly saved: HTMLElement;
  private readonly save: HTMLButtonElement;

  constructor() {
    const r = el(TEMPLATE);
    this.root = r;
    this.title = q(r, ".cp-title");
    this.eye = q(r, ".cp-eye");
    this.panes = Array.from(r.querySelectorAll<HTMLElement>(".cp-pane"));
    this.ring = q(r, ".cp-ring");
    this.tri = q(r, ".cp-tri");
    this.ringMk = q(r, ".cp-wheel .is-ring");
    this.triMk = q(r, ".cp-wheel .is-tri");
    this.field = q(r, ".cp-field canvas");
    this.fieldMk = q(r, ".cp-field .cp-mk");
    this.strip = q(r, ".cp-strip canvas");
    this.stripMk = q(r, ".cp-smk");
    this.alphaRow = q(r, ".cp-alpha");
    this.alphaTrack = this.track(q(r, ".cp-alpha .cp-track"), (p, ph) => {
      this.alpha = p;
      this.change(ph);
    }, 0.01);
    this.alphaNum = q(r, ".cp-alpha .cp-num");
    this.old = q(r, ".cp-old");
    this.now = q(r, ".cp-new");
    this.hex = q(r, ".cp-hex");
    this.saved = q(r, ".cp-saved");
    this.save = q(r, ".cp-save");
    this.build();
    this.words();
    byId("overlay-root").append(r);
  }

  isOpen(): boolean {
    return this.opts !== null;
  }

  isFor(anchor: HTMLElement): boolean {
    return this.opts !== null && this.anchor === anchor;
  }

  open(anchor: HTMLElement, value: string, opts: PickerOptions): void {
    if (this.opts) this.close(false);
    const p = parseHex(value) ?? { c: { r: 0, g: 0, b: 0 }, a: 1 };
    this.opts = opts;
    this.anchor = anchor;
    this.rgb = { ...p.c };
    this.alpha = opts.alpha ? p.a : 1;
    this.hsv = toHsv(this.rgb, this.hsv[0]);
    this.orig = { c: { ...this.rgb }, a: this.alpha };
    this.emitted = this.committed = this.value();
    this.moved = false;
    this.words();
    setText(this.title, opts.label ?? t("Colour"));
    setAttr(this.root, "aria-label", opts.label ?? t("Colour picker"));
    setShown(this.alphaRow, !!opts.alpha);
    setShown(this.eye, !!(window as unknown as { EyeDropper?: EyeDropperCtor }).EyeDropper);
    this.root.hidden = false;
    this.applyView();
    this.renderSaved();
    this.render();
    this.place();
    window.addEventListener("resize", this.onResize);
    this.seen.observe(anchor);
    this.layer = openLayer({ el: this.root, modal: false, dismissOnOutside: true, initialFocus: this.root, returnFocus: anchor, onClose: () => this.finish(false) });
  }

  close(cancel: boolean): void {
    if (!this.opts) return;
    if (cancel) {
      this.rgb = { ...this.orig.c };
      this.alpha = this.orig.a;
      this.hsv = toHsv(this.rgb, this.hsv[0]);
      this.render();
      const v = this.value();
      const back = this.opts.restore ?? v;
      if (this.opts.onCancel) this.opts.onCancel(v);
      else {
        if (v !== this.emitted) this.opts.onInput?.(back);
        if (v !== this.committed) this.opts.onChange?.(back);
      }
      this.emitted = this.committed = v;
      this.opts = { ...this.opts, onChange: () => undefined, onInput: () => undefined };
    }
    const layer = this.layer;
    this.layer = null;
    if (layer) layer();
    else this.finish(cancel);
  }

  private finish(cancel: boolean): void {
    const o = this.opts;
    if (!o) return;
    if (!cancel) {
      this.change("commit");
      const v = this.value();
      if (v !== hexaOf(this.orig.c, this.orig.a, !!o.alpha)) {
        this.st.recent = [v, ...this.st.recent.filter((x) => x !== v)].slice(0, RECENT_MAX);
        saveState(this.st);
      }
    }
    this.opts = null;
    this.layer = null;
    this.seen.disconnect();
    this.anchor = null;
    this.root.hidden = true;
    window.removeEventListener("resize", this.onResize);
    o.onClose?.();
  }

  private value(): string {
    return hexaOf(this.rgb, this.alpha, !!this.opts?.alpha);
  }

  private change(phase: Phase): void {
    this.render();
    const o = this.opts;
    const v = this.value();
    if (!o) return;
    if (v !== this.emitted) {
      this.emitted = v;
      o.onInput?.(v);
    }
    if (phase === "commit" && v !== this.committed) {
      this.committed = v;
      o.onChange?.(v);
    }
  }

  private setHsv(h: HSV, phase: Phase): void {
    this.hsv = [((h[0] % 360) + 360) % 360, clamp(h[1], 0, 1), clamp(h[2], 0, 1)];
    this.rgb = fromHsv(Math.min(359.99, this.hsv[0]), this.hsv[1], this.hsv[2]);
    this.change(phase);
  }

  private setRgb(c: RGB, phase: Phase): void {
    this.rgb = { ...c };
    this.hsv = toHsv(c, this.hsv[0]);
    this.change(phase);
  }

  private setHex(text: string, phase: Phase): boolean {
    const p = parseHex(text);
    if (!p) return false;
    if (this.opts?.alpha && /^#?([0-9a-f]{4}|[0-9a-f]{8})$/i.test(text.trim())) this.alpha = p.a;
    this.setRgb(p.c, phase);
    return true;
  }

  private words(): void {
    const r = this.root;
    label(q(r, ".cp-head"), t("Drag to move the picker"));
    label(this.eye, t("Pick a colour from the screen"));
    label(q(r, ".cp-x"), t("Close"));
    for (const b of this.tabs) setText(b, t(VIEWS.find(([v]) => v === b.dataset.view)?.[1] ?? ""));
    label(this.ring, t("Hue ring"), false);
    label(this.tri, t("Saturation and brightness"), false);
    label(this.field, t("Colour field"), false);
    label(this.strip, t("Colour strip"), false);
    label(q(r, ".cp-axes"), t("The strip runs along"), false);
    for (const b of this.axes) label(b, t(AXIS_NAME[b.dataset.axis as Axis]));
    label(q(r, ".cp-sets"), t("Sliders"), false);
    for (const x of this.rows) {
      const ch = CHANNELS[x.set][x.i];
      if (!ch) continue;
      label(q(x.row, ".cp-rl"), t(ch.name));
      label(x.track.root, t(ch.name), false);
      label(x.num, t("{name} value", { name: t(ch.name) }), false);
    }
    label(q(this.alphaRow, ".cp-rl"), t("Alpha"));
    label(this.alphaTrack.root, t("Alpha"), false);
    label(this.alphaNum, t("{name} value", { name: t("Alpha") }), false);
    label(this.old, t("Original colour: click to go back"));
    label(this.now, t("New colour"));
    setText(q(r, ".cp-hexl"), t("Hex"));
    label(this.hex, t("Hex"), false);
    setText(q(r, ".cp-recentl"), t("Recent colours"));
    setText(q(r, ".cp-savedl"), t("Saved colours"));
    label(this.save, t("Save this colour"));
    label(this.saved, t("Right-click or long-press a saved colour to remove it"));
  }

  private track(root: HTMLElement, onP: (p: number, phase: Phase) => void, step: number): Track {
    let rect: DOMRect | null = null;
    drag(root, (e, ph) => {
      if (ph === "start" || !rect) rect = root.getBoundingClientRect();
      onP(clamp((e.clientX - rect.left - 6) / Math.max(1, rect.width - 12), 0, 1), ph === "end" ? "commit" : "live");
    });
    root.addEventListener("keydown", (e) => {
      const d = e.key === "ArrowRight" || e.key === "ArrowUp" ? 1 : e.key === "ArrowLeft" || e.key === "ArrowDown" ? -1 : 0;
      if (!d) return;
      e.preventDefault();
      onP(clamp(Number(root.dataset.p ?? 0) + d * step * (e.shiftKey ? 10 : 1), 0, 1), "commit");
    });
    return {
      root,
      set(p, gradient, text) {
        const v = String(Math.round(p * 10000) / 10000);
        if (root.dataset.p !== v) {
          root.dataset.p = v;
          setVar(root, "--p", v);
        }
        setVar(root, "--track", gradient);
        setAttr(root, "aria-valuetext", text);
      },
    };
  }

  private build(): void {
    const r = this.root;
    const tabs = q(r, ".cp-tabs");
    for (const [v] of VIEWS) {
      const b = el<HTMLButtonElement>(`<button type="button" role="tab" data-view="${v}"></button>`);
      b.addEventListener("click", () => {
        this.st.view = v;
        saveState(this.st);
        this.applyView();
        this.render();
      });
      tabs.append(b);
      this.tabs.push(b);
    }
    const wheel = q(r, ".cp-wheel");
    let part: "ring" | "area" = "area";
    let wrect: DOMRect | null = null;
    drag(wheel, (e, ph) => {
      if (ph === "start" || !wrect) wrect = wheel.getBoundingClientRect();
      const x = ((e.clientX - wrect.left) / wrect.width) * WHEEL;
      const y = ((e.clientY - wrect.top) / wrect.height) * WHEEL;
      if (ph === "start") part = wheelPart(x, y, WHEEL, WHEEL);
      this.setHsv(pickWheel(part, x, y, WHEEL, WHEEL, this.hsv), ph === "end" ? "commit" : "live");
    });
    const field = q(r, ".cp-field");
    const strip = q(r, ".cp-strip");
    let frect: DOMRect | null = null;
    let srect: DOMRect | null = null;
    drag(field, (e, ph) => {
      if (ph === "start" || !frect) {
        frect = field.getBoundingClientRect();
        this.lockSv = axisValue(this.st.axis, this.rgb, this.hsv[0]);
      }
      const xv = clamp((e.clientX - frect.left) / frect.width, 0, 1);
      const yv = clamp(1 - (e.clientY - frect.top) / frect.height, 0, 1);
      this.place2(this.lockSv ?? axisValue(this.st.axis, this.rgb, this.hsv[0]), xv, yv, ph === "end" ? "commit" : "live");
      if (ph === "end") this.lockSv = null;
    });
    drag(strip, (e, ph) => {
      if (ph === "start" || !srect) srect = strip.getBoundingClientRect();
      const fy = clamp((e.clientY - srect.top) / srect.height, 0, 1);
      const ax = this.st.axis;
      const L = LAYOUT[ax];
      this.place2(ax === "h" ? fy : 1 - fy, axisValue(L.x, this.rgb, this.hsv[0]), axisValue(L.y, this.rgb, this.hsv[0]), ph === "end" ? "commit" : "live");
    });
    const axes = q(r, ".cp-axes");
    AXES.forEach((a, i) => {
      if (i && i % 3 === 0) axes.append(el('<i class="cp-axgap"></i>'));
      const b = el<HTMLButtonElement>(`<button type="button" role="radio" data-axis="${a}">${AXIS_LETTER[a]}</button>`);
      b.addEventListener("click", () => {
        this.st.axis = a;
        saveState(this.st);
        this.render();
      });
      axes.append(b);
      this.axes.push(b);
    });
    const sets = q(r, ".cp-sets");
    const rows = q(r, ".cp-rows");
    for (const [s, name] of SLIDER_SETS) {
      const b = el<HTMLButtonElement>(`<button type="button" role="tab" data-set="${s}">${name}</button>`);
      b.addEventListener("click", () => {
        this.st.set = s;
        saveState(this.st);
        this.applyView();
        this.render();
      });
      sets.append(b);
      this.sets.push(b);
      CHANNELS[s].forEach((ch, i) => {
        const row = el(
          `<div class="cp-row" data-set="${s}"><span class="cp-rl">${ch.label}</span><div class="cp-track" role="slider" tabindex="0" aria-valuemin="${ch.min}" aria-valuemax="${ch.max}"><i class="cp-thumb"></i></div><input class="cp-num" type="text" inputmode="decimal" spellcheck="false"></div>`,
        );
        const set = (v: number, ph: Phase): void => {
          const vals = readChannels(s, this.rgb, this.hsv);
          vals[i] = clamp(v, ch.min, ch.max);
          if (s === "hsb") this.setHsv([vals[0] ?? 0, (vals[1] ?? 0) / 100, (vals[2] ?? 0) / 100], ph);
          else this.setRgb(writeChannels(s, vals), ph);
        };
        const track = this.track(q(row, ".cp-track"), (p, ph) => set(ch.min + p * (ch.max - ch.min), ph), 1 / (ch.max - ch.min));
        const num = q<HTMLInputElement>(row, ".cp-num");
        this.numberField(num, (v) => set(v, "commit"));
        rows.append(row);
        this.rows.push({ set: s, i, row, track, num });
      });
    }
    this.numberField(this.alphaNum, (v) => {
      this.alpha = clamp(v / 100, 0, 1);
      this.change("commit");
    });
    const hexApply = (): void => {
      if (!this.setHex(this.hex.value, "commit")) this.hex.value = this.value();
    };
    this.hex.addEventListener("change", hexApply);
    this.hex.addEventListener("keydown", (e) => {
      if (e.key === "Enter") {
        e.preventDefault();
        hexApply();
        this.hex.select();
      }
    });
    this.old.addEventListener("click", () => {
      this.alpha = this.orig.a;
      this.setRgb(this.orig.c, "commit");
    });
    const recent = q(r, ".cp-recent");
    for (let i = 0; i < RECENT_MAX; i++) {
      const b = el<HTMLButtonElement>(`<button type="button" class="cp-sw" data-i="${i}" hidden></button>`);
      b.addEventListener("click", () => {
        const v = this.st.recent[i];
        if (v) this.setHex(v, "commit");
      });
      recent.append(b);
      this.recent.push(b);
    }
    this.save.addEventListener("click", () => {
      const v = this.value();
      if (this.st.saved.includes(v)) return;
      if (savedFull(this.st)) {
        toast({ tone: "warning", message: t("The saved colours are full: remove one first") });
        return;
      }
      this.st.saved = [...this.st.saved, v];
      saveState(this.st);
      this.renderSaved();
    });
    let lp = { timer: 0, fired: false, x: 0, y: 0 };
    const remove = (sw: HTMLElement): void => {
      const k = sw.dataset.key;
      this.st.saved = this.st.saved.filter((x) => x !== k);
      saveState(this.st);
      this.renderSaved();
    };
    this.saved.addEventListener("click", (e) => {
      const sw = (e.target as HTMLElement).closest<HTMLElement>(".cp-sw");
      if (!sw?.dataset.key) return;
      if (lp.fired) {
        lp.fired = false;
        return;
      }
      this.setHex(sw.dataset.key, "commit");
    });
    this.saved.addEventListener("contextmenu", (e) => {
      const sw = (e.target as HTMLElement).closest<HTMLElement>(".cp-sw");
      if (!sw) return;
      e.preventDefault();
      e.stopPropagation();
      remove(sw);
    });
    this.saved.addEventListener("pointerdown", (e) => {
      const sw = (e.target as HTMLElement).closest<HTMLElement>(".cp-sw");
      lp.fired = false;
      if (!sw || e.pointerType === "mouse") return;
      lp = {
        timer: window.setTimeout(() => {
          lp.fired = true;
          remove(sw);
        }, LONG_PRESS),
        fired: false,
        x: e.clientX,
        y: e.clientY,
      };
    });
    const cancelLp = (): void => window.clearTimeout(lp.timer);
    this.saved.addEventListener("pointerup", cancelLp);
    this.saved.addEventListener("pointercancel", cancelLp);
    this.saved.addEventListener("pointermove", (e) => {
      if (Math.hypot(e.clientX - lp.x, e.clientY - lp.y) > 6) cancelLp();
    });
    this.eye.addEventListener("click", () => void this.eyedropper());
    q(r, ".cp-x").addEventListener("click", () => this.close(false));
    const head = q(r, ".cp-head");
    let mv: { id: number; x: number; y: number; left: number; top: number } | null = null;
    head.addEventListener("pointerdown", (e) => {
      if (e.button !== 0 || (e.target as HTMLElement).closest("button")) return;
      const b = r.getBoundingClientRect();
      mv = { id: e.pointerId, x: e.clientX, y: e.clientY, left: b.left, top: b.top };
      head.setPointerCapture(e.pointerId);
      e.preventDefault();
    });
    head.addEventListener("pointermove", (e) => {
      if (!mv || mv.id !== e.pointerId) return;
      this.moved = true;
      this.at(mv.left + e.clientX - mv.x, mv.top + e.clientY - mv.y);
    });
    const endMv = (e: PointerEvent): void => {
      if (mv && mv.id === e.pointerId) mv = null;
    };
    head.addEventListener("pointerup", endMv);
    head.addEventListener("pointercancel", endMv);
    r.addEventListener("keydown", (e) => {
      if (e.key === "Escape") {
        e.preventDefault();
        e.stopPropagation();
        this.close(true);
        return;
      }
      e.stopPropagation();
    });
  }

  private numberField(num: HTMLInputElement, apply: (v: number) => void): void {
    const go = (): void => {
      const v = Number(num.value.replace(/[^\d.+-]/g, ""));
      if (num.value.trim() && Number.isFinite(v)) apply(v);
      this.render(true);
    };
    num.addEventListener("change", go);
    num.addEventListener("keydown", (e) => {
      if (e.key === "Enter") {
        e.preventDefault();
        go();
        num.select();
      } else if (e.key === "ArrowUp" || e.key === "ArrowDown") {
        e.preventDefault();
        const v = Number(num.value.replace(/[^\d.+-]/g, "")) || 0;
        apply(v + (e.key === "ArrowUp" ? 1 : -1) * (e.shiftKey ? 10 : 1));
        this.render(true);
      }
    });
  }

  private place2(sv: number, xv: number, yv: number, phase: Phase): void {
    const ax = this.st.axis;
    const L = LAYOUT[ax];
    if (L.family === "hsb") {
      const v: Partial<Record<Axis, number>> = { [ax]: sv, [L.x]: xv, [L.y]: yv };
      this.setHsv([Math.min(359.99, (v.h ?? 0) * 360), v.s ?? 0, v.v ?? 0], phase);
      return;
    }
    this.setRgb(colourFrom(ax, sv, xv, yv), phase);
  }

  private applyView(): void {
    const v: View = this.st.view;
    for (const p of this.panes) setShown(p, p.dataset.pane === v);
    for (const b of this.tabs) {
      const on = b.dataset.view === v;
      setOn(b, "is-on", on);
      setAttr(b, "aria-selected", String(on));
    }
    for (const b of this.sets) {
      const on = b.dataset.set === this.st.set;
      setOn(b, "is-on", on);
      setAttr(b, "aria-selected", String(on));
    }
    for (const x of this.rows) setShown(x.row, x.set === this.st.set);
  }

  private render(typed = false): void {
    const c = this.rgb;
    const [h, s, v] = this.hsv;
    const a = this.alpha;
    setVar(this.now, "--c", cssOf(c, a));
    setVar(this.old, "--c", cssOf(this.orig.c, this.orig.a));
    if (document.activeElement !== this.hex || typed) {
      const hx = this.value();
      if (this.hex.value !== hx) this.hex.value = hx;
    }
    const view = this.st.view;
    if (view === "wheel") {
      const px = Math.round(WHEEL * dpr());
      if (this.ringPx !== px) {
        for (const cv of [this.ring, this.tri]) {
          cv.width = px;
          cv.height = px;
        }
        const g = this.ring.getContext("2d");
        if (g) paintRing(g, px, px);
        this.ringPx = px;
        this.triKey = "";
      }
      const tk = h.toFixed(1);
      if (this.triKey !== tk) {
        this.triKey = tk;
        this.later("tri", () => {
          const g = this.tri.getContext("2d");
          if (g) paintTriangle(g, px, px, h);
        });
      }
      const m = wheelMarks(WHEEL, WHEEL, this.hsv);
      setVar(this.triMk, "--x", `${m.tri[0].toFixed(1)}px`);
      setVar(this.triMk, "--y", `${m.tri[1].toFixed(1)}px`);
      setVar(this.triMk, "--c", cssOf(c));
      setOn(this.triMk, "is-light", v > 0.6 && s < 0.5);
      setVar(this.ringMk, "--x", `${m.ring[0].toFixed(1)}px`);
      setVar(this.ringMk, "--y", `${m.ring[1].toFixed(1)}px`);
      setVar(this.ringMk, "--c", cssOf(fromHsv(Math.min(359.99, h), 1, 1)));
    } else if (view === "field") {
      const ax = this.st.axis;
      const L = LAYOUT[ax];
      const sv = this.lockSv ?? axisValue(ax, c, h);
      const xv = axisValue(L.x, c, h);
      const yv = axisValue(L.y, c, h);
      const fk = `${ax}:${Math.round(sv * 1000)}`;
      if (this.fieldKey !== fk) {
        this.fieldKey = fk;
        this.later("field", () => {
          const g = this.field.getContext("2d");
          if (g) paintAxisField(g, FIELD_PX, FIELD_PX, ax, sv);
        });
      }
      const sk = ax === "h" ? "h" : `${ax}:${Math.round(xv * 500)}:${Math.round(yv * 500)}`;
      if (this.stripKey !== sk) {
        this.stripKey = sk;
        this.later("strip", () => {
          const g = this.strip.getContext("2d");
          if (g) paintAxisStrip(g, 1, STRIP_PX, ax, xv, yv);
        });
      }
      setVar(this.fieldMk, "--x", `${(xv * 100).toFixed(2)}%`);
      setVar(this.fieldMk, "--y", `${((1 - yv) * 100).toFixed(2)}%`);
      setVar(this.fieldMk, "--c", cssOf(c));
      setOn(this.fieldMk, "is-light", (0.299 * c.r + 0.587 * c.g + 0.114 * c.b) / 255 > 0.6);
      setVar(this.stripMk, "--y", `${((ax === "h" ? sv : 1 - sv) * 100).toFixed(2)}%`);
      for (const b of this.axes) {
        const on = b.dataset.axis === ax;
        setOn(b, "is-on", on);
        setAttr(b, "aria-checked", String(on));
      }
    } else {
      const set = this.st.set;
      const vals = readChannels(set, c, this.hsv);
      for (const x of this.rows) {
        if (x.set !== set) continue;
        const ch = CHANNELS[set][x.i];
        const val = vals[x.i] ?? 0;
        if (!ch) continue;
        const shown = String(Math.round(val));
        x.track.set((val - ch.min) / (ch.max - ch.min), trackOf(set, vals, x.i), `${shown}${ch.unit}`);
        if ((document.activeElement !== x.num || typed) && x.num.value !== shown) x.num.value = shown;
      }
    }
    if (this.opts?.alpha) {
      this.alphaTrack.set(a, `linear-gradient(to right, ${cssOf(c, 0)}, ${cssOf(c)})`, `${Math.round(a * 100)}%`);
      const shown = String(Math.round(a * 100));
      if ((document.activeElement !== this.alphaNum || typed) && this.alphaNum.value !== shown) this.alphaNum.value = shown;
    }
    this.recent.forEach((b, i) => {
      const x = this.st.recent[i];
      setShown(b, !!x);
      if (!x) return;
      setVar(b, "--c", this.swatchCss(x));
      label(b, x);
    });
  }

  private later(key: string, fn: () => void): void {
    this.due.set(key, fn);
    if (this.raf) return;
    this.raf = requestAnimationFrame(() => {
      this.raf = 0;
      const jobs = [...this.due.values()];
      this.due.clear();
      for (const j of jobs) j();
    });
  }

  private swatchCss(hex: string): string {
    const p = parseHex(hex);
    return p ? cssOf(p.c, p.a) : "transparent";
  }

  private renderSaved(): void {
    const existing = new Map<string, HTMLElement>();
    for (const c of Array.from(this.saved.children) as HTMLElement[]) if (c.dataset.key) existing.set(c.dataset.key, c);
    let cursor: Element | null = this.saved.firstElementChild;
    for (const x of this.st.saved) {
      let b = existing.get(x);
      if (b) existing.delete(x);
      else {
        b = el<HTMLButtonElement>('<button type="button" class="cp-sw"></button>');
        b.dataset.key = x;
        label(b, x);
        setVar(b, "--c", this.swatchCss(x));
      }
      if (b !== cursor) this.saved.insertBefore(b, cursor);
      else cursor = cursor.nextElementSibling;
    }
    for (const b of existing.values()) b.remove();
    setOn(this.save, "is-off", savedFull(this.st));
  }

  private at(x: number, y: number): void {
    const w = this.root.offsetWidth;
    const hh = this.root.offsetHeight;
    const nx = Math.round(clamp(x, 8, Math.max(8, window.innerWidth - w - 8)));
    const ny = Math.round(clamp(y, 8, Math.max(8, window.innerHeight - hh - 8)));
    this.root.style.transform = `translate(${nx}px, ${ny}px)`;
  }

  private place(): void {
    const a = this.anchor;
    if (!a || this.moved) return;
    const r = a.getBoundingClientRect();
    const hh = this.root.offsetHeight;
    const below = r.bottom + 6;
    const y = below + hh <= window.innerHeight - 8 ? below : r.top - hh - 6 >= 8 ? r.top - hh - 6 : below;
    this.at(r.left, y);
  }

  private readonly onResize = (): void => {
    if (this.moved) {
      const b = this.root.getBoundingClientRect();
      this.at(b.left, b.top);
    } else this.place();
  };

  private async eyedropper(): Promise<void> {
    const Eye = (window as unknown as { EyeDropper?: EyeDropperCtor }).EyeDropper;
    if (!Eye) return;
    this.eye.setAttribute("aria-pressed", "true");
    try {
      const res = await new Eye().open();
      if (this.opts) this.setHex(res.sRGBHex, "commit");
    } catch {
      this.eye.setAttribute("aria-pressed", "false");
      return;
    }
    this.eye.setAttribute("aria-pressed", "false");
  }
}

let picker: Picker | null = null;

export function openColourPicker(anchor: HTMLElement, value: string, opts: PickerOptions = {}): PickerHandle {
  picker ??= new Picker();
  const p = picker;
  p.open(anchor, value, opts);
  return {
    close: (cancel = false) => {
      if (p.isFor(anchor)) p.close(cancel);
    },
  };
}

export function colourPickerOpen(anchor?: HTMLElement): boolean {
  return !!picker && (anchor ? picker.isFor(anchor) : picker.isOpen());
}

export function closeColourPicker(): void {
  picker?.close(false);
}
