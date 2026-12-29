import type { Node as PMNode } from "prosemirror-model";
import { TextSelection } from "prosemirror-state";
import type { EditorView } from "prosemirror-view";
import type { Engine } from "../../engine";
import { ApiError } from "../../engine/api";
import { type BibEntry, newBlockId, readList, type RichRun, schema } from "../../engine/doc/schema";
import { currentLang, plural, t } from "../../engine/i18n";
import { type DialogHandle, simpleDialog } from "../../ui/dialog";
import { h, setText } from "../../ui/dom";
import { errorMessage } from "../../ui/errors";
import { actions, button, busy, field, iconButton, input, select, status } from "../../ui/form";
import { iconNode } from "../../ui/icons";
import { toast } from "../../ui/toast";
import { type CiteSource, sourceTitle } from "./cite-view";
import type { EditorCtx } from "./context";

interface CiteStatus {
  available: boolean;
  running: boolean;
  paired: boolean;
  refused?: boolean;
  pending: boolean;
  scope?: string;
  library?: string;
  formats: boolean;
}

interface Hit {
  id: string;
  type: string;
  title: string;
  creators: string;
  year: number | string | null;
  container_title: string;
}

interface Styles {
  common: string[];
  styles: string[];
  locales: string[];
  default: string;
}

interface Answer {
  style: string;
  locale: string;
  citations: { text: string; rich?: RichRun[] }[];
  entries: BibEntry[];
  sources: Record<string, Record<string, unknown>>;
  missing: { id: string; title: string }[];
}

interface Spot {
  pos: number;
  node: PMNode;
  items: CiteSource[];
}

const POLL_MS = 2000;
const NAMES: Record<string, string> = {
  apa: "APA",
  ieee: "IEEE",
  "modern-language-association": "MLA",
  "chicago-author-date": "Chicago, author-date",
  "chicago-notes": "Chicago, notes",
  "harvard-cite-them-right": "Harvard, Cite Them Right",
  "nlm-citation-sequence": "NLM, citation sequence",
  "american-medical-association": "AMA",
  nature: "Nature",
};

const LABELS = (): readonly (readonly [string, string])[] => [
  ["page", t("Page")],
  ["chapter", t("Chapter")],
  ["section", t("Section")],
  ["paragraph", t("Paragraph")],
  ["figure", t("Figure")],
  ["volume", t("Volume")],
  ["line", t("Line number")],
  ["verse", t("Verse")],
];

let lastStyle = "apa";
let lastLocale = "";
let known: Styles | null = null;

const api = (engine: Engine) => {
  const { get, post, del } = engine.api.http;
  return {
    status: () => get<CiteStatus>("/api/cite/status"),
    pair: () => post<{ status: string }>("/api/cite/pair"),
    collect: () => post<{ status: string }>("/api/cite/pair/collect"),
    forget: () => del("/api/cite/pair"),
    search: (q: string) => get<{ items: Hit[]; total: number }>(`/api/cite/search?q=${encodeURIComponent(q)}`),
    styles: () => get<Styles>("/api/cite/styles"),
    document: (citations: CiteSource[][], style: string, locale: string) => post<Answer>("/api/cite/document", { citations, style, locale }),
    keep: (items: Record<string, unknown>[]) => post<{ added: number }>("/api/cite/library", { items }),
  };
};

function say(e: unknown): string {
  if (e instanceof ApiError) {
    const own: Record<string, () => string> = {
      cite_elsewhere: () => t("FormCite answers only on the computer it runs on, and this form.md server runs on another one. Sources can be added from the form.md app on the computer with FormCite."),
      cite_not_running: () => t("FormCite is not running on this computer. Open FormCite, then try again."),
      cite_not_paired: () => t("Connect form.md to FormCite to search your library and format citations."),
      cite_refused: () => t("FormCite no longer accepts this connection. Connect again."),
      cite_read_only: () => t("FormCite lets form.md read your library, not add to it. Disconnect, then connect again and approve adding."),
    };
    if (own[e.code]) return own[e.code]!();
    if (e.code === "cite_failed") return e.message;
  }
  return errorMessage(e);
}

