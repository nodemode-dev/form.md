import type { Engine } from "../../engine";
import { t } from "../../engine/i18n";
import { simpleDialog } from "../../ui/dialog";
import { h } from "../../ui/dom";
import { actions, busy, button, input, select, status } from "../../ui/form";
import { apiOf, type Term } from "./api";
import { languageSelect } from "./labels";
import { labelled } from "./shared";

export function openTermDialog(engine: Engine, ws: string, value: Partial<Term>, after: () => void): void {
  simpleDialog(value.id ? t("Change the term") : t("Add a term"), (body, close) => {
    const source = input({ value: value.source ?? "", autocomplete: "off", maxlength: 500 });
    const target = input({ value: value.target ?? "", autocomplete: "off", maxlength: 500 });
    const src = languageSelect(value.src || "en");
    const tgt = languageSelect(value.tgt || "de");
    const use = select<Term["status"]>([["preferred", t("Use this translation")], ["allowed", t("May be used")], ["forbidden", t("Not to be used")]], value.status ?? "preferred");
    const note = input({ value: value.note ?? "", autocomplete: "off", maxlength: 1000 });
    const st = status();
    const save = button(t("Save"), "primary", undefined, "submit");
    const cancel = button(t("Cancel"), "ghost");
    cancel.addEventListener("click", close);
    const form = h(
      "form",
      { class: "form-grid", attrs: { novalidate: "" } },
      h("div", { class: "form-row" }, labelled(t("Source language"), src), labelled(t("Translation language"), tgt)),
      labelled(t("Term"), source),
      labelled(t("Translation"), target),
      h("div", { class: "form-row" }, labelled(t("Use"), use), labelled(t("Note"), note)),
      st.el,
      actions(cancel, save),
    );
    form.addEventListener("submit", (e) => {
      e.preventDefault();
      st.clear();
      if (!source.value.trim() || !target.value.trim()) {
        st.say(t("Fill in the term and its translation."), "error");
        return;
      }
      const term = { ...value, source: source.value.trim(), target: target.value.trim(), src: src.value, tgt: tgt.value, status: use.value as Term["status"], note: note.value.trim() };
      void busy(save, () => apiOf(engine).saveTerm(ws, term)).then(() => {
        after();
        close();
      }, st.error);
    });
    body.append(form);
    return source.value ? target : source;
  });
}
