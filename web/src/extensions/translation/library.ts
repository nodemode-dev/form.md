import type { Engine } from "../../engine";
import { plural, t } from "../../engine/i18n";
import { confirmDialog } from "../../ui/dialog";
import { h, setAttr, setText } from "../../ui/dom";
import { button, iconButton, input } from "../../ui/form";
import { iconNode } from "../../ui/icons";
import { reconcile } from "../../ui/list";
import { menuButton } from "../../ui/menu";
import { apiOf, type Suggestion, type Term } from "./api";
import { langName, languageSelect, percent } from "./labels";
import { importFile, saveFile, saveTermsCSV } from "./shared";
import { openTermDialog } from "./terms";

export interface Panel {
  el: HTMLElement;
  show(): void;
}

const PAGE = 200;

export function memoryPanel(engine: Engine): Panel {
  const api = apiOf(engine);
  const ws = () => engine.state.get("workspaceId");
  const count = h("p", { class: "lib-count" });
  const text = input({ placeholder: t("Type a sentence to look it up"), autocomplete: "off" });
  text.type = "search";
  text.setAttribute("aria-label", t("Type a sentence to look it up"));
  const src = languageSelect("en");
  const tgt = languageSelect("de");
  src.setAttribute("aria-label", t("Source language"));
  tgt.setAttribute("aria-label", t("Translation language"));
  const files = button(t("Import"), "default", "upload");
  const out = button(t("Export"), "default", "download");
  const list = h("div", { class: "rows tr-found" });
  const none = h("p", { class: "lib-empty" });
  const lead = h("p", { class: "section__lead", text: t("The memory keeps every approved translation of this workspace and offers it again when the same or nearly the same text comes up.") });
  const el = h("div", { class: "tr-panel" }, lead, h("div", { class: "lib-toolbar" }, h("span", { class: "search-field lib-search-field" }, iconNode("search"), text), src, tgt, files, out), count, list, none);
  let seq = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;

  const paint = (found: (Suggestion & { id?: string })[]) => {
    reconcile(
      list,
      found,
      (m) => m.id ?? `${m.source}:${m.target}`,
      (m) => {
        const del = iconButton("trash", t("Forget this pair"));
        del.addEventListener("click", () => {
          if (!m.id) return;
          void confirmDialog({ title: t("Forget this pair?"), body: `${m.source}\n${m.target}`, confirm: t("Forget"), variant: "danger" }).then((ok) => {
            if (ok && m.id) api.forget(ws(), m.id).then(() => show(), engine.reportError);
          });
        });
        return h("div", { class: "row" }, h("span", { class: "badge" }), h("div", { class: "row__main" }, h("span", { class: "tr-found__src" }), h("span", { class: "tr-found__tgt" })), del);
      },
      (row, m) => {
        setText(row.children[0] as HTMLElement, `${percent(m.score)}%`);
        const main = row.children[1] as HTMLElement;
        setText(main.children[0] as HTMLElement, m.source);
        setText(main.children[1] as HTMLElement, m.target);
        (row.children[2] as HTMLElement).hidden = !m.id || !engine.canWrite();
      },
    );
    none.hidden = !text.value.trim() || found.length > 0;
    setText(none, t("Nothing in the memory is close enough."));
  };
  const look = async () => {
    const mine = ++seq;
    const q = text.value.trim();
    if (!q) return paint([]);
    try {
      const r = await api.lookup(ws(), q, src.value, tgt.value);
      if (mine === seq) paint(r);
    } catch (e) {
      if (mine === seq) engine.reportError(e);
    }
  };
  const show = () => {
    files.hidden = !engine.canWrite();
    void api.memory(ws()).then((r) => setText(count, plural(r.count, "{count} translation in the memory", "{count} translations in the memory")), engine.reportError);
    void look();
  };
  text.addEventListener("input", () => {
    clearTimeout(timer);
    timer = setTimeout(() => void look(), 180);
  });
  for (const s of [src, tgt]) s.addEventListener("change", () => void look());
  files.addEventListener("click", () => importFile(engine, ws(), "tmx", show));
  out.addEventListener("click", () => void saveFile(api.fileUrl(ws(), "tmx"), "memory.tmx").catch(engine.reportError));
  files.title = out.title = "TMX";
  return { el, show };
}