function spots(doc: PMNode): Spot[] {
  const out: Spot[] = [];
  doc.descendants((node, pos) => {
    if (node.type.name !== "citation") return;
    const items = readList<CiteSource>(node.attrs.items).filter((s) => typeof s.id === "string" && s.id);
    if (items.length) out.push({ pos, node, items });
  });
  return out;
}

function lists(doc: PMNode): { pos: number; node: PMNode }[] {
  const out: { pos: number; node: PMNode }[] = [];
  doc.descendants((node, pos) => {
    if (node.type.name === "bibliography") out.push({ pos, node });
  });
  return out;
}

function pageStyle(doc: PMNode): { style: string; locale: string } {
  for (const n of [...lists(doc), ...spots(doc)]) if (n.node.attrs.style) return { style: String(n.node.attrs.style), locale: String(n.node.attrs.locale) };
  return { style: lastStyle, locale: lastLocale };
}

const signature = (list: Spot[]) => list.map((s) => String(s.node.attrs.items)).join("\n");

interface Change {
  at?: number | undefined;
  items?: CiteSource[] | undefined;
  place?: ((node: PMNode) => void) | undefined;
}

class Gone extends Error {}
class Unknown extends Error {
  constructor(readonly missing: { id: string; title: string }[]) {
    super("missing");
  }
}

async function format(ctx: EditorCtx, view: EditorView, style: string, locale: string, change: Change, alone = false): Promise<void> {
  const page = ctx.pageId();
  const call = api(ctx.engine);
  const check = () => {
    if (view.isDestroyed || ctx.pageId() !== page || !ctx.writable()) throw new Gone();
  };
  check();
  const target = change.at === undefined ? null : view.state.doc.nodeAt(change.at);
  let place = target ? spots(view.state.doc).findIndex((s) => s.pos === change.at) : -1;
  for (let round = 0; round < 6; round++) {
    const asked = spots(view.state.doc);
    const before = signature(asked);
    if (change.items && !target) place = asked.filter((s) => s.pos < view.state.selection.to).length;
    const groups = asked.map((s) => s.items);
    if (change.items) groups.splice(place, target ? 1 : 0, change.items);
    if (alone && change.items) groups.splice(0, groups.length, change.items);
    const got = groups.length ? await call.document(groups, style, locale) : { style, locale, citations: [], entries: [], sources: {}, missing: [] };
    if (got.missing.length) throw new Unknown(got.missing);
    check();
    const { state } = view;
    const list = spots(state.doc);
    const at = state.selection.to;
    if (signature(list) !== before || (change.items && !target && list.filter((s) => s.pos < at).length !== place)) continue;
    const tr = state.tr;
    const attrs = (items: CiteSource[], f: { text: string; rich?: RichRun[] }) => ({
      items: JSON.stringify(items.map((s) => ({ ...s, csl: got.sources[s.id] ?? s.csl }))),
      text: f.text,
      rich: f.rich?.length ? JSON.stringify(f.rich) : "",
      style: got.style,
      locale: got.locale,
      stale: alone,
    });
    const put = (pos: number, node: PMNode, next: Record<string, unknown>) => {
      if (Object.entries(next).some(([k, v]) => node.attrs[k] !== v)) tr.setNodeMarkup(pos, undefined, { ...node.attrs, ...next });
    };
    const shift = change.items && !target ? 1 : 0;
    if (alone) {
      const own = target ? list[place] : undefined;
      if (own && change.items) put(own.pos, own.node, attrs(change.items, got.citations[0]!));
    } else {
      list.forEach((s, i) => {
        const n = i >= place && place >= 0 ? i + shift : i;
        put(s.pos, s.node, attrs(groups[n]!, got.citations[n]!));
      });
      for (const b of lists(state.doc)) put(b.pos, b.node, { style: got.style, locale: got.locale, entries: JSON.stringify(got.entries) });
    }
    if (change.items && !target) {
      tr.insert(at, schema.nodes.citation!.create(attrs(change.items, got.citations[alone ? 0 : place]!)));
      tr.setSelection(TextSelection.create(tr.doc, at + 1)).scrollIntoView();
    }
    if (tr.docChanged) view.dispatch(tr);
    change.place?.(schema.nodes.bibliography!.create({ id: newBlockId(), style: got.style, locale: got.locale, entries: JSON.stringify(got.entries) }));
    lastStyle = got.style;
    lastLocale = got.locale;
    return;
  }
  throw new Gone();
}

