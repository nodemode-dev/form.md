import { t } from "../engine/i18n";
import { h, setAttr } from "./dom";
import { iconNode } from "./icons";

export interface WiredRail {
  mark(tab: HTMLElement): void;
  opened(): void;
}

const FOLD_KEY = "formmd.prefsRailCollapsed";
const SPOT_KEY = "formmd.dialogSpots";
const BEND = 10;
const REACH_X = 48;
const REACH_Y = 44;
const SVG = "http://www.w3.org/2000/svg";

function read(key: string): string | null {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

function write(key: string, value: string): void {
  try {
    localStorage.setItem(key, value);
  } catch {
    return;
  }
}

function spot(): { x: number; y: number } {
  try {
    const s = (JSON.parse(read(SPOT_KEY) ?? "{}") as { settings?: { x?: unknown; y?: unknown } }).settings;
    if (typeof s?.x === "number" && typeof s.y === "number") return { x: s.x, y: s.y };
  } catch {
    return { x: 0, y: 0 };
  }
  return { x: 0, y: 0 };
}

export function wireRail(dialog: HTMLElement, head: HTMLElement, nav: HTMLElement): WiredRail {
  const foldBtn = h("button", { class: "dialog__fold", attrs: { type: "button" } }, iconNode("chevrons-left"));
  const rail = h("div", { class: "dialog__rail" }, nav, foldBtn);
  const wire = document.createElementNS(SVG, "svg");
  wire.setAttribute("class", "dialog__wire");
  wire.setAttribute("aria-hidden", "true");
  const shade = document.createElementNS(SVG, "path");
  const line = document.createElementNS(SVG, "path");
  shade.setAttribute("class", "dialog__wire-shade");
  line.setAttribute("class", "dialog__wire-line");
  wire.append(shade, line);
  const port = h("span", { class: "dialog__port", attrs: { "aria-hidden": "true" } });
  head.after(rail, wire, port);

  let current: HTMLElement | null = null;
  let frame = 0;
  let drawn = "";
  let portAt = -1;
  let offset = { x: 0, y: 0 };

  const draw = (): void => {
    frame = 0;
    if (!current || !dialog.offsetWidth || !wire.getClientRects().length) return;
    const from = current.offsetTop - nav.offsetTop;
    if (from < nav.scrollTop || from + current.offsetHeight > nav.scrollTop + nav.clientHeight) {
      nav.scrollTop = from < nav.scrollTop ? from - 6 : from + current.offsetHeight - nav.clientHeight + 6;
    }
    const portY = head.offsetTop + head.offsetHeight;
    const x = rail.offsetLeft + rail.clientLeft + current.offsetLeft + current.offsetWidth;
    const y = Math.round(rail.offsetTop + rail.clientTop + current.offsetTop - nav.scrollTop + current.offsetHeight / 2);
    const edge = rail.offsetLeft + rail.offsetWidth;
    const trunk = Math.round(edge * 0.55);
    const dy = portY - y;
    const dir = dy > 0 ? 1 : -1;
    const d =
      Math.abs(dy) < 2 * BEND
        ? `M ${x} ${y} H ${trunk} V ${portY} H -7`
        : `M ${x} ${y} H ${trunk - BEND} a ${BEND} ${BEND} 0 0 ${dir > 0 ? 1 : 0} ${BEND} ${dir * BEND} V ${portY - dir * BEND} a ${BEND} ${BEND} 0 0 ${dir > 0 ? 0 : 1} ${BEND} ${dir * BEND} H -7`;
    if (d !== drawn) {
      drawn = d;
      shade.setAttribute("d", d);
      line.setAttribute("d", d);
    }
    if (portY !== portAt) {
      portAt = portY;
      port.style.transform = `translateY(${portY}px)`;
    }
  };
  const queue = (): void => {
    if (!frame) frame = requestAnimationFrame(draw);
  };

  const fold = (on: boolean): void => {
    dialog.classList.toggle("is-rail-folded", on);
    const name = on ? t("Expand tabs") : t("Collapse tabs");
    setAttr(foldBtn, "aria-label", name);
    setAttr(foldBtn, "title", name);
    setAttr(foldBtn, "aria-expanded", String(!on));
    queue();
  };
  fold(read(FOLD_KEY) === "1");
  foldBtn.addEventListener("click", () => {
    const on = !dialog.classList.contains("is-rail-folded");
    fold(on);
    write(FOLD_KEY, on ? "1" : "0");
  });

  const place = (x: number, y: number): void => {
    const r = dialog.getBoundingClientRect();
    if (!r.width) return;
    const left = r.left - offset.x;
    const top = r.top - offset.y;
    offset = {
      x: Math.min(Math.max(x, REACH_X - r.width - left), window.innerWidth - REACH_X - left),
      y: Math.min(Math.max(y, -top), window.innerHeight - REACH_Y - top),
    };
    dialog.style.translate = offset.x || offset.y ? `${offset.x}px ${offset.y}px` : "";
  };
  head.addEventListener("pointerdown", (e) => {
    if (e.button !== 0 || (e.target as Element).closest("button, input") || !wire.getClientRects().length) return;
    const at = { ...offset };
    const move = (ev: PointerEvent): void => place(at.x + ev.clientX - e.clientX, at.y + ev.clientY - e.clientY);
    const end = (): void => {
      head.removeEventListener("pointermove", move);
      head.removeEventListener("pointerup", end);
      head.removeEventListener("pointercancel", end);
      write(SPOT_KEY, JSON.stringify({ settings: offset }));
    };
    head.setPointerCapture(e.pointerId);
    head.addEventListener("pointermove", move);
    head.addEventListener("pointerup", end);
    head.addEventListener("pointercancel", end);
  });

  nav.addEventListener("scroll", queue, { passive: true });
  new ResizeObserver(queue).observe(dialog);
  window.addEventListener(
    "resize",
    () => {
      if ((offset.x || offset.y) && wire.getClientRects().length) place(offset.x, offset.y);
      queue();
    },
    { passive: true },
  );

  return {
    mark: (tab) => {
      current = tab;
      queue();
    },
    opened: () => {
      dialog.style.translate = "";
      offset = { x: 0, y: 0 };
      const kept = spot();
      if (wire.getClientRects().length && (kept.x || kept.y)) place(kept.x, kept.y);
      queue();
    },
  };
}
