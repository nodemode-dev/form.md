import type { Engine, Member } from "../../engine";
import { formatDate } from "../../engine/format";
import { t } from "../../engine/i18n";
import { h, setAttr, setText } from "../../ui/dom";
import { button } from "../../ui/form";
import { iconNode } from "../../ui/icons";
import { reconcile } from "../../ui/list";
import type { Part, Target } from "./api";
import { nameOf } from "./people";
import { numbers } from "./shared";

export interface PartsBar {
  el: HTMLElement;
  paint(target: Target | null, people: Map<string, Member>, chosen: string): void;
}

export function mountParts(engine: Engine, pick: (id: string) => void, set: (part: Part, state: Part["state"]) => void): PartsBar {
  const list = h("div", { class: "tr-parts__list", attrs: { role: "group", "aria-label": t("Parts") } });
  const hand = button("", "primary");
  hand.classList.add("btn--sm");
  const el = h("div", { class: "tr-parts" }, list, hand);
  el.hidden = true;
  let mine: Part | undefined;
  hand.addEventListener("click", () => mine && set(mine, mine.state === "done" ? "open" : "done"));

  return {
    el,
    paint(target, people, chosen) {
      const parts = target?.parts ?? [];
      const me = engine.state.get("me")?.user.id ?? "";
      el.hidden = parts.length === 0;
      if (!parts.length) return;
      const own = parts.filter((x) => x.user_id === me);
      mine = own.find((x) => x.id === chosen) ?? own.find((x) => x.state === "open") ?? own[0];
      hand.hidden = !mine || target?.state === "approved";
      hand.className = mine?.state === "done" ? "btn btn--sm" : "btn btn--primary btn--sm";
      hand.disabled = !!mine && mine.state === "open" && mine.left > 0;
      setText(hand.querySelector("span") as HTMLElement, mine?.state === "done" ? t("Take my part back") : t("Hand in my part"));
      setAttr(hand, "title", mine && mine.state === "open" && mine.left > 0 ? t("{count} segments of your part are not translated yet", { count: mine.left }) : null);
      reconcile(
        list,
        parts,
        (x) => x.id,
        (x) => {
          const b = h("button", { class: "tr-part", attrs: { type: "button" } }, h("span", { class: "tr-part__mark" }, iconNode("check")), h("span", { class: "tr-part__name" }), h("span", { class: "tr-part__facts" }), h("span", { class: "tr-due" }));
          b.addEventListener("click", () => pick(x.id));
          return b;
        },
        (b, x) => {
          const [mark, name, facts, due] = Array.from(b.children) as [HTMLElement, HTMLElement, HTMLElement, HTMLElement];
          mark.style.visibility = x.state === "done" ? "visible" : "hidden";
          setAttr(b, "aria-pressed", x.id === chosen ? "true" : "false");
          setText(name, x.user_id === me ? t("My part") : nameOf(people.get(x.user_id)));
          setText(facts, `${x.words ? Math.floor((x.done_words / x.words) * 100) : 100}% · ${t("{count} words", { count: numbers(x.words) })}`);
          setText(due, x.due_at ? formatDate(x.due_at) : "");
          setAttr(due, "data-late", x.due_at && x.due_at < Date.now() && x.state !== "done" ? "true" : null);
        },
      );
    },
  };
}