export function termsPanel(engine: Engine): Panel {
  const api = apiOf(engine);
  const ws = () => engine.state.get("workspaceId");
  const text = input({ placeholder: t("Find a term"), autocomplete: "off" });
  text.type = "search";
  text.setAttribute("aria-label", t("Find a term"));
  const src = languageSelect("", t("From any language"));
  const tgt = languageSelect("", t("Into any language"));
  src.value = tgt.value = "";
  src.setAttribute("aria-label", t("Source language"));
  tgt.setAttribute("aria-label", t("Translation language"));
  const add = button(t("Add a term"), "primary", "plus");
  const files = button(t("Import"), "default", "upload");
  const out = button(t("Export"), "default", "download");
  files.setAttribute("aria-haspopup", "menu");
  out.setAttribute("aria-haspopup", "menu");
  const list = h("div", { class: "lib-list", attrs: { role: "list" } });
  const head = h("div", { class: "lib-row lib-row--head tr-termline", attrs: { "aria-hidden": "true" } }, h("span", { text: t("Term") }), h("span", { text: t("Translation") }), h("span", { text: t("Languages") }), h("span", { text: t("Use") }), h("span"));
  const more = button(t("Show more"), "ghost");
  const none = h("p", { class: "lib-empty" });
  const el = h("div", { class: "tr-panel" }, h("p", { class: "section__lead", text: t("Terms say how a word is to be translated in this workspace. The editor marks them, and the checks watch for them.") }), h("div", { class: "lib-toolbar" }, h("span", { class: "search-field lib-search-field" }, iconNode("search"), text), src, tgt, add, files, out), h("div", {}, head, list, none, more));
  let items: Term[] = [];
  let seq = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;
  const useLabel = (s: Term["status"]) => ({ preferred: t("Use this translation"), allowed: t("May be used"), forbidden: t("Not to be used") })[s];

  const paint = (full: boolean) => {
    const w = engine.canWrite();
    reconcile(
      list,
      items,
      (x) => x.id,
      (x) => {
        const del = iconButton("trash", t("Delete"));
        const row = h("div", { class: "lib-row tr-termline", attrs: { role: "listitem", tabindex: "0" } }, h("span"), h("span"), h("span"), h("span"), del);
        del.addEventListener("click", (e) => {
          e.stopPropagation();
          const cur = items.find((y) => y.id === x.id) ?? x;
          void confirmDialog({ title: t("Delete this term?"), body: `${cur.source}: ${cur.target}`, confirm: t("Delete"), variant: "danger" }).then((ok) => {
            if (ok) api.removeTerm(ws(), x.id).then(() => load(false), engine.reportError);
          });
        });
        const edit = () => engine.canWrite() && openTermDialog(engine, ws(), items.find((y) => y.id === x.id) ?? x, () => void load(false));
        row.addEventListener("click", edit);
        row.addEventListener("keydown", (e) => e.key === "Enter" && e.target === row && edit());
        return row;
      },
      (row, x) => {
        const [a, b, c, d, del] = Array.from(row.children) as [HTMLElement, HTMLElement, HTMLElement, HTMLElement, HTMLElement];
        setText(a, x.source);
        setText(b, x.target);
        setText(c, `${langName(x.src)} > ${langName(x.tgt)}`);
        setText(d, useLabel(x.status));
        setAttr(d, "data-status", x.status);
        setAttr(row, "title", x.note || x.definition || null);
        del.hidden = !w;
      },
    );
    none.hidden = items.length > 0;
    head.hidden = items.length === 0;
    more.hidden = !full;
    setText(none, text.value.trim() || src.value || tgt.value ? t("No term matches that.") : t("There are no terms yet."));
  };
  const load = async (next: boolean) => {
    const mine = ++seq;
    try {
      const r = await api.terms(ws(), { search: text.value.trim(), src: src.value, tgt: tgt.value, limit: PAGE, offset: next ? items.length : 0 });
      if (mine !== seq) return;
      items = next ? [...items, ...r] : r;
      paint(r.length === PAGE);
    } catch (e) {
      if (mine === seq) engine.reportError(e);
    }
  };
  const show = () => {
    add.hidden = files.hidden = !engine.canWrite();
    void load(false);
  };
  text.addEventListener("input", () => {
    clearTimeout(timer);
    timer = setTimeout(() => void load(false), 180);
  });
  for (const s of [src, tgt]) s.addEventListener("change", () => void load(false));
  more.addEventListener("click", () => void load(true));
  add.addEventListener("click", () => openTermDialog(engine, ws(), { src: src.value, tgt: tgt.value }, () => void load(false)));
  const kinds = (go: (kind: "tbx" | "terms.csv") => void) => () => [
    { label: "TBX", run: () => go("tbx") },
    { label: "CSV", run: () => go("terms.csv") },
  ];
  menuButton(files, kinds((k) => importFile(engine, ws(), k, () => void load(false))), { align: "end", label: t("Import") });
  menuButton(out, kinds((k) => void (k === "tbx" ? saveFile(api.fileUrl(ws(), k), "terms.tbx") : saveTermsCSV(engine, ws(), { src: src.value, tgt: tgt.value })).catch(engine.reportError)), { align: "end", label: t("Export") });
  return { el, show };
}
