import type { Engine } from "../engine";
import { t } from "../engine/i18n";
import { type MenuEntry, openMenu } from "./menu";
import { bindMenubar } from "./menubar-keys";

type Invoke = (cmd: string, args?: Record<string, unknown>) => Promise<unknown>;
type Edge = "North" | "South" | "East" | "West" | "NorthEast" | "NorthWest" | "SouthEast" | "SouthWest";
type Item = string | "-" | { id: string; label: () => string; run: () => void };
interface Menu { label: () => string; items: Item[] }
export interface TitlebarState { own: boolean; desktop: boolean; setting: boolean }

export const titlebar: TitlebarState = { own: false, desktop: false, setting: false };

const MAXIMIZE = '<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.2" aria-hidden="true"><rect x="3.5" y="3.5" width="9" height="9" rx="0.5"/></svg>';
const RESTORE = '<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.2" aria-hidden="true"><rect x="3.5" y="5.5" width="7" height="7" rx="0.5"/><path d="M5.5 5.5v-2h7v7h-2"/></svg>';

function internals(): Invoke | null {
  const tauri = (window as unknown as { __TAURI_INTERNALS__?: { invoke?: Invoke } }).__TAURI_INTERNALS__;
  return tauri?.invoke ? tauri.invoke.bind(tauri) : null;
}

const win = (cmd: string, args: Record<string, unknown> = {}): Promise<unknown> => internals()?.(`plugin:window|${cmd}`, { label: "main", ...args }) ?? Promise.resolve(null);

function menus(): Menu[] {
  const own = document.documentElement.dataset.titlebar === "own";
  const windowItems: Item[] = ["dock.toggle", "agent.chat", "agent.claude", "formslot.status"];
  if (own) {
    windowItems.push("-", { id: "window.minimize", label: () => t("Minimize"), run: () => void win("minimize") }, { id: "window.maximize", label: () => t("Maximize"), run: () => void win("toggle_maximize") });
  }
  return [
    { label: () => t("File"), items: ["page.new", "templates.open", "transfer.import", "-", "search.open", "page.copyLink", "page.copyMarkdown", "-", "prefs.open"] },
    { label: () => t("Edit"), items: ["editor.undo", "editor.redo", "db.undo", "db.redo", "-", "page.find"] },
    { label: () => t("View"), items: ["shell.toggleSidebar", "shell.theme.toggle", "-", "nav.back", "nav.forward", "route.home", "library.open", "-", "view.zoomIn", "view.zoomOut", "view.zoomReset"] },
    { label: () => t("Extensions"), items: ["extensions.menu", "-", "extensions.panel", "extensions.reload", "extensions.manage"] },
    { label: () => t("Window"), items: windowItems },
    { label: () => t("Help"), items: ["palette.open", "shell.showShortcuts", "-", "demo.editor", "demo.views", "demo.publish"] },
  ];
}

function entries(engine: Engine, menu: Menu): MenuEntry[] {
  const out: MenuEntry[] = [];
  for (const item of menu.items) {
    if (item === "-") {
      if (out.length && out[out.length - 1]?.kind !== "separator") out.push({ kind: "separator" });
      continue;
    }
    if (typeof item === "object") {
      out.push({ label: item.label(), run: item.run });
      continue;
    }
    const command = engine.commands.get(item);
    if (!command || command.hidden?.() || command.enabled?.() === false) continue;
    const hint = engine.commands.keysOf?.(item)[0];
    out.push({ label: command.label(), command: item, ...(hint ? { hint } : {}), run: () => void engine.commands.run(item) });
  }
  if (out[out.length - 1]?.kind === "separator") out.pop();
  return out;
}

function fillMenus(engine: Engine, bar: HTMLElement): void {
  const made = menus().map((menu) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "titlebar__menu";
    button.setAttribute("aria-haspopup", "menu");
    button.setAttribute("aria-expanded", "false");
    button.textContent = menu.label();
    bar.append(button);
    return { button, open: () => openMenu(button, entries(engine, menu), { side: "bottom", align: "start", label: menu.label() }) };
  });
  bindMenubar(made, engine.platform.mac);
}

async function syncMax(button: HTMLButtonElement | null): Promise<void> {
  if (!button) return;
  const on = (await win("is_maximized").catch(() => false)) === true;
  if (button.dataset.max === String(on)) return;
  button.dataset.max = String(on);
  button.innerHTML = on ? RESTORE : MAXIMIZE;
  button.title = on ? t("Restore") : t("Maximize");
  button.setAttribute("aria-label", button.title);
}

export function mountTitlebar(engine: Engine): void {
  const root = document.querySelector<HTMLElement>(".titlebar");
  const bar = root?.querySelector<HTMLElement>(".titlebar__menus");
  if (!root || !bar || !document.documentElement.dataset.titlebar) return;
  fillMenus(engine, bar);
  const invoke = internals();
  if (!invoke) return;
  void invoke("titlebar_get").then((got) => {
    if (got && typeof got === "object") apply(got as TitlebarState);
  }, () => undefined);
  const max = root.querySelector<HTMLButtonElement>('[data-w="max"]');
  for (const b of root.querySelectorAll<HTMLButtonElement>("[data-w]")) {
    b.addEventListener("click", () => {
      if (b.dataset.w === "min") void win("minimize");
      if (b.dataset.w === "max") void win("toggle_maximize").then(() => syncMax(max));
      if (b.dataset.w === "close") void win("close");
    });
  }
  for (const edge of document.querySelectorAll<HTMLElement>(".titlebar-edge[data-dir]")) {
    edge.addEventListener("mousedown", (e) => {
      if (e.button !== 0) return;
      e.preventDefault();
      void win("start_resize_dragging", { value: edge.dataset.dir as Edge });
    });
  }
  window.addEventListener("resize", () => void syncMax(max));
  void syncMax(max);
}

export async function useDesktopTitlebar(on: boolean): Promise<TitlebarState> {
  const invoke = internals();
  if (!invoke) return titlebar;
  const next = await invoke("titlebar_set", { desktop: on });
  if (next && typeof next === "object") apply(next as TitlebarState);
  return titlebar;
}

function apply(next: TitlebarState): void {
  Object.assign(titlebar, next);
  const want = titlebar.own ? "own" : "desktop";
  const root = document.documentElement;
  if (root.dataset.titlebar !== want) root.dataset.titlebar = want;
}
