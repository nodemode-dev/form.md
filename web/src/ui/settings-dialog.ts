import type { Engine, Overlay } from "../engine";
import { t } from "../engine/i18n";
import { controller, type DialogHandle, type Parts, shell, type Tab } from "./dialog";
import { h, setAttr } from "./dom";
import { button } from "./form";
import { iconNode } from "./icons";
import { type WiredRail, wireRail } from "./wired";

export function tabbedDialog(label: string, tabs: Tab[], onClose?: () => void): DialogHandle {
  let parts: Parts | null = null;
  const panels = new Map<string, { tab: HTMLButtonElement; panel: HTMLElement; refresh?: () => void; rendered: boolean }>();
  let active = "";
  let wired: WiredRail | null = null;

  const build = (): Parts => {
    const p = shell("lg", label);
    const nav = h("nav", { class: "dialog__nav", attrs: { role: "tablist", "aria-orientation": "vertical" } });
    const holder = h("div", { class: "dialog__panels" });
    for (const tab of tabs) {
      const btn = h("button", { class: "dialog__tab", attrs: { type: "button", role: "tab", "aria-selected": "false", id: `tab-${tab.id}`, title: tab.label } }, iconNode(tab.icon), h("span", { text: tab.label }));
      const panel = h("section", { class: "dialog__panel", attrs: { role: "tabpanel", "aria-labelledby": `tab-${tab.id}` } });
      panel.hidden = true;
      btn.addEventListener("click", () => select(tab.id));
      nav.append(btn);
      holder.append(panel);
      panels.set(tab.id, { tab: btn, panel, rendered: false });
    }
    nav.addEventListener("keydown", (e) => {
      const list = tabs.filter((tb) => !panels.get(tb.id)?.tab.hidden).map((tb) => tb.id);
      const i = list.indexOf(active);
      const to = { ArrowDown: i + 1, ArrowUp: i - 1, Home: 0, End: -1 }[e.key];
      const next = to === undefined ? undefined : list.at(to % list.length);
      if (next) {
        e.preventDefault();
        select(next);
        panels.get(next)?.tab.focus();
      }
    });
    p.body.append(holder);
    const done = button(t("Done"), "primary");
    done.addEventListener("click", () => inner?.close());
    const head = p.title.parentElement as HTMLElement;
    head.prepend(iconNode("settings"));
    p.dialog.append(h("footer", { class: "dialog__foot" }, done));
    wired = wireRail(p.dialog, head, nav);
    return p;
  };

  const select = (id: string) => {
    const def = tabs.find((tb) => tb.id === id && (tb.visible?.() ?? true)) ?? tabs.find((tb) => tb.visible?.() ?? true);
    if (!def) return;
    for (const [tid, x] of panels) {
      const on = tid === def.id;
      setAttr(x.tab, "aria-selected", on ? "true" : "false");
      setAttr(x.tab, "tabindex", on ? "0" : "-1");
      x.panel.hidden = !on;
      if (on) wired?.mark(x.tab);
    }
    const entry = panels.get(def.id);
    if (entry && !entry.rendered) {
      entry.rendered = true;
      const refresh = def.render(entry.panel);
      if (refresh) entry.refresh = refresh;
    } else {
      entry?.refresh?.();
    }
    active = def.id;
  };

  let inner: DialogHandle | null = null;
  const ensure = (): DialogHandle => {
    if (inner) return inner;
    parts = build();
    inner = controller(
      parts,
      (tab) => {
        for (const tb of tabs) {
          const x = panels.get(tb.id);
          if (x) x.tab.hidden = !(tb.visible?.() ?? true);
        }
        select(tab || active || tabs[0]?.id || "");
      },
      onClose,
    );
    return inner;
  };
  return {
    open: (tab) => {
      const dlg = ensure();
      const fresh = !dlg.isOpen();
      dlg.open(tab);
      if (fresh) wired?.opened();
    },
    close: () => inner?.close(),
    isOpen: () => inner?.isOpen() ?? false,
    title: (text) => ensure().title(text),
    get body() {
      return ensure().body;
    },
  };
}

export function overlayDialog(engine: Engine, name: Exclude<Overlay, null>, label: string, tabs: Tab[]): DialogHandle {
  const { state } = engine;
  const dlg = tabbedDialog(label, tabs, () => {
    if (state.get("overlay") === name) state.set("overlay", null);
  });
  state.watch(
    "overlay",
    (v) => {
      if (v === name) dlg.open(state.get("overlayTab") || undefined);
      else if (dlg.isOpen()) dlg.close();
    },
    { immediate: true },
  );
  state.watch("overlayTab", (tab) => {
    if (state.get("overlay") === name && tab) dlg.open(tab);
  });
  return dlg;
}
