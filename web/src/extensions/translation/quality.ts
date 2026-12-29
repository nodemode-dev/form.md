import type { Engine } from "../../engine";
import { ApiError } from "../../engine/api";
import { formatRelative } from "../../engine/format";
import { t } from "../../engine/i18n";
import { simpleDialog } from "../../ui/dialog";
import { h, setAttr, setText } from "../../ui/dom";
import { actions, busy, button, field, input, status } from "../../ui/form";
import { reconcile } from "../../ui/list";
import { apiOf, type Finding, type Job, type Segment } from "./api";
import { direction, findingText, originLabel, segLabel } from "./labels";
import { saveCSV } from "./shared";

export const openOnly = (list: Finding[]): Finding[] => list.filter((f) => !f.accepted);

export function needsProblemsFixed(e: unknown): number {
  return e instanceof ApiError && e.code === "has_problems" ? Number(e.data.left ?? 1) : 0;
}

export function problemRow(onAccept: (f: Finding) => void, onBack: (f: Finding) => void): { el: HTMLElement; paint(f: Finding, ok: boolean): void } {
  let cur: Finding | null = null;
  const text = h("span");
  const why = h("span", { class: "tr-problems__why" });
  const act = button("", "ghost");
  act.classList.add("btn--sm");
  act.addEventListener("mousedown", (e) => e.preventDefault());
  act.addEventListener("click", () => {
    if (cur) (cur.accepted ? onBack : onAccept)(cur);
  });
  const label = act.querySelector("span") as HTMLElement;
  const el = h("li", {}, text, why, act);
  return {
    el,
    paint(f, ok) {
      cur = f;
      setText(text, findingText(f));
      setAttr(el, "data-accepted", f.accepted ? "true" : null);
      setText(why, f.accepted ? [f.accepted.reason, f.accepted.by, formatRelative(f.accepted.at)].filter(Boolean).join(" · ") : "");
      why.hidden = !f.accepted;
      setText(label, f.accepted ? t("Take back") : t("Accept"));
      act.hidden = !ok || f.rule === "empty";
    },
  };
}

export function openAccept(f: Finding, save: (reason: string) => Promise<unknown>): void {
  simpleDialog(t("Accept this problem"), (body, close) => {
    const reason = input({ value: "" });
    reason.maxLength = 500;
    const st = status();
    const go = button(t("Accept"), "primary", undefined, "submit");
    const cancel = button(t("Cancel"), "ghost");
    cancel.addEventListener("click", close);
    go.disabled = true;
    reason.addEventListener("input", () => {
      go.disabled = !reason.value.trim();
    });
    const form = h("form", { class: "form-grid", attrs: { novalidate: "" } }, h("p", { class: "section__lead", text: findingText(f) }), field(t("Reason"), reason, t("The reason stays with this text. When the text changes, the problem is reported again.")), st.el, actions(cancel, go));
    form.addEventListener("submit", (e) => {
      e.preventDefault();
      if (!reason.value.trim()) return;
      void busy(go, () => save(reason.value.trim())).then(close, st.error);
    });
    body.append(form);
    return reason;
  });
}

export function openHistory(engine: Engine, job: Job, lang: string, seg: Segment, use: ((text: string) => void) | null): void {
  simpleDialog(
    t("Earlier versions"),
    (body, close) => {
      const list = h("div", { class: "tr-hints tr-past" });
      const st = status();
      const none = h("p", { class: "section__lead", text: t("There are no earlier versions of this translation.") });
      none.hidden = true;
      const source = h("p", { class: "tr-past__src", text: seg.source });
      source.lang = job.src;
      source.dir = direction(job.src);
      const done = button(t("Close"), "primary");
      done.addEventListener("click", close);
      body.append(h("div", { class: "form-grid" }, source, list, none, st.el, actions(done)));
      apiOf(engine).history(job.id, lang, seg.id).then((all) => {
        none.hidden = all.length > 0;
        reconcile(
          list,
          all.map((x, i) => ({ ...x, i })),
          (x) => String(x.i),
          (x) => {
            const text = h("span", { class: "tr-hint__text", text: x.target });
            text.lang = lang;
            text.dir = direction(lang);
            const el = h("button", { class: "tr-hint", attrs: { type: "button", title: use ? t("Use this text") : "" } }, h("span", { class: "tr-hint__who", text: [segLabel(x.state), originLabel(x.origin, 1), x.by, formatRelative(x.at)].filter(Boolean).join(" · ") }), text);
            el.disabled = !use;
            el.addEventListener("click", () => {
              close();
              use?.(x.target);
            });
            return el;
          },
          () => undefined,
        );
      }, st.error);
      return done;
    },
    undefined,
    "md",
  );
}

export function saveProblems(job: Job, lang: string, segs: Segment[], findings: ReadonlyMap<string, Finding[]>): void {
  const rows = [[t("Number"), t("Source"), t("Translation"), t("Problem"), t("Reason"), t("Accepted by")]];
  segs.forEach((s, i) => {
    for (const f of findings.get(s.id) ?? []) rows.push([String(i + 1), s.source, s.target, findingText(f), f.accepted?.reason ?? "", f.accepted?.by ?? ""]);
  });
  saveCSV(rows, `${job.title || "translation"}.${lang}.csv`);
}
