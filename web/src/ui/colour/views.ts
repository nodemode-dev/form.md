import { byte, clamp, fromHsv, fromLab, hexOf, hsvInto, labInto, toHsv, toLab, type HSV, type RGB } from "./maths";

export type View = "wheel" | "field" | "sliders";
export const VIEWS: ReadonlyArray<readonly [View, string]> = [
  ["wheel", "Wheel"],
  ["field", "Field"],
  ["sliders", "Sliders"],
];

export type Axis = "h" | "s" | "v" | "r" | "g" | "b" | "l" | "a" | "k";
type Family = "hsb" | "rgb" | "lab";
export const AXES: readonly Axis[] = ["h", "s", "v", "r", "g", "b", "l", "a", "k"];
export const LAYOUT: Record<Axis, { x: Axis; y: Axis; family: Family }> = {
  h: { x: "s", y: "v", family: "hsb" },
  s: { x: "h", y: "v", family: "hsb" },
  v: { x: "h", y: "s", family: "hsb" },
  r: { x: "b", y: "g", family: "rgb" },
  g: { x: "b", y: "r", family: "rgb" },
  b: { x: "r", y: "g", family: "rgb" },
  l: { x: "a", y: "k", family: "lab" },
  a: { x: "k", y: "l", family: "lab" },
  k: { x: "a", y: "l", family: "lab" },
};
export const AXIS_LETTER: Record<Axis, string> = { h: "H", s: "S", v: "B", r: "R", g: "G", b: "B", l: "L", a: "a", k: "b" };
export const AXIS_NAME: Record<Axis, string> = { h: "Hue", s: "Saturation", v: "Brightness", r: "Red", g: "Green", b: "Blue", l: "Lightness", a: "a (green to red)", k: "b (blue to yellow)" };

export function axisValue(a: Axis, c: RGB, hue: number): number {
  switch (a) {
    case "h":
      return hue / 360;
    case "s":
      return toHsv(c, hue)[1];
    case "v":
      return toHsv(c, hue)[2];
    case "r":
      return c.r / 255;
    case "g":
      return c.g / 255;
    case "b":
      return c.b / 255;
    default: {
      const lab = toLab(c);
      return a === "l" ? lab[0] / 100 : ((a === "a" ? lab[1] : lab[2]) + 128) / 255;
    }
  }
}

export function colourFrom(strip: Axis, sv: number, xv: number, yv: number, fast = false): RGB {
  const L = LAYOUT[strip];
  const v: Partial<Record<Axis, number>> = { [strip]: sv, [L.x]: xv, [L.y]: yv };
  const n = (a: Axis): number => clamp(v[a] ?? 0, 0, 1);
  if (L.family === "hsb") return fromHsv(Math.min(359.99, n("h") * 360), n("s"), n("v"));
  if (L.family === "rgb") return { r: byte(n("r") * 255), g: byte(n("g") * 255), b: byte(n("b") * 255) };
  return fromLab(n("l") * 100, n("a") * 255 - 128, n("k") * 255 - 128, fast);
}

const SLOT: Record<Axis, number> = { h: 0, s: 1, v: 2, r: 0, g: 1, b: 2, l: 0, a: 1, k: 2 };
const comp = new Float64Array(3);
function writeAxis(axis: Axis, sv: number, xv: number, yv: number, d: Uint8ClampedArray, o: number): void {
  const L = LAYOUT[axis];
  comp[SLOT[axis]] = sv;
  comp[SLOT[L.x]] = xv;
  comp[SLOT[L.y]] = yv;
  const c0 = comp[0] ?? 0;
  const c1 = comp[1] ?? 0;
  const c2 = comp[2] ?? 0;
  if (L.family === "hsb") hsvInto(Math.min(359.99, c0 * 360), c1, c2, d, o);
  else if (L.family === "rgb") {
    d[o] = c0 * 255;
    d[o + 1] = c1 * 255;
    d[o + 2] = c2 * 255;
  } else labInto(c0 * 100, c1 * 255 - 128, c2 * 255 - 128, d, o);
  d[o + 3] = 255;
}

