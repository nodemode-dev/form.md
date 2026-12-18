import type { Engine } from "../engine";

export function mountTabDrag(engine: Engine, tabbar: HTMLElement): void {
  const { state } = engine;
  let drag: { id: string; x: number; pointer: number; el: HTMLElement | null } | null = null;
  let dropped = false;
  tabbar.addEventListener("pointerdown", (e) => {
    if (e.button !== 0) return;
    const tab = (e.target as HTMLElement).closest<HTMLElement>(".tab");
    if (!tab?.dataset.id || (e.target as HTMLElement).closest('[data-action="close"]')) return;
    drag = { id: tab.dataset.id, x: e.clientX, pointer: e.pointerId, el: null };
  });
  tabbar.addEventListener("pointermove", (e) => {
    const d = drag;
    if (!d || e.pointerId !== d.pointer) return;
    if (!d.el) {
      if (Math.abs(e.clientX - d.x) < 6) return;
      d.el = tabbar.querySelector<HTMLElement>(`.tab[data-id="${CSS.escape(d.id)}"]`);
      if (!d.el) return;
      tabbar.setPointerCapture(e.pointerId);
      d.el.classList.add("is-dragging");
    }
    const list = state.get("tabs");
    const from = list.indexOf(d.id);
    for (const over of tabbar.querySelectorAll<HTMLElement>(".tab")) {
      const id = over.dataset.id ?? "";
      if (id === d.id) continue;
      const r = over.getBoundingClientRect();
      const mid = r.left + r.width / 2;
      const to = list.indexOf(id);
      if (to > from && e.clientX > mid && e.clientX < r.right) return engine.moveTab(d.id, list[to + 1] ?? "");
      if (to < from && e.clientX < mid && e.clientX >= r.left) return engine.moveTab(d.id, id);
    }
  });
  const end = (e: PointerEvent) => {
    const d = drag;
    if (!d || e.pointerId !== d.pointer) return;
    drag = null;
    if (!d.el) return;
    d.el.classList.remove("is-dragging");
    dropped = true;
    setTimeout(() => (dropped = false), 0);
  };
  tabbar.addEventListener("pointerup", end);
  tabbar.addEventListener("pointercancel", end);
  tabbar.addEventListener(
    "click",
    (e) => {
      if (dropped) e.stopPropagation();
    },
    true,
  );
  tabbar.addEventListener(
    "keydown",
    (e) => {
      const tab = (e.target as HTMLElement).closest<HTMLElement>(".tab");
      if (!tab || (e.key !== "ArrowRight" && e.key !== "ArrowLeft") || !e.shiftKey || !(engine.platform.mac ? e.metaKey : e.ctrlKey)) return;
      e.preventDefault();
      e.stopPropagation();
      const id = tab.dataset.id ?? "";
      const list = state.get("tabs");
      const at = list.indexOf(id);
      if (e.key === "ArrowLeft" && at > 0) engine.moveTab(id, list[at - 1] ?? "");
      else if (e.key === "ArrowRight" && at >= 0 && at < list.length - 1) engine.moveTab(id, list[at + 2] ?? "");
      tab.focus();
    },
    true,
  );
}
