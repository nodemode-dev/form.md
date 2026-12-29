import type { Engine, Member } from "../../engine";
import { t } from "../../engine/i18n";
import { h } from "../../ui/dom";
import { select } from "../../ui/form";
import { reconcile } from "../../ui/list";

export const nameOf = (m: Member | undefined): string => m?.name || m?.email || t("Someone who left");

export function peopleOf(engine: Engine, ws: string): Promise<Map<string, Member>> {
  return engine.collections.people(ws).then((r) => new Map(r.map((m) => [m.user_id, m])));
}

export function adder(people: Map<string, Member>, add: (id: string) => void): HTMLSelectElement {
  const el = select<string>([["", t("Add a person")], ...[...people.values()].filter((m) => !m.disabled).map((m) => [m.user_id, nameOf(m)] as [string, string])], "");
  el.setAttribute("aria-label", t("Add a person"));
  el.addEventListener("change", () => {
    if (el.value) add(el.value);
    el.value = "";
  });
  return el;
}

export function chipsOf(host: HTMLElement, people: Map<string, Member>, list: string[], drop: (id: string) => void): void {
  reconcile(
    host,
    list,
    (x) => x,
    (x) => {
      const b = h("button", { class: "act__chip", attrs: { type: "button", "aria-label": t("Remove {name}", { name: nameOf(people.get(x)) }) } }, h("span", { text: nameOf(people.get(x)) }));
      b.addEventListener("click", () => drop(x));
      return b;
    },
    () => undefined,
  );
}