const images = new Map<string, ImageData>();
function fieldImage(g: CanvasRenderingContext2D, W: number, H: number): ImageData {
  const k = `${W}x${H}`;
  let img = images.get(k);
  if (!img) {
    img = g.createImageData(W, H);
    images.set(k, img);
  }
  return img;
}

export function paintAxisField(g: CanvasRenderingContext2D, W: number, H: number, axis: Axis, sv: number): void {
  if (axis === "h") {
    g.fillStyle = hexOf(fromHsv(Math.min(359.99, sv * 360), 1, 1));
    g.fillRect(0, 0, W, H);
    const white = g.createLinearGradient(0, 0, W, 0);
    white.addColorStop(0, "#ffffff");
    white.addColorStop(1, "rgba(255,255,255,0)");
    g.fillStyle = white;
    g.fillRect(0, 0, W, H);
    const black = g.createLinearGradient(0, 0, 0, H);
    black.addColorStop(0, "rgba(0,0,0,0)");
    black.addColorStop(1, "#000000");
    g.fillStyle = black;
    g.fillRect(0, 0, W, H);
    return;
  }
  const img = fieldImage(g, W, H);
  const d = img.data;
  for (let j = 0; j < H; j++) for (let i = 0; i < W; i++) writeAxis(axis, sv, i / (W - 1), 1 - j / (H - 1), d, (j * W + i) * 4);
  g.putImageData(img, 0, 0);
}

export function paintAxisStrip(g: CanvasRenderingContext2D, W: number, H: number, axis: Axis, xv: number, yv: number): void {
  if (axis === "h") {
    const rainbow = g.createLinearGradient(0, 0, 0, H);
    for (let i = 0; i <= 6; i++) rainbow.addColorStop(i / 6, hexOf(fromHsv((i * 60) % 360 || (i ? 359.99 : 0), 1, 1)));
    g.fillStyle = rainbow;
    g.fillRect(0, 0, W, H);
    return;
  }
  const img = fieldImage(g, W, H);
  const d = img.data;
  for (let j = 0; j < H; j++) {
    const row = j * W * 4;
    writeAxis(axis, 1 - j / (H - 1), xv, yv, d, row);
    for (let i = 1; i < W; i++) {
      const o = row + i * 4;
      d[o] = d[row] ?? 0;
      d[o + 1] = d[row + 1] ?? 0;
      d[o + 2] = d[row + 2] ?? 0;
      d[o + 3] = 255;
    }
  }
  g.putImageData(img, 0, 0);
}

export interface Wheel {
  cx: number;
  cy: number;
  R: number;
  ring: number;
  tri: number;
}
export function wheelGeometry(W: number, H: number): Wheel {
  const R = Math.max(4, Math.min(W, H) / 2 - 1);
  const ring = R * 0.8;
  return { cx: W / 2, cy: H / 2, R, ring, tri: ring - Math.max(3, R * 0.05) };
}
type Pt = [number, number];
function corners(h: number, g: Wheel): { hue: Pt; white: Pt; black: Pt } {
  const a = (-h * Math.PI) / 180;
  const at = (t: number): Pt => [g.cx + g.tri * Math.cos(t), g.cy + g.tri * Math.sin(t)];
  return { hue: at(a), white: at(a + (2 * Math.PI) / 3), black: at(a - (2 * Math.PI) / 3) };
}
function triangleSv(x: number, y: number, c: ReturnType<typeof corners>): [number, number] {
  const ux = c.white[0] - c.black[0];
  const uy = c.white[1] - c.black[1];
  const wx = c.hue[0] - c.white[0];
  const wy = c.hue[1] - c.white[1];
  const px = x - c.black[0];
  const py = y - c.black[1];
  const det = ux * wy - uy * wx;
  if (!det) return [0, 0];
  let a = (px * wy - py * wx) / det;
  let b = (ux * py - uy * px) / det;
  a = clamp(a, 0, 1);
  b = clamp(b, 0, a);
  return [a ? b / a : 0, a];
}

