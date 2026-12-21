import { byId, setAttr } from "./dom";
import { hasLayers } from "./layers";

export interface BarMenu {
  button: HTMLButtonElement;
  open: () => () => void;
}

const initial = (b: BarMenu): string => (b.button.textContent ?? "").trim().charAt(0).toLowerCase();

export function bindMenubar(menus: BarMenu[], mac: boolean): void {
  const root = document.documentElement;
  let openAt = -1;
  let close: (() => void) | null = null;
  let lone = false;
  let back: HTMLElement | null = null;

  const isOpen = (): boolean => menus[openAt]?.button.getAttribute("aria-expanded") === "true";
  const open = (i: number): void => {
    const at = (i + menus.length) % menus.length;
    const menu = menus[at];
    if (!menu) return;
    if (isOpen()) close?.();
    openAt = at;
    close = menu.open();
  };
  const focus = (i: number): void => menus[(i + menus.length) % menus.length]?.button.focus();
  const mnemonics = (on: boolean): void => setAttr(root, "data-mnemonics", on ? "" : null);

  menus.forEach((menu, i) => {
    setAttr(menu.button, "tabindex", i === 0 ? "0" : "-1");
    menu.button.addEventListener("click", () => {
      const closedAt = Number(menu.button.dataset.menuClosedAt ?? -1000);
      if (menu.button.getAttribute("aria-expanded") !== "true" && performance.now() - closedAt > 350) open(i);
    });
    menu.button.addEventListener("pointerenter", (e) => {
      if (e.pointerType !== "touch" && isOpen() && openAt !== i) open(i);
    });
  });

  const inside = (e: KeyboardEvent): boolean => {
    if (e.key === "ArrowRight") open(openAt + 1);
    else if (e.key === "ArrowLeft") open(openAt - 1);
    else if (e.key.length === 1 && /\S/.test(e.key) && !e.shiftKey) {
      const items = [...byId("overlay-root").querySelectorAll<HTMLElement>(".menu--card .menu__item")];
      const at = items.indexOf(document.activeElement as HTMLElement);
      const next = [...items.slice(at + 1), ...items.slice(0, at + 1)].find((n) => n.querySelector(".menu__label")?.textContent?.trim().toLowerCase().startsWith(e.key.toLowerCase()));
      next?.focus();
    } else return false;
    return true;
  };

  const onBar = (e: KeyboardEvent, at: number): boolean => {
    if (e.key === "ArrowRight") focus(at + 1);
    else if (e.key === "ArrowLeft") focus(at - 1);
    else if (e.key === "Home") focus(0);
    else if (e.key === "End") focus(-1);
    else if (e.key === "ArrowDown" || e.key === "ArrowUp" || e.key === "Enter" || e.key === " ") open(at);
    else if (e.key === "Escape") {
      if (back?.isConnected) back.focus();
      else menus[at]?.button.blur();
      back = null;
    } else if (e.key.length === 1 && /\S/.test(e.key)) {
      const hit = menus.findIndex((m) => initial(m) === e.key.toLowerCase());
      if (hit >= 0) open(hit);
    } else return false;
    return true;
  };

  const key = (e: KeyboardEvent): boolean => {
    if (e.ctrlKey || e.metaKey) return false;
    if (isOpen()) return !e.altKey && inside(e);
    if (hasLayers()) return false;
    const at = menus.findIndex((m) => m.button === document.activeElement);
    if (at >= 0 && !e.altKey && !e.shiftKey && onBar(e, at)) return true;
    if (e.key === "F10" && !e.altKey && !e.shiftKey) {
      open(0);
      return true;
    }
    if (!e.altKey || e.shiftKey || mac || !/^Key[A-Z]$/.test(e.code)) return false;
    const hit = menus.findIndex((m) => initial(m) === e.code.slice(3).toLowerCase());
    if (hit < 0) return false;
    open(hit);
    return true;
  };

  document.addEventListener(
    "keydown",
    (e) => {
      if (e.key === "Alt") {
        lone = !e.repeat && !mac && !hasLayers() && !e.ctrlKey && !e.metaKey && !e.shiftKey ? true : lone && e.repeat;
        mnemonics(lone);
        return;
      }
      lone = false;
      mnemonics(false);
      if (!key(e)) return;
      e.preventDefault();
      e.stopPropagation();
    },
    true,
  );
  document.addEventListener(
    "keyup",
    (e) => {
      if (e.key !== "Alt") return;
      mnemonics(false);
      if (!lone) return;
      lone = false;
      e.preventDefault();
      const from = document.activeElement;
      if (from instanceof HTMLElement && from !== document.body && !menus.some((m) => m.button === from)) back = from;
      focus(0);
    },
    true,
  );
  const cancel = (): void => {
    lone = false;
    mnemonics(false);
  };
  document.addEventListener("pointerdown", cancel, true);
  window.addEventListener("blur", cancel);
}