function styleName(id: string): string {
  return NAMES[id] ?? id.replace(/-/g, " ").replace(/^./, (c) => c.toUpperCase());
}

function localeName(code: string): string {
  try {
    return new Intl.DisplayNames([currentLang()], { type: "language" }).of(code) ?? code;
  } catch {
    return code;
  }
}

function fitLocale(want: string, all: Styles): string {
  return nearLocale(want || currentLang(), all) ?? all.default;
}

const base = (code: string) => code.split("-")[0] ?? "";

function nearLocale(lang: string, all: Styles): string | undefined {
  const usual = new Intl.Locale(lang).maximize().region;
  return all.locales.find((l) => l === lang) ?? all.locales.find((l) => l === `${base(lang)}-${usual}`) ?? all.locales.find((l) => base(l) === base(lang));
}

async function pageLanguage(engine: Engine, page: string, now: string, all: Styles): Promise<string> {
  const { jobs } = await engine.api.http.get<{ jobs: { src: string; targets: { lang: string; pages: { target_page: string }[] }[] }[] }>(`/api/translation/jobs?page_id=${encodeURIComponent(page)}`);
  for (const j of jobs) {
    const to = j.targets.find((x) => x.pages.some((p) => p.target_page === page))?.lang;
    if (!to || (now && (base(now) !== base(j.src) || base(j.src) === base(to)))) continue;
    return nearLocale(to, all) ?? now;
  }
  return now;
}

interface Pickers {
  el: HTMLElement;
  fill(): Promise<void>;
  style(): string;
  locale(): string;
}

function stylePickers(engine: Engine, page: string, start: { style: string; locale: string }): Pickers {
  const style = select<string>([[start.style, styleName(start.style)]], start.style);
  const locale = select<string>([[start.locale, start.locale ? localeName(start.locale) : ""]], start.locale);
  style.disabled = locale.disabled = true;
  return {
    el: h("div", { class: "form-row" }, field(t("Citation style"), style), field(t("Citation language"), locale)),
    style: () => style.value,
    locale: () => locale.value,
    async fill() {
      const all = (known ??= await api(engine).styles());
      const want = await pageLanguage(engine, page, start.locale, all).catch(() => start.locale);
      const group = (label: string, ids: string[]) => {
        const g = h("optgroup", { attrs: { label } });
        g.append(...ids.map((id) => h("option", { attrs: { value: id }, text: styleName(id) })));
        return g;
      };
      const rest = all.styles.filter((s) => !all.common.includes(s));
      style.replaceChildren(group(t("Common styles"), all.common), group(t("All styles"), rest));
      style.value = all.styles.includes(start.style) ? start.style : (all.common[0] ?? "");
      locale.replaceChildren(...all.locales.map((l) => [l, localeName(l)] as const).sort((a, b) => a[1].localeCompare(b[1], currentLang())).map(([l, name]) => h("option", { attrs: { value: l }, text: name })));
      locale.value = fitLocale(want, all);
      style.disabled = locale.disabled = false;
    },
  };
}

interface Link {
  el: HTMLElement;
  off: HTMLButtonElement;
  start(): void;
  stop(): void;
  lost(e: unknown): boolean;
}

