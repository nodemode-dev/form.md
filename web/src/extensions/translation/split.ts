import type { Engine } from "../../engine";
import { t } from "../../engine/i18n";
import { simpleDialog } from "../../ui/dialog";
import { h, setText } from "../../ui/dom";
import { actions, busy, button, iconButton, input, status, toggle } from "../../ui/form";
import { reconcile } from "../../ui/list";
import { apiOf, type Job, type Target } from "./api";
import { langName } from "./labels";
import { adder, nameOf, peopleOf } from "./people";
import { dayOf, endOfDay, numbers } from "./shared";

interface Line {
  key: number;
  user: string;
  weight: number;
  due: string;
}

export async function openSplit(engine: Engine, job: Job, target: Target, done: (j: Job) => void): Promise<void> {
  const api = apiOf(engine);
  const people = await peopleOf(engine, job.workspace_id);
  const total = target.progress.words;
  let key = 0;
  const day = target.due_at ? dayOf(target.due_at) : "";
  let lines: Line[] = target.parts.map((x) => ({ key: ++key, user: x.user_id, weight: total ? Math.max(1, Math.round((x.words / total) * 100)) : 1, due: x.due_at ? dayOf(x.due_at) : "" }));
  if (!lines.length && target.assignee) lines = [{ key: ++key, user: target.assignee, weight: 50, due: day }];

  simpleDialog(
    t("Split between translators"),
    (body, close) => {
      const lead = h("p", { class: "section__lead", text: t("{language}: {words} words. Each person gets a run of paragraphs, sized by the share you set, and only they, the reviewer and whoever runs the translation can change it.", { language: langName(target.lang), words: numbers(total) }) });
      const list = h("div", { class: "rows tr-split" });
      const st = status();
      const go = button(t("Split"), "primary", undefined, "submit");
      const join = button(t("Join the parts again"), "ghost");
      const cancel = button(t("Cancel"), "ghost");
      cancel.addEventListener("click", close);
      join.style.visibility = target.parts.length ? "visible" : "hidden";
      const pages = toggle(t("Keep each page with one person"), false);
      pages.el.hidden = target.pages.length < 2;
      const add = adder(people, (user) => {
        lines.push({ key: ++key, user, weight: lines.length ? Math.round(lines.reduce((n, x) => n + x.weight, 0) / lines.length) : 50, due: day });
        paint();
      });

      const paint = () => {
        const sum = lines.reduce((n, x) => n + x.weight, 0) || 1;
        reconcile(
          list,
          lines,
          (x) => String(x.key),
          (x) => {
            const share = input({ type: "number", value: String(x.weight) });
            share.min = "1";
            share.max = "1000";
            share.setAttribute("aria-label", t("Share of the words"));
            share.addEventListener("input", () => {
              x.weight = Math.max(1, Number(share.value) || 1);
              paint();
            });
            const due = input({ type: "date", value: x.due });
            due.setAttribute("aria-label", t("Due"));
            due.addEventListener("change", () => (x.due = due.value));
            const drop = iconButton("close", t("Remove"));
            drop.addEventListener("click", () => {
              lines = lines.filter((y) => y !== x);
              paint();
            });
            return h("div", { class: "row tr-split__row" }, h("div", { class: "row__main" }, h("span", { class: "row__title", text: nameOf(people.get(x.user)) }), h("span", { class: "row__meta" })), share, due, drop);
          },
          (row, x) => setText(row.firstElementChild?.children[1] as HTMLElement, t("About {words} words", { words: numbers(Math.round((total * x.weight) / sum)) })),
        );
        go.disabled = lines.length < 2;
      };
      const send = (parts: Line[]) =>
        void busy(parts.length ? go : join, () => api.split(job.id, target.lang, { people: parts.map((x) => ({ user_id: x.user, weight: x.weight, due_at: x.due ? endOfDay(x.due) : 0 })), whole_pages: pages.input.checked })).then((j) => {
          done(j);
          close();
        }, st.error);
      join.addEventListener("click", () => send([]));
      const form = h("form", { class: "form-grid", attrs: { novalidate: "" } }, lead, list, add, pages.el, h("p", { class: "section__lead", text: target.parts.length ? t("Splitting again hands the paragraphs out anew. Nothing that is translated gets lost.") : t("Someone can have more than one part.") }), st.el, h("div", { class: "tr-split__acts" }, join, actions(cancel, go)));
      form.addEventListener("submit", (e) => {
        e.preventDefault();
        st.clear();
        send(lines);
      });
      body.append(form);
      paint();
      return add;
    },
    undefined,
    "md",
  );
}
