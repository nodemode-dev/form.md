import type { Engine } from "../../engine";
import { currentLang, t } from "../../engine/i18n";
import { simpleDialog } from "../../ui/dialog";
import { h, setText } from "../../ui/dom";
import { actions, button, status, toggle } from "../../ui/form";
import { type Amount, type Analysis, apiOf, type Job } from "./api";
import { langName } from "./labels";
import { saveCSV } from "./shared";

const BANDS = ["repeat", "context", "100", "95", "85", "75", "new"] as const;

function bandName(id: (typeof BANDS)[number]): string {
  switch (id) {
    case "repeat":
      return t("Repeated");
    case "context":
      return t("Same text and neighbours in the memory");
    case "100":
      return t("Same text in the memory");
    case "95":
      return t("Similar, {range}", { range: "95–99%" });
    case "85":
      return t("Similar, {range}", { range: "85–94%" });
    case "75":
      return t("Similar, {range}", { range: "75–84%" });
  }
  return t("New");
}

const NONE: Amount = { segments: 0, words: 0, characters: 0 };
const PARTS = ["segments", "words", "characters"] as const;

export function openAnalysis(engine: Engine, job: Job, lang: string): void {
  const number = new Intl.NumberFormat(currentLang());
  simpleDialog(
    t("Word count"),
    (body, close) => {
      const row = (label: string, head = false) => h("tr", {}, h("th", { attrs: { scope: head ? "col" : "row" }, text: label }), ...PARTS.map(() => h(head ? "th" : "td", head ? { attrs: { scope: "col" } } : {})));
      const top = row("", true);
      const names = [t("Segments"), t("Words"), t("Characters")];
      names.forEach((name, i) => setText(top.children[i + 1] as HTMLElement, name));
      const rows = BANDS.map((id) => row(bandName(id)));
      const total = row(t("Total"));
      const table = h("table", { class: "tr-count" }, h("thead", {}, top), h("tbody", {}, ...rows), h("tfoot", {}, total));
      const left = toggle(t("Only what is left to translate"), false);
      const st = status();
      const csv = button(t("Export CSV"), "default", "download");
      const done = button(t("Close"), "primary");
      csv.disabled = true;
      let got: Analysis | null = null;
      let seq = 0;
      const put = (el: Element, a: Amount) => PARTS.forEach((k, i) => setText(el.children[i + 1] as HTMLElement, number.format(a[k])));
      const load = () => {
        const mine = ++seq;
        st.clear();
        apiOf(engine).analysis(job.id, lang, left.input.checked).then(
          (a) => {
            if (mine !== seq) return;
            got = a;
            rows.forEach((el, i) => put(el, a.bands[BANDS[i] as string] ?? NONE));
            put(total, a.total);
            csv.disabled = false;
          },
          (e: unknown) => {
            if (mine === seq) st.error(e);
          },
        );
      };
      left.input.addEventListener("change", load);
      csv.addEventListener("click", () => {
        if (!got) return;
        const lines: (string | number)[][] = [["", "", ...names]];
        for (const p of [...got.pages.map((x) => ({ name: x.title || t("Untitled"), ...x })), ...(got.pages.length > 1 ? [{ name: t("Total"), ...got }] : [])]) {
          for (const id of BANDS) lines.push([p.name, bandName(id), ...PARTS.map((k) => (p.bands[id] ?? NONE)[k])]);
          lines.push([p.name, t("Total"), ...PARTS.map((k) => p.total[k])]);
        }
        saveCSV(lines, `${job.title || "translation"}.${lang}.csv`);
      });
      done.addEventListener("click", close);
      body.append(h("div", { class: "form-grid" }, h("p", { class: "section__lead", text: t("{source} to {target}", { source: langName(job.src), target: langName(lang) }) }), table, left.el, h("p", { class: "tr-side__none", text: t("Similar text counts from the memory and from earlier in this job.") }), st.el, actions(csv, done)));
      load();
      return done;
    },
    undefined,
    "md",
  );
}