export function paintRing(g: CanvasRenderingContext2D, W: number, H: number): void {
  const geo = wheelGeometry(W, H);
  g.clearRect(0, 0, W, H);
  for (let d = 0; d < 360; d += 1) {
    const a0 = (-(d + 1.5) * Math.PI) / 180;
    const a1 = (-(d - 0.5) * Math.PI) / 180;
    g.beginPath();
    g.arc(geo.cx, geo.cy, geo.R, a0, a1);
    g.arc(geo.cx, geo.cy, geo.ring, a1, a0, true);
    g.closePath();
    g.fillStyle = hexOf(fromHsv(d, 1, 1));
    g.fill();
  }
}

export function paintTriangle(g: CanvasRenderingContext2D, W: number, H: number, h: number): void {
  const geo = wheelGeometry(W, H);
  const c = corners(h, geo);
  g.clearRect(0, 0, W, H);
  const x0 = Math.max(0, Math.floor(Math.min(c.hue[0], c.white[0], c.black[0])) - 1);
  const x1 = Math.min(W - 1, Math.ceil(Math.max(c.hue[0], c.white[0], c.black[0])) + 1);
  const y0 = Math.max(0, Math.floor(Math.min(c.hue[1], c.white[1], c.black[1])) - 1);
  const y1 = Math.min(H - 1, Math.ceil(Math.max(c.hue[1], c.white[1], c.black[1])) + 1);
  const w = x1 - x0 + 1;
  const hh = y1 - y0 + 1;
  if (w <= 0 || hh <= 0) return;
  const img = fieldImage(g, W, H);
  const dd = img.data;
  const edge = (p: Pt, q: Pt, x: number, y: number): number => ((q[0] - p[0]) * (y - p[1]) - (q[1] - p[1]) * (x - p[0])) / Math.hypot(q[0] - p[0], q[1] - p[1]);
  const sign = edge(c.hue, c.white, c.black[0], c.black[1]) > 0 ? 1 : -1;
  const ux = c.white[0] - c.black[0];
  const uy = c.white[1] - c.black[1];
  const wx = c.hue[0] - c.white[0];
  const wy = c.hue[1] - c.white[1];
  const det = ux * wy - uy * wx || 1;
  const hue = Math.min(359.99, h);
  for (let y = y0; y <= y1; y++) {
    for (let x = x0; x <= x1; x++) {
      const px = x + 0.5;
      const py = y + 0.5;
      const o = (y * W + x) * 4;
      const cover = clamp(Math.min(sign * edge(c.hue, c.white, px, py), sign * edge(c.white, c.black, px, py), sign * edge(c.black, c.hue, px, py)) + 0.5, 0, 1);
      if (cover <= 0) {
        dd[o + 3] = 0;
        continue;
      }
      const qx = px - c.black[0];
      const qy = py - c.black[1];
      const vv = clamp((qx * wy - qy * wx) / det, 0, 1);
      const b = clamp((ux * qy - uy * qx) / det, 0, vv);
      hsvInto(hue, vv ? b / vv : 0, vv, dd, o);
      dd[o + 3] = cover * 255;
    }
  }
  g.putImageData(img, 0, 0, x0, y0, w, hh);
}

export function wheelMarks(W: number, H: number, hsv: HSV): { tri: Pt; ring: Pt } {
  const [h, s, v] = hsv;
  const geo = wheelGeometry(W, H);
  const c = corners(h, geo);
  const a = (-h * Math.PI) / 180;
  const mid = (geo.R + geo.ring) / 2;
  return {
    tri: [c.black[0] + v * (c.white[0] - c.black[0]) + v * s * (c.hue[0] - c.white[0]), c.black[1] + v * (c.white[1] - c.black[1]) + v * s * (c.hue[1] - c.white[1])],
    ring: [geo.cx + mid * Math.cos(a), geo.cy + mid * Math.sin(a)],
  };
}