function connection(engine: Engine, onReady: (ready: boolean) => void): Link {
  const call = api(engine);
  const text = h("p", { class: "section__lead", attrs: { role: "status" }, text: t("Looking for FormCite") });
  const go = button(t("Connect"), "primary");
  const again = button(t("Try again"));
  const off = button(t("Disconnect"), "ghost");
  go.hidden = again.hidden = off.hidden = true;
  const el = h("div", { class: "cite-link" }, text, h("div", { class: "form-actions" }, again, go));
  let timer: ReturnType<typeof setTimeout> | undefined;
  let stopped = false;
  const show = (message: string, what: "go" | "again" | "") => {
    el.hidden = !message;
    setText(text, message);
    go.hidden = what !== "go";
    again.hidden = what !== "again";
    onReady(false);
  };
  const wait = () => {
    show(t("Approve form.md in FormCite, under Connections. This window goes on by itself."), "");
    clearTimeout(timer);
    timer = setTimeout(() => {
      void call.collect().then(
        ({ status: s }) => {
          if (stopped) return;
          if (s === "pending") wait();
          else if (s === "paired") check();
          else show(s === "denied" ? t("The request was denied in FormCite.") : t("The request ran out. Connect again."), "go");
        },
        (e: unknown) => {
          if (!stopped) show(say(e), "again");
        },
      );
    }, POLL_MS);
  };
  const check = () => {
    void call.status().then(
      (s) => {
        if (stopped) return;
        off.hidden = !s.paired;
        if (!s.available) show(say(new ApiError(409, "cite_elsewhere", "")), "");
        else if (!s.running) show(say(new ApiError(503, "cite_not_running", "")), "again");
        else if (s.pending) wait();
        else if (!s.paired) show(say(new ApiError(409, "cite_not_paired", "")), "go");
        else if (s.refused) show(say(new ApiError(409, "cite_refused", "")), "go");
        else if (!s.formats) show(t("FormCite's citation style engine is not installed on this computer, so nothing can be formatted."), "again");
        else {
          el.hidden = true;
          onReady(true);
        }
      },
      (e: unknown) => {
        if (!stopped) show(say(e), "again");
      },
    );
  };
  go.addEventListener("click", () => {
    void busy(go, () => call.pair()).then(wait, (e: unknown) => show(say(e), "again"));
  });
  again.addEventListener("click", check);
  off.addEventListener("click", () => {
    known = null;
    void busy(off, () => call.forget()).then(check, (e: unknown) => show(say(e), "again"));
  });
  return {
    el,
    off,
    start: check,
    stop() {
      stopped = true;
      clearTimeout(timer);
    },
    lost(e) {
      if (!(e instanceof ApiError) || !["cite_elsewhere", "cite_not_running", "cite_not_paired", "cite_refused"].includes(e.code)) return false;
      check();
      return true;
    },
  };
}

export function connectDialog(engine: Engine, done: () => void): void {
  let link: Link | null = null;
  simpleDialog(
    "FormCite",
    (body, close) => {
      link = connection(engine, (ready) => {
        if (!ready) return;
        close();
        done();
      });
      const cancel = button(t("Cancel"), "ghost");
      cancel.addEventListener("click", close);
      body.append(h("div", { class: "form-grid cite-form" }, link.el, h("div", { class: "cite-foot" }, link.off, actions(cancel))));
      return cancel;
    },
    () => link?.stop(),
    "sm",
  );
  (link as Link | null)?.start();
}

