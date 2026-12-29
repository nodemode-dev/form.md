import type { Engine } from "../../engine";
import { plural, t } from "../../engine/i18n";
import { simpleDialog } from "../../ui/dialog";
import { h, setText } from "../../ui/dom";
import { actions, busy, button, field, select, status } from "../../ui/form";
import { reconcile } from "../../ui/list";
import { apiOf, type Delivery, type Job } from "./api";
import { langName } from "./labels";
import { saveFile } from "./shared";

const FORMATS: readonly [string, string][] = [
  ["ftxt", "FormTxt (.ftxt)"],
  ["docx", "Word (.docx)"],
  ["dotx", "Word (.dotx)"],
  ["odt", "OpenDocument (.odt)"],
  ["rtf", "RTF (.rtf)"],
  ["html", "HTML (.html)"],
  ["md", "Markdown (.md)"],
  ["epub", "EPUB (.epub)"],
  ["txt", "TXT (.txt)"],
];
const LAST = "formmd.translate.format";

const extension = (name: string): string => name.slice(name.lastIndexOf(".") + 1).toLowerCase();

function lastFormat(): string {
  try {
    return localStorage.getItem(LAST) ?? "";
  } catch {
    return "";
  }
}

export function openDelivery(engine: Engine, job: Job, lang: string): void {
  const api = apiOf(engine);
  const own = job.file ? extension(job.file) : "";
  const only = job.targets.find((x) => x.lang === lang)?.pages ?? [];
  const pdf = !own && only.length === 1 && !/^(ar|fa|he|hi|ja|ko|th|ur|yi|zh)(-|$)/.test(lang) ? only[0]?.target_page : undefined;
  simpleDialog(
    t("Save the translated file"),
    (body, close) => {
      const options: [string, string][] = own ? [[own, t("{file}, same layout", { file: job.file ?? "" })], ...FORMATS.filter(([id]) => id !== own)] : [...FORMATS];
      if (pdf) options.push(["pdf", "PDF (.pdf)"]);
      const before = lastFormat();
      const pick = select<string>(options, own || (options.some(([id]) => id === before) ? before : "ftxt"));
      const facts = h("ul", { class: "tr-facts", attrs: { role: "list", "aria-live": "polite" } });
      const st = status();
      const go = button(t("Save"), "primary", "download");
      const cancel = button(t("Cancel"), "ghost");
      cancel.addEventListener("click", close);
      let got: Delivery | null = null;
      let seq = 0;
      const say = (d: Delivery | null) => {
        const lines: string[] = [];
        if (d) {
          lines.push(d.original ? t("Only the words change. Styles, pictures, tables and page setup stay as they are in your file.") : own ? t("This makes a new file with a plain layout. To keep the layout in another format, save {format} and open it in FormTxt or Word.", { format: `.${own}` }) : t("This makes a new file from the translated page."));
          if (d.open) lines.push(plural(d.open, "{count} segment is not translated yet and keeps the source text.", "{count} segments are not translated yet and keep the source text."));
          if (d.changed) lines.push(plural(d.changed, "In {count} paragraph some formatting or a marked item could not be placed exactly. Look at it before you send the file.", "In {count} paragraphs some formatting or a marked item could not be placed exactly. Look at them before you send the file."));
          if (d.extra) lines.push(plural(d.extra, "{count} paragraph was added to the source page later. It is not in your file, so it is left out.", "{count} paragraphs were added to the source page later. They are not in your file, so they are left out."));
          if (d.left_out.length) lines.push(t("Pictures, notes, databases or other items that are not text could not be carried over."));
        }
        reconcile(facts, lines, (x) => x, (x) => h("li", { text: x }), () => undefined);
      };
      const load = () => {
        const mine = ++seq;
        st.clear();
        got = null;
        go.disabled = pick.value !== "pdf";
        if (pick.value === "pdf") {
          say(null);
          return;
        }
        api.delivery(job.id, lang, pick.value).then(
          (d) => {
            if (mine !== seq) return;
            got = d;
            go.disabled = false;
            say(d);
          },
          (e: unknown) => {
            if (mine !== seq) return;
            say(null);
            st.error(e);
          },
        );
      };
      pick.addEventListener("change", load);
      go.addEventListener("click", () => {
        const work = () => (pick.value === "pdf" && pdf ? saveFile(`/api/pages/${encodeURIComponent(pdf)}/export?format=pdf`, `${job.title || "translation"} (${lang}).pdf`) : saveFile(api.deliveryUrl(job.id, lang, pick.value), got?.name ?? `translation.${pick.value}`));
        void busy(go, work).then(() => {
          try {
            if (!own) localStorage.setItem(LAST, pick.value);
          } catch {
            st.clear();
          }
          close();
        }, st.error);
      });
      const into = h("p", { class: "section__lead" });
      setText(into, langName(lang));
      body.append(h("div", { class: "form-grid" }, into, field(t("Save as"), pick), facts, st.el, actions(cancel, go)));
      load();
      return pick;
    },
    undefined,
    "md",
  );
}