export function wheelPart(x: number, y: number, W: number, H: number): "ring" | "area" {
  const geo = wheelGeometry(W, H);
  return Math.hypot(x - geo.cx, y - geo.cy) >= geo.ring - 2 ? "ring" : "area";
}

export function pickWheel(part: "ring" | "area", x: number, y: number, W: number, H: number, hsv: HSV): HSV {
  const [h, s, v] = hsv;
  const geo = wheelGeometry(W, H);
  if (part === "ring") return [((-Math.atan2(y - geo.cy, x - geo.cx) * 180) / Math.PI + 360) % 360, s, v];
  const [ss, vv] = triangleSv(x, y, corners(h, geo));
  return [h, ss, vv];
}

export type SliderSet = "hsb" | "rgb" | "lab" | "gray";
export const SLIDER_SETS: ReadonlyArray<readonly [SliderSet, string]> = [
  ["hsb", "HSB"],
  ["rgb", "RGB"],
  ["lab", "Lab"],
  ["gray", "Gray"],
];
export interface Channel {
  label: string;
  name: string;
  min: number;
  max: number;
  unit: string;
}
export const CHANNELS: Record<SliderSet, Channel[]> = {
  hsb: [
    { label: "H", name: "Hue", min: 0, max: 360, unit: "°" },
    { label: "S", name: "Saturation", min: 0, max: 100, unit: "%" },
    { label: "B", name: "Brightness", min: 0, max: 100, unit: "%" },
  ],
  rgb: [
    { label: "R", name: "Red", min: 0, max: 255, unit: "" },
    { label: "G", name: "Green", min: 0, max: 255, unit: "" },
    { label: "B", name: "Blue", min: 0, max: 255, unit: "" },
  ],
  lab: [
    { label: "L", name: "Lightness", min: 0, max: 100, unit: "" },
    { label: "a", name: "a (green to red)", min: -128, max: 127, unit: "" },
    { label: "b", name: "b (blue to yellow)", min: -128, max: 127, unit: "" },
  ],
  gray: [{ label: "K", name: "Black", min: 0, max: 100, unit: "%" }],
};

export function readChannels(set: SliderSet, c: RGB, hsv: HSV): number[] {
  if (set === "hsb") return [hsv[0], hsv[1] * 100, hsv[2] * 100];
  if (set === "gray") return [(1 - (0.299 * c.r + 0.587 * c.g + 0.114 * c.b) / 255) * 100];
  if (set === "rgb") return [c.r, c.g, c.b];
  return toLab(c);
}

export function writeChannels(set: SliderSet, v: number[]): RGB {
  const at = (i: number): number => v[i] ?? 0;
  if (set === "hsb") return fromHsv(Math.min(359.99, clamp(at(0), 0, 360)), clamp(at(1), 0, 100) / 100, clamp(at(2), 0, 100) / 100);
  if (set === "gray") {
    const g = byte(255 * (1 - clamp(at(0), 0, 100) / 100));
    return { r: g, g, b: g };
  }
  if (set === "rgb") return { r: byte(at(0)), g: byte(at(1)), b: byte(at(2)) };
  return fromLab(clamp(at(0), 0, 100), clamp(at(1), -128, 127), clamp(at(2), -128, 127));
}

export function trackOf(set: SliderSet, v: number[], i: number): string {
  const ch = CHANNELS[set][i];
  if (!ch) return "none";
  const stops: string[] = [];
  const held = set === "hsb" ? [v[0] ?? 0, Math.max(v[1] ?? 0, 1), Math.max(v[2] ?? 0, 1)] : v;
  for (let k = 0; k <= 6; k++) {
    const w = [...held];
    w[i] = ch.min + ((ch.max - ch.min) * k) / 6;
    if (set === "hsb" && i === 0) {
      w[1] = Math.max(v[1] ?? 0, 60);
      w[2] = Math.max(v[2] ?? 0, 60);
    }
    stops.push(hexOf(writeChannels(set, w)));
  }
  return `linear-gradient(to right, ${stops.join(", ")})`;
}