function missingBox(ctx: EditorCtx, view: EditorView, extra: () => CiteSource[], retry: () => void, alone: (() => void) | null): { el: HTMLElement; show(m: { id: string; title: string }[]): void; hide(): void } {
  const lead = h("p", { class: "section__lead" });
  const names = h("ul", { class: "cite-missing__list" });
  const add = button(t("Add them to my library"), "primary");
  const only = button(t("Format only this one"));
  const st = status();
  const el = h("div", { class: "cite-missing" }, lead, names, st.el, h("div", { class: "form-actions" }, ...(alone ? [only] : []), add));
  el.hidden = true;
  let now: { id: string; title: string }[] = [];
  add.addEventListener("click", () => {
    const all = [...spots(view.state.doc).flatMap((s) => s.items), ...extra()];
    const items = now.map((m) => all.find((s) => s.id === m.id)).filter((s): s is CiteSource => !!s?.csl).map((s) => ({ ...s.csl, id: s.id }));
    st.clear();
    void busy(add, () => api(ctx.engine).keep(items)).then(retry, (e: unknown) => st.say(say(e), "error"));
  });
  only.addEventListener("click", () => alone?.());
  return {
    el,
    show(m) {
      now = m;
      setText(lead, plural(m.length, "{count} source on this page is not in your FormCite library, so the whole page cannot be formatted yet.", "{count} sources on this page are not in your FormCite library, so the whole page cannot be formatted yet."));
      names.replaceChildren(...m.slice(0, 8).map((x) => h("li", { text: x.title || t("Untitled") })), ...(m.length > 8 ? [h("li", { text: t("and {n} more", { n: m.length - 8 }) })] : []));
      st.clear();
      el.hidden = false;
    },
    hide() {
      el.hidden = true;
    },
  };
}

const viewOnly = () => void toast({ id: "cite-view", tone: "info", message: t("You can view this page but not add to it.") });
const moved = () => void toast({ id: "cite-moved", tone: "warning", message: t("The page changed while the citation was being formatted. Try again.") });

