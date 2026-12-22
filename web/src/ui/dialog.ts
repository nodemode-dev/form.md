import { t } from "../engine/i18n";
import { byId, h, setText } from "./dom";
import { actions, button, field, input, type Variant } from "./form";
import { type IconName, iconNode } from "./icons";
import { openLayer } from "./layers";

export interface Tab {
  id: string;
  label: string;
  icon: IconName;
  visible?: () => boolean;
  render: (panel: HTMLElement) => void | (() => void);
}

export interface DialogHandle {
  open(tab?: string): void;
  close(): void;
  isOpen(): boolean;
  title(text: string): void;
  body: HTMLElement;
}

export interface Parts {
  scrim: HTMLElement;
  dialog: HTMLElement;
  title: HTMLElement;
  body: HTMLElement;
}

export function shell(size: "sm" | "md" | "lg", label: string): Parts {
  const id = `dlg-${Math.random().toString(36).slice(2, 9)}`;
  const title = h("h2", { class: "dialog__title", attrs: { id }, text: label });
  const close = h("button", { class: "icon-btn", attrs: { type: "button", "aria-label": t("Close"), "data-tip": t("Close"), "data-command": "layers.closeTop" } }, iconNode("close"));
  const body = h("div", { class: size === "lg" ? "dialog__layout" : "dialog__body" });
  const dialog = h(
    "div",
    { class: `dialog dialog--${size}`, attrs: { role: "dialog", "aria-modal": "true", "aria-labelledby": id, tabindex: "-1" } },
    h("header", { class: "dialog__head" }, title, close),
    body,
  );
  const scrim = h("div", { class: "scrim", attrs: { "aria-hidden": "true" } });
  scrim.hidden = true;
  dialog.hidden = true;
  byId("overlay-root").append(scrim, dialog);
  return { scrim, dialog, title, body };
}

export function controller(parts: Parts, onOpen: (tab?: string) => void, onClose?: () => void, initialFocus?: () => HTMLElement | null): DialogHandle {
  let closeLayer: (() => void) | null = null;
  let hideTimer: ReturnType<typeof setTimeout> | undefined;
  const handle: DialogHandle = {
    body: parts.body,
    isOpen: () => closeLayer !== null,
    title: (text) => setText(parts.title, text),
    open(tab) {
      clearTimeout(hideTimer);
      onOpen(tab);
      if (closeLayer) return;
      parts.scrim.hidden = false;
      parts.dialog.hidden = false;
      requestAnimationFrame(() => {
        parts.scrim.classList.add("is-visible");
        parts.dialog.classList.add("is-visible");
      });
      closeLayer = openLayer({
        el: parts.dialog,
        modal: true,
        dismissOnOutside: true,
        initialFocus: initialFocus?.() ?? parts.dialog,
        onClose: () => {
          closeLayer = null;
          parts.scrim.classList.remove("is-visible");
          parts.dialog.classList.remove("is-visible");
          hideTimer = setTimeout(() => {
            parts.scrim.hidden = true;
            parts.dialog.hidden = true;
          }, 220);
          onClose?.();
        },
      });
    },
    close() {
      closeLayer?.();
    },
  };
  return handle;
}

export interface ConfirmOptions {
  title: string;
  body: string | HTMLElement;
  confirm: string;
  variant?: Variant;
  cancel?: string;
}

export function confirmDialog(o: ConfirmOptions): Promise<boolean> {
  return new Promise((resolve) => {
    const parts = shell("sm", o.title);
    parts.dialog.classList.add("dialog--confirm");
    const msg = typeof o.body === "string" ? h("p", { class: "section__lead", text: o.body }) : o.body;
    const ok = button(o.confirm, o.variant ?? "primary");
    const cancel = button(o.cancel ?? t("Cancel"), "ghost");
    parts.body.append(msg);
    parts.dialog.append(h("footer", { class: "dialog__foot" }, cancel, ok));
    let result = false;
    const handle = controller(
      parts,
      () => undefined,
      () => {
        resolve(result);
        setTimeout(() => {
          parts.scrim.remove();
          parts.dialog.remove();
        }, 260);
      },
      () => cancel,
    );
    ok.addEventListener("click", () => {
      result = true;
      handle.close();
    });
    cancel.addEventListener("click", () => handle.close());
    handle.open();
  });
}

export interface TypedConfirmOptions {
  title: string;
  body: string;
  expect: string;
  confirm: string;
}

export function confirmTyped(o: TypedConfirmOptions): Promise<boolean> {
  return new Promise((resolve) => {
    let ok = false;
    simpleDialog(
      o.title,
      (body, close) => {
        const typed = input({ autocomplete: "off" });
        const go = button(o.confirm, "danger", undefined, "submit");
        go.disabled = true;
        typed.addEventListener("input", () => {
          go.disabled = typed.value.trim() !== o.expect.trim();
        });
        const cancel = button(t("Cancel"), "ghost");
        cancel.addEventListener("click", close);
        const form = h(
          "form",
          { class: "form-grid", attrs: { novalidate: "" } },
          h("p", { class: "section__lead", text: o.body }),
          field(t("Type {name} to confirm", { name: o.expect }), typed),
          actions(cancel, go),
        );
        form.addEventListener("submit", (e) => {
          e.preventDefault();
          if (go.disabled) return;
          ok = true;
          close();
        });
        body.append(form);
        return typed;
      },
      () => resolve(ok),
    );
  });
}

export function simpleDialog(title: string, build: (body: HTMLElement, close: () => void) => HTMLElement | void, onClose?: () => void, size: "sm" | "md" | "lg" = "sm"): DialogHandle {
  const parts = shell(size, title);
  let handle: DialogHandle | null = null;
  const initial = build(parts.body, () => handle?.close());
  handle = controller(
    parts,
    () => undefined,
    () => {
      onClose?.();
      setTimeout(() => {
        parts.scrim.remove();
        parts.dialog.remove();
      }, 260);
    },
    () => initial ?? null,
  );
  handle.open();
  return handle;
}
