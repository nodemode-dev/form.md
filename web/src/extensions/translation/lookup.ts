import type { Engine } from "../../engine";
import { ApiError } from "../../engine/api";
import { formatRelative } from "../../engine/format";
import { t } from "../../engine/i18n";
import { simpleDialog } from "../../ui/dialog";
import { h, setText } from "../../ui/dom";
import { button, input } from "../../ui/form";
import { apiOf, type PhraseHit, placeTerms } from "./api";
import { direction } from "./labels";

interface CiteStatus {
  available: boolean;
  running: boolean;
  paired: boolean;
  refused?: boolean;
  files?: boolean;
}

interface Passage {
  item_id: string;
  attachment_id: string;
  page: number;
  paragraph: number;
  snippet: string;
  title: string;
  creators: string;
  year: number | string | null;
}

export interface Lookup {
  el: HTMLElement;
  find(words: string): void;
  reset(): void;
}

export function mountLookup(engine: Engine, at: () => { ws: string; src: string; tgt: string } | null, insert: (text: string) => void, editable: () => boolean): Lookup {
  const { get } = engine.api.http;
  const field = input({ type: "search", autocomplete: "off", maxlength: 200 });
  field.classList.add("input--sm");
  field.placeholder = t("Words to look up");
  field.setAttribute("aria-label", t("Words to look up"));
  const earlier = h("div", { class: "tr-hints" });
  const earlierNote = h("p", { class: "tr-side__none", attrs: { role: "status" } });
  const pdfTitle = h("h3", { class: "tr-side__title", text: t("In your PDFs") });
  const pdfs = h("div", { class: "tr-hints" });
  const pdfNote = h("p", { class: "tr-side__none", attrs: { role: "status" } });
  const connect = button(t("Connect"), "ghost");
  connect.classList.add("btn--sm");
  const pdfBox = h("div", { class: "tr-look__pdfs" }, pdfTitle, pdfs, pdfNote, connect);
  earlierNote.hidden = pdfBox.hidden = connect.hidden = true;
  const el = h("section", { class: "tr-side__sec tr-look" }, h("h2", { class: "tr-side__title", text: t("Look up") }), field, earlier, earlierNote, pdfBox);
  let seq = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;

  const marked = (text: string, from: number, to: number) => [text.slice(0, from), h("mark", { class: "tr-look__hit", text: text.slice(from, to) }), text.slice(to)];

  const paintEarlier = (list: PhraseHit[], src: string, tgt: string) => {
    earlier.replaceChildren(
      ...list.map((m) => {
        const [place] = placeTerms(m.source, [{ ...m, id: "", src, tgt, status: "allowed", note: "", definition: "" }]);
        const use = button(t("Insert"), "ghost");
        use.classList.add("btn--sm");
        use.hidden = !editable();
        use.addEventListener("mousedown", (e) => e.preventDefault());
        use.addEventListener("click", () => insert(m.target));
        const from = h("span", { class: "tr-hint__src", attrs: { lang: src, dir: direction(src) } });
        from.append(...marked(m.source, place?.start ?? 0, place?.end ?? 0));
        const who = [m.meta?.who, m.meta?.when ? formatRelative(new Date(m.meta.when).getTime()) : ""].filter(Boolean).join(", ");
        return h("div", { class: "tr-hint tr-look__row" }, from, h("span", { class: "tr-hint__text", attrs: { lang: tgt, dir: direction(tgt) }, text: m.target }), h("span", { class: "tr-hint__top" }, h("span", { class: "tr-hint__who", text: who }), h("span"), use));
      }),
    );
    earlierNote.hidden = list.length > 0;
    setText(earlierNote, t("No earlier translation holds these words."));
  };

  const read = async (p: Passage) => {
    const from = Math.max(0, p.paragraph - 2);
    const r = await get<{ paragraphs: { n: number; page: number; text: string }[] | null }>(`/api/cite/items/${encodeURIComponent(p.item_id)}/text?from=${from}&attachment=${encodeURIComponent(p.attachment_id)}`);
    simpleDialog(
      p.title || t("Untitled"),
      (body) => {
        const list = h("div", { class: "tr-look__text" });
        let page = 0;
        for (const x of r.paragraphs ?? []) {
          if (x.page !== page) list.append(h("p", { class: "tr-side__title", text: t("Page {number}", { number: x.page }) }));
          page = x.page;
          list.append(h("p", { attrs: x.n === p.paragraph ? { "data-hit": "true" } : {}, text: x.text }));
        }
        body.append(list);
      },
      undefined,
      "md",
    );
  };

  const paintPassages = (list: Passage[], waiting: number) => {
    pdfs.replaceChildren(
      ...list.map((p) => {
        const text = h("span", { class: "tr-hint__text" });
        for (const [i, part] of p.snippet.split(/\[([^\]]*)\]/).entries()) text.append(i % 2 ? h("mark", { class: "tr-look__hit", text: part }) : part);
        const row = h("button", { class: "tr-hint", attrs: { type: "button" } }, text, h("span", { class: "tr-hint__src", text: [p.title || t("Untitled"), p.creators, p.year, t("Page {number}", { number: p.page })].filter(Boolean).join(" · ") }));
        row.addEventListener("click", () => void read(p).catch(engine.reportError));
        return row;
      }),
    );
    connect.hidden = true;
    pdfNote.hidden = list.length > 0 && !waiting;
    setText(pdfNote, waiting ? t("PDFs still being read: {count}", { count: waiting }) : t("No PDF in your FormCite library holds these words."));
  };

  const offer = (text: string, link: boolean) => {
    pdfs.replaceChildren();
    pdfNote.hidden = false;
    setText(pdfNote, text);
    connect.hidden = !link;
  };

  const inFiles = async (words: string, mine: number, first: Promise<void>) => {
    const s = await get<CiteStatus>("/api/cite/status");
    await first;
    if (mine !== seq) return;
    if (!s.available || (!s.running && !s.paired)) {
      pdfBox.hidden = true;
      return;
    }
    if (!s.running) offer(t("FormCite is not running on this computer. Open FormCite, then try again."), false);
    else if (!s.paired) offer(t("Connect FormCite to look in your PDFs."), true);
    else if (s.refused) offer(t("FormCite no longer accepts this connection. Connect again."), true);
    else if (!s.files) offer(t("Update FormCite to look in your PDFs."), false);
    else {
      const r = await get<{ passages: Passage[]; files: { waiting: number } }>(`/api/cite/passages?q=${encodeURIComponent(words)}`);
      await first;
      if (mine !== seq) return;
      paintPassages(r.passages, r.files.waiting);
    }
    pdfBox.hidden = false;
  };

  const run = () => {
    clearTimeout(timer);
    const mine = ++seq;
    const words = field.value.trim();
    const where = at();
    if (!words || !where) {
      clear();
      return;
    }
    const failed = (e: unknown) => {
      if (mine === seq && !(e instanceof ApiError && e.code === "bad_file")) engine.reportError(e);
    };
    const first = apiOf(engine).phrase(where.ws, words, where.src, where.tgt).then((list) => {
      if (mine === seq) paintEarlier(list, where.src, where.tgt);
    }, failed);
    inFiles(words, mine, first).catch(failed);
  };

  const clear = () => {
    earlier.replaceChildren();
    pdfs.replaceChildren();
    earlierNote.hidden = pdfBox.hidden = true;
  };

  field.addEventListener("input", () => {
    clearTimeout(timer);
    timer = setTimeout(run, 250);
  });
  field.addEventListener("keydown", (e) => {
    if (e.key !== "Enter") return;
    e.preventDefault();
    run();
  });
  connect.addEventListener("click", () => {
    void import("../blocks/cite-panel").then((m) => m.connectDialog(engine, run), engine.reportError);
  });

  return {
    el,
    find(words) {
      if (words) field.value = words;
      field.focus();
      field.select();
      el.scrollIntoView({ block: "nearest" });
      if (field.value.trim()) run();
    },
    reset() {
      seq++;
      clearTimeout(timer);
      field.value = "";
      clear();
    },
  };
}