export function citationDialog(ctx: EditorCtx, view: EditorView, pos: number | undefined): void {
  if (!ctx.writable()) return viewOnly();
  const editing = pos === undefined ? null : view.state.doc.nodeAt(pos);
  if (pos !== undefined && editing?.type.name !== "citation") return;
  if (!editing) {
    const { $from, $to } = view.state.selection;
    if (!$from.parent.inlineContent || $from.parent.type.spec.code || !$from.sameParent($to)) {
      toast({ id: "cite-place", tone: "info", message: t("Put the cursor in a line of text first.") });
      return;
    }
  }
  const find = (): number | undefined => {
    if (!editing) return undefined;
    let at: number | undefined;
    view.state.doc.descendants((n, p) => {
      if (n === editing) at = p;
    });
    return at;
  };
  const chosen: CiteSource[] = editing ? readList<CiteSource>(editing.attrs.items).map((s) => ({ ...s })) : [];
  const was = JSON.stringify(chosen);
  const call = api(ctx.engine);
  let ready = false;
  let link: Link | null = null;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let handle: DialogHandle | null = null;
  handle = simpleDialog(
    editing ? t("Edit citation") : t("Insert citation"),
    (body, close) => {
      const query = input({ type: "search", placeholder: t("Search your FormCite library"), autocomplete: "off" });
      query.setAttribute("aria-label", t("Search your FormCite library"));
      const results = h("div", { class: "cite-results", attrs: { role: "group", "aria-label": t("Sources found") } });
      const finder = h("div", { class: "cite-find" }, query, results);
      finder.hidden = true;
      const picked = h("div", { class: "cite-picked", attrs: { role: "group", "aria-label": t("Cited sources") } });
      const words = input({ value: String(editing?.attrs.text ?? ""), autocomplete: "off" });
      const byHand = field(t("Text on the page"), words, t("FormCite is not connected, so write the citation as it should read. Update citations formats it again."));
      byHand.hidden = true;
      const picks = stylePickers(ctx.engine, ctx.pageId(), pageStyle(view.state.doc));
      picks.el.hidden = true;
      const st = status();
      const cancel = button(t("Cancel"), "ghost");
      const save = button(editing ? t("Save") : t("Insert"), "primary", undefined, "submit");
      const paint = () => {
        save.disabled = !chosen.length || (!ready && !editing);
        picked.replaceChildren(
          ...chosen.map((s) => {
            const kind = select(LABELS(), s.label || "page");
            kind.setAttribute("aria-label", t("What the number refers to"));
            const where = input({ value: s.locator ?? "", placeholder: "12", maxlength: 60, autocomplete: "off" });
            where.setAttribute("aria-label", t("Number or range"));
            const keep = () => {
              const v = where.value.trim();
              if (v) {
                s.locator = v;
                s.label = kind.value;
              } else {
                delete s.locator;
                delete s.label;
              }
            };
            where.addEventListener("input", keep);
            kind.addEventListener("change", keep);
            const drop = iconButton("close", t("Remove {title}", { title: sourceTitle(s) }));
            drop.addEventListener("click", () => {
              chosen.splice(chosen.indexOf(s), 1);
              paint();
              (ready ? query : save).focus();
            });
            return h("div", { class: "cite-source" }, h("span", { class: "cite-source__title", text: sourceTitle(s) }), kind, where, drop);
          }),
        );
      };
      let asked = 0;
      const search = () => {
        const mine = ++asked;
        void call.search(query.value).then(
          ({ items }) => {
            if (mine !== asked) return;
            st.clear();
            if (!items.length) {
              results.replaceChildren(h("p", { class: "cite-results__empty", text: query.value.trim() ? t("No results") : t("Your FormCite library is empty.") }));
              return;
            }
            results.replaceChildren(
              ...items.map((it) => {
                const row = h(
                  "button",
                  { class: "cite-hit", attrs: { type: "button" } },
                  iconNode("quote"),
                  h("span", { class: "cite-hit__text" }, h("span", { class: "cite-hit__title", text: it.title || t("Untitled") }), h("span", { class: "cite-hit__meta", text: [it.creators, it.year, it.container_title].filter(Boolean).join(" · ") })),
                );
                row.addEventListener("click", () => {
                  if (!chosen.some((s) => s.id === it.id)) chosen.push({ id: it.id, csl: { title: it.title, ...(it.year ? { issued: { "date-parts": [[Number(it.year)]] } } : {}) } });
                  paint();
                  picked.querySelector<HTMLInputElement>(".cite-source:last-child .input")?.focus();
                });
                return row;
              }),
            );
          },
          (e: unknown) => {
            if (mine === asked && !link?.lost(e)) st.say(say(e), "error");
          },
        );
      };
      query.addEventListener("input", () => {
        clearTimeout(timer);
        timer = setTimeout(search, 180);
      });
      query.addEventListener("keydown", (e) => {
        if (e.key !== "Enter" && e.key !== "ArrowDown") return;
        e.preventDefault();
        const first = results.querySelector<HTMLButtonElement>(".cite-hit");
        if (e.key === "Enter") first?.click();
        else first?.focus();
      });
      results.addEventListener("keydown", (e) => {
        if (e.key !== "ArrowDown" && e.key !== "ArrowUp") return;
        const row = (e.target as Element).closest(".cite-hit");
        const next = e.key === "ArrowDown" ? row?.nextElementSibling : row?.previousElementSibling;
        e.preventDefault();
        if (next instanceof HTMLElement) next.focus();
        else if (e.key === "ArrowUp") query.focus();
      });
      const run = (alone: boolean) => {
        st.clear();
        const at = find();
        if (editing && at === undefined) {
          close();
          moved();
          return;
        }
        void busy(save, () => format(ctx, view, picks.style(), picks.locale(), { at, items: chosen.map((s) => ({ ...s })) }, alone)).then(
          () => {
            close();
            view.focus();
          },
          (e: unknown) => {
            if (e instanceof Unknown) gap.show(e.missing);
            else if (e instanceof Gone) {
              close();
              moved();
            } else if (!link?.lost(e)) st.say(say(e), "error");
          },
        );
      };
      const gap = missingBox(ctx, view, () => chosen, () => run(false), () => run(true));
      link = connection(ctx.engine, (on) => {
        const first = on && !ready;
        ready = on;
        finder.hidden = picks.el.hidden = !on;
        byHand.hidden = on || !editing;
        paint();
        if (!first) return;
        void picks.fill().catch((e: unknown) => st.say(say(e), "error"));
        search();
        if (!editing) query.focus();
      });
      cancel.addEventListener("click", close);
      const form = h("form", { class: "form-grid cite-form", attrs: { novalidate: "" } }, link.el, finder, picked, byHand, picks.el, gap.el, st.el, h("div", { class: "cite-foot" }, link.off, actions(cancel, save)));
      form.addEventListener("submit", (e) => {
        e.preventDefault();
        if (save.disabled) return;
        gap.hide();
        if (ready) return run(false);
        const at = find();
        if (!editing || at === undefined || !ctx.writable()) {
          close();
          moved();
          return;
        }
        const text = words.value.trim() || String(editing.attrs.text ?? "");
        const changed = JSON.stringify(chosen) !== was;
        if (changed || text !== editing.attrs.text) {
          view.dispatch(view.state.tr.setNodeMarkup(at, undefined, { ...editing.attrs, items: JSON.stringify(chosen), text, rich: text === editing.attrs.text ? editing.attrs.rich : "", stale: true }));
        }
        close();
        view.focus();
      });
      paint();
      body.append(form);
      return query;
    },
    () => {
      clearTimeout(timer);
      link?.stop();
    },
    "md",
  );
  (link as Link | null)?.start();
}

