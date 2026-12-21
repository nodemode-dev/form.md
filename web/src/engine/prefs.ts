export type ThemePref = "dark" | "light" | "auto";
export type SidebarMode = "expanded" | "collapsed";
export type Density = "compact" | "standard" | "comfortable";
export type ContrastPref = "auto" | "standard" | "high";
export type StartupPref = "continue" | "home";

export interface Look {
  dark: string;
  light: string;
  accent: string;
  density: Density;
  contrast: ContrastPref;
  at: number;
}

export interface ServerLook extends Look {
  mode: ThemePref;
}

export const DARK_THEMES = ["formdark", "studio", "night", "graphite", "midnight", "forest", "ember", "violet", "slate", "mono", "ocean", "rose", "terminal", "contrast", "amoled", "coal", "dusk", "fjord", "aurora", "cocoa", "dark"] as const;
export const OLED_THEMES: readonly string[] = ["amoled", "formdark"];
export const LIGHT_THEMES = ["daylight", "sand", "paper", "mist", "sage", "blossom", "light", "contrast"] as const;
export const ACCENTS = ["#ff7a59", "#f97316", "#ef4444", "#ec4899", "#a855f7", "#6366f1", "#3b82f6", "#14b8a6", "#22c55e", "#eab308"] as const;
export const DENSITIES: readonly Density[] = ["compact", "standard", "comfortable"];
export const CONTRASTS: readonly ContrastPref[] = ["auto", "standard", "high"];
export const DEFAULT_LOOK: Look = { dark: "dark", light: "light", accent: "", density: "standard", contrast: "auto", at: 0 };
export const NEW_LOOK: Look = { ...DEFAULT_LOOK, dark: "formdark", accent: "#ff7a59" };

export interface KeyValueStore {
  get(key: string): string | null;
  set(key: string, value: string): void;
}

export const PREF_KEYS = {
  theme: "formmd.theme",
  sidebar: "formmd.sidebar",
  look: "formmd.look",
  startup: "formmd.startup",
} as const;

export function readThemePref(store: KeyValueStore): ThemePref {
  const v = store.get(PREF_KEYS.theme);
  return v === "light" || v === "auto" || v === "dark" ? v : "auto";
}

export function readSidebar(store: KeyValueStore): SidebarMode {
  return store.get(PREF_KEYS.sidebar) === "collapsed" ? "collapsed" : "expanded";
}

function pick<T extends string>(v: unknown, list: readonly T[], fallback: T): T {
  return list.includes(v as T) ? (v as T) : fallback;
}

export function normalizeLook(raw: unknown): Look {
  const r = (raw && typeof raw === "object" ? raw : {}) as Record<string, unknown>;
  const accent = typeof r.accent === "string" && /^#[0-9a-f]{6}$/i.test(r.accent) ? r.accent.toLowerCase() : "";
  const at = typeof r.at === "number" && Number.isFinite(r.at) && r.at > 0 ? Math.floor(r.at) : 0;
  return {
    dark: pick(r.dark, DARK_THEMES, "dark"),
    light: pick(r.light, LIGHT_THEMES, "light"),
    accent,
    density: pick(r.density, DENSITIES, "standard"),
    contrast: pick(r.contrast, CONTRASTS, "auto"),
    at,
  };
}

export function normalizeServerLook(raw: unknown): ServerLook | null {
  if (!raw || typeof raw !== "object") return null;
  const mode = (raw as { mode?: unknown }).mode;
  return { ...normalizeLook(raw), mode: mode === "light" || mode === "dark" ? mode : "auto" };
}

export function freshLook(store: KeyValueStore): boolean {
  return store.get(PREF_KEYS.look) === null && store.get(PREF_KEYS.theme) === null;
}

export function readLook(store: KeyValueStore): Look {
  if (freshLook(store)) return { ...NEW_LOOK };
  try {
    return normalizeLook(JSON.parse(store.get(PREF_KEYS.look) ?? "null"));
  } catch {
    return { ...DEFAULT_LOOK };
  }
}

export function writeLook(store: KeyValueStore, look: Look): void {
  store.set(PREF_KEYS.look, JSON.stringify(look));
}

export function accentTone(hex: string): "light" | "dark" {
  const n = parseInt(hex.slice(1), 16);
  return 0.2126 * (n >> 16) + 0.7152 * ((n >> 8) & 255) + 0.0722 * (n & 255) > 132 ? "light" : "dark";
}

function channels(hex: string): [number, number, number] {
  const n = parseInt(hex.slice(1, 7), 16);
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
}

function toward(hex: string, target: number, share: number): string {
  return `#${channels(hex)
    .map((c) => Math.round(c * (1 - share) + target * share).toString(16).padStart(2, "0"))
    .join("")}`;
}

export function accentInk(hex: string): "#000000" | "#ffffff" {
  const [r, g, b] = channels(hex);
  const lin = (c: number): number => {
    const v = c / 255;
    return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
  };
  const lum = 0.2126 * lin(r) + 0.7152 * lin(g) + 0.0722 * lin(b);
  return (lum + 0.05) / 0.05 >= 1.05 / (lum + 0.05) ? "#000000" : "#ffffff";
}

export function accentInks(hex: string): { dark: string; light: string; deep: string } {
  return { dark: accentInk(toward(hex, 255, 0.18)), light: accentInk(toward(hex, 0, 0.16)), deep: accentInk(toward(hex, 0, 0.38)) };
}

export function readStartup(store: KeyValueStore): StartupPref {
  return store.get(PREF_KEYS.startup) === "home" ? "home" : "continue";
}

export function writeStartup(store: KeyValueStore, value: StartupPref): void {
  store.set(PREF_KEYS.startup, value);
}

export function startOnHome(store: KeyValueStore): boolean {
  return readStartup(store) === "home";
}
