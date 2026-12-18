import { h, setAttr } from "../dom";
import { cssOf, hexaOf, parseHex } from "./maths";
import { closeColourPicker, colourPickerOpen, openColourPicker } from "./picker";

export interface ColourSwatchOptions {
  value?: string;
  label: string;
  className?: string;
  alpha?: boolean;
  onInput?: (value: string) => void;
  onChange?: (value: string) => void;
}

export interface ColourSwatch {
  readonly el: HTMLButtonElement;
  value: string;
  set(value: string, silent?: boolean): void;
  disabled: boolean;
  open(): void;
}

export function colourSwatch(o: ColourSwatchOptions): ColourSwatch {
  const alpha = o.alpha === true;
  const btn = h("button", { class: `cs${o.className ? ` ${o.className}` : ""}`, attrs: { type: "button", "aria-haspopup": "dialog", "aria-expanded": "false", "aria-label": o.label, "data-tip": o.label } }, h("i", { class: "cs-chip" }));
  const norm = (v: string): string | null => {
    const p = parseHex(v);
    return p ? hexaOf(p.c, alpha ? p.a : 1, alpha) : null;
  };
  let value = norm(o.value ?? "") ?? "#000000";
  const paint = (): void => {
    const p = parseHex(value);
    const c = p ? cssOf(p.c, p.a) : "transparent";
    if (btn.style.getPropertyValue("--c") !== c) btn.style.setProperty("--c", c);
  };
  paint();
  const open = (): void => {
    if (btn.disabled) return;
    if (colourPickerOpen(btn)) {
      closeColourPicker();
      return;
    }
    btn.classList.add("is-open");
    setAttr(btn, "aria-expanded", "true");
    openColourPicker(btn, value, {
      alpha,
      label: o.label,
      onInput: (v) => {
        value = v;
        paint();
        o.onInput?.(v);
      },
      onChange: (v) => {
        value = v;
        paint();
        o.onChange?.(v);
      },
      onClose: () => {
        btn.classList.remove("is-open");
        setAttr(btn, "aria-expanded", "false");
      },
    });
  };
  btn.addEventListener("click", open);
  return {
    el: btn,
    get value() {
      return value;
    },
    set value(v: string) {
      const n = norm(v);
      if (n) {
        value = n;
        paint();
      }
    },
    set(v, silent = false) {
      const n = norm(v);
      if (!n) return;
      value = n;
      paint();
      if (silent) return;
      o.onInput?.(n);
      o.onChange?.(n);
    },
    get disabled() {
      return btn.disabled;
    },
    set disabled(on: boolean) {
      if (btn.disabled !== on) btn.disabled = on;
      if (on && colourPickerOpen(btn)) closeColourPicker();
    },
    open,
  };
}