export function bibliographyDialog(ctx: EditorCtx, view: EditorView, place?: (node: PMNode) => void): void {
  const insert = !!place;
  if (!ctx.writable()) return viewOnly();
  let link: Link | null = null;
  simpleDialog(
    insert ? t("Insert bibliography") : t("Update citations"),
    (body, close) => {
      const doc = view.state.doc;
      const list = spots(doc);
      const sources = new Set(list.flatMap((s) => s.items.map((i) => i.id)));
      const lead = h("p", { class: "section__lead", text: `${plural(list.length, "{count} citation", "{count} citations")}, ${plural(sources.size, "{count} source", "{count} sources")}` });
      const picks = stylePickers(ctx.engine, ctx.pageId(), pageStyle(doc));
      picks.el.hidden = true;
      const st = status();
      const cancel = button(t("Cancel"), "ghost");
      const save = button(insert ? t("Insert") : t("Update"), "primary", undefined, "submit");
      save.disabled = true;
      const run = () => {
        gap.hide();
        st.clear();
        void busy(save, () => format(ctx, view, picks.style(), picks.locale(), { place })).then(
          () => {
            close();
            view.focus();
          },
          (e: unknown) => {
            if (e instanceof Unknown) gap.show(e.missing);
            else if (e instanceof Gone) {
              close();
              moved();
            } else if (!link?.lost(e)) st.say(say(e), "error");
          },
        );
      };
      const gap = missingBox(ctx, view, () => [], run, null);
      link = connection(ctx.engine, (on) => {
        save.disabled = !on || (!insert && !list.length);
        picks.el.hidden = !on;
        if (on) void picks.fill().catch((e: unknown) => st.say(say(e), "error"));
      });
      cancel.addEventListener("click", close);
      const form = h("form", { class: "form-grid cite-form", attrs: { novalidate: "" } }, lead, link.el, picks.el, gap.el, st.el, h("div", { class: "cite-foot" }, link.off, actions(cancel, save)));
      form.addEventListener("submit", (e) => {
        e.preventDefault();
        if (!save.disabled) run();
      });
      body.append(form);
      return cancel;
    },
    () => link?.stop(),
    "md",
  );
  (link as Link | null)?.start();
}
