import type { Engine, Member } from "../../engine";
import { ApiError } from "../../engine/api";
import { formatRelative } from "../../engine/format";
import { plural, t } from "../../engine/i18n";
import { confirmDialog } from "../../ui/dialog";
import { h, setAttr, setText } from "../../ui/dom";
import { errorMessage } from "../../ui/errors";
import { button, chooseFiles, iconButton, textarea } from "../../ui/form";
import { type IconName, iconNode } from "../../ui/icons";
import { reconcile } from "../../ui/list";
import { type MenuEntry, menuButton, openMenu } from "../../ui/menu";
import { toast } from "../../ui/toast";
import { openAnalysis } from "./analysis";
import { apiOf, type Finding, gone, type Job, placeTerms, type Repeats, SEG_STATES, type Segment, type SegmentChange, type SegState, type Suggestion, type Target, type TermHit, type WorkerStatus } from "./api";
import { diffNodes } from "./diff";
import { direction, langName, meter, originLabel, paintMeter, percent, segLabel, share, targetLabel } from "./labels";
import { mountLookup } from "./lookup";
import { createRow, markMissing, missingTags, paintRow, type RowEl } from "./row";
import { openDelivery } from "./deliver";
import { mountParts } from "./parts";
import { nameOf, peopleOf } from "./people";
import { needsProblemsFixed, openAccept, openHistory, openOnly, problemRow, saveProblems } from "./quality";
import { importedMessage, saveFile, stateEntries, targetEntries } from "./shared";
import { openTermDialog } from "./terms";
import { VList } from "./vlist";

type Filter = "all" | "open" | "changed" | "repeated" | "problems" | SegState;
type Hints = { matches: Suggestion[]; machine: Suggestion[]; terms: TermHit[] };

const CHUNK = 500;
const DRAFT_MS = 700;
const LINE = 21;

export interface EditorHandle {
  open(jobId: string, lang: string): void;
  close(): void;
  active(): boolean;
  editing(): boolean;
  can(what: "edit" | "approve" | "lock" | "machine" | "solo"): boolean;
  confirm(): void;
  mark(state: "reviewed" | "approved"): void;
  move(by: 1 | -1): void;
  nextOpen(): void;
  insert(n: number): void;
  copySource(): void;
  nextTag(): void;
  lock(): void;
  note(): void;
  machine(): void;
  term(): void;
  lookup(): void;
  solo(): void;
  count(): void;
  find(): void;
  check(): void;
}

export function mountEditor(engine: Engine, host: HTMLElement): EditorHandle {
  const api = apiOf(engine);
  let job: Job | null = null;
  let target: Target | null = null;
  let jobId = "";
  let lang = "";
  let run = new AbortController();
  let segs: Segment[] = [];
  let index = new Map<string, number>();
  let active = -1;
  let filter: Filter = "all";
  let same = new Map<string, number>();
  let findings = new Map<string, Finding[]>();
  let checked = false;
  let loading = false;
  let worker: WorkerStatus | null = null;
  const hints = new Map<string, Hints>();
  const failed = new Set<string>();
  const waiting = new Map<string, SegmentChange>();
  const flying = new Map<string, Promise<void>>();
  const forced = new Set<string>();
  const clash = new Set<string>();
  let draftTimer: ReturnType<typeof setTimeout> | undefined;
  let hintTimer: ReturnType<typeof setTimeout> | undefined;
  let reloadTimer: ReturnType<typeof setTimeout> | undefined;
  let taskTimer: ReturnType<typeof setTimeout> | undefined;
  let ownSave = 0;
  let placed: Suggestion | null = null;

  const title = h("h1", { class: "tr-ed__title" });
  const pair = h("span", { class: "tr-ed__pair" });
  const access = h("span", { class: "badge" }, t("Read only"));
  const bar = meter();
  const done = h("span", { class: "tr-ed__done" });
  const fillBtn = button(t("Fill in"), "default", "bolt");
  const checkBtn = button(t("Check"), "default", "check");
  const filesBtn = button(t("Files"), "default", "download");
  const stateBtn = button("", "default");
  const moreBtn = iconButton("more", t("More actions"));
  for (const b of [fillBtn, filesBtn, stateBtn, moreBtn]) b.setAttribute("aria-haspopup", "menu");
  const head = h("header", { class: "tr-ed__head" }, h("div", { class: "tr-ed__name" }, title, h("div", { class: "tr-ed__meta" }, pair, bar, done, access)), h("div", { class: "tr-ed__acts" }, fillBtn, checkBtn, filesBtn, stateBtn, moreBtn));

  const search = h("input", { class: "input input--sm", attrs: { type: "search", placeholder: t("Find in segments"), "aria-label": t("Find in segments"), autocomplete: "off", spellcheck: "false" } });
  const filters = h("div", { class: "lib-tabs tr-filters", attrs: { role: "tablist", "aria-label": t("Show") } });
  const filterBtns = new Map<Filter, { el: HTMLButtonElement; count: HTMLElement }>();
  const filterNames: [Filter, string][] = [["all", t("All")], ["open", t("To do")], ["changed", t("Source changed")], ["repeated", t("Repeated")], ...SEG_STATES.slice(1).map((s) => [s, segLabel(s)] as [Filter, string]), ["problems", t("Problems")]];
  for (const [id, label] of filterNames) {
    const count = h("span", { class: "board__count" });
    const el = h("button", { class: "lib-tab", attrs: { type: "button", role: "tab", "aria-selected": id === "all" ? "true" : "false" } }, h("span", { text: label }), count);
    el.addEventListener("click", () => setFilter(id));
    filterBtns.set(id, { el, count });
    filters.append(el);
  }
  const tools = h("div", { class: "tr-ed__bar" }, h("span", { class: "search-field" }, iconNode("search"), search), filters);
  const taskText = h("span");
  const taskStop = button(t("Stop"), "ghost");
  const taskBar = h("div", { class: "tr-task", attrs: { role: "status" } }, h("progress", { attrs: { max: "1", value: "0" } }), taskText, taskStop);
  taskBar.hidden = true;

  const scroller = h("div", { class: "tr-ed__list", attrs: { tabindex: "-1" } });
  const empty = h("p", { class: "lib-empty" });
  empty.hidden = true;
  const area = h("textarea", { class: "tr-text tr-input", attrs: { rows: "1", "aria-label": t("Translation"), spellcheck: "true" } });
  const autosize = CSS.supports("field-sizing", "content")
    ? () => undefined
    : () => {
        area.style.height = "auto";
        area.style.height = `${area.scrollHeight}px`;
      };

  const matchList = h("div", { class: "tr-hints" });
  const matchEmpty = h("p", { class: "tr-side__none" });
  const machineBtn = button(t("Translate by machine"), "ghost", "translate");
  machineBtn.classList.add("btn--sm");
  const machineNote = h("p", { class: "tr-side__none" });
  const termList = h("div", { class: "tr-hints" });
  const termEmpty = h("p", { class: "tr-side__none", text: t("No terms in this segment.") });
  const termBtn = button(t("Add a term"), "ghost", "plus");
  termBtn.classList.add("btn--sm");
  const problemList = h("ul", { class: "tr-problems", attrs: { role: "list" } });
  const changedText = h("p", { class: "tr-diff" });
  const noteArea = textarea("", 2);
  noteArea.setAttribute("aria-label", t("Note"));
  noteArea.placeholder = t("Write a note for this segment");
  const section = (label: string, ...kids: HTMLElement[]) => h("section", { class: "tr-side__sec" }, h("h2", { class: "tr-side__title", text: label }), ...kids);
  const changedSec = section(t("Source changed"), changedText);
  const problemSec = section(t("Problems"), problemList);
  const facts = h("p", { class: "tr-side__none" });
  const confirmBtn = button(t("Confirm"), "primary");
  const reviewBtn = button(t("Reviewed"), "default");
  const approveBtn = button(t("Approve"), "default");
  const lockBtn = iconButton("lock", t("Lock or unlock"));
  const lookup = mountLookup(engine, () => (job ? { ws: job.workspace_id, src: job.src, tgt: lang } : null), (text) => insertAtCaret(text), () => editable(at()));
  const buttons = h("div", { class: "tr-side__acts" }, confirmBtn, reviewBtn, approveBtn, lockBtn);
  const side = h("aside", { class: "tr-ed__side", attrs: { "aria-label": t("Help for this segment") } }, buttons, changedSec, problemSec, section(t("Suggestions"), matchList, matchEmpty, machineBtn, machineNote), section(t("Terms"), termList, termEmpty, termBtn), section(t("Note"), noteArea, facts), lookup.el);
  let part = "";
  let people = new Map<string, Member>();
  const parts = mountParts(
    engine,
    (id) => {
      part = part === id ? "" : id;
      setFilter(filter);
      paintParts();
    },
    (x, state) => {
      keepDraft();
      void Promise.allSettled([...flying.values()]).then(() => api.part(jobId, lang, x.id, { state })).then((j) => {
        take(j);
        toast({ id: "tr-part", tone: "success", message: state === "done" ? t("Your part is handed in.") : t("Your part is open again.") });
      }, engine.reportError);
    },
  );
  const paintParts = () => parts.paint(target, people, part);
  const root = h("div", { class: "tr-ed" }, head, tools, parts.el, taskBar, h("div", { class: "tr-ed__main" }, scroller, side));
  root.hidden = true;
  host.append(root);

  const canEdit = () => !!target?.can_edit && engine.canWrite(job?.workspace_id ?? "") !== false;
  const ownerOf = (s: Segment | undefined) => (s?.share ? target?.parts.find((x) => x.id === s.share) : undefined);
  const shut = (s: Segment | undefined) => {
    const x = ownerOf(s);
    return !!x && !target?.leads && x.user_id !== engine.state.get("me")?.user.id;
  };
  const editable = (s: Segment | undefined) => !!s && canEdit() && !shut(s) && !s.locked && (s.state !== "approved" || !!target?.can_approve);
  const at = () => (active >= 0 ? segs[active] : undefined);

  const list = new VList<RowEl>({
    scroller,
    create: () => createRow(job?.src ?? "", lang),
    estimate: (i) => {
      const s = segs[i];
      if (!s) return 48;
      const cols = Math.max(18, ((scroller.clientWidth || 900) - 190) / 2 / 7.4);
      return Math.max(44, Math.ceil(Math.max(s.source.length, s.target.length) / cols) * LINE + 23);
    },
    update: (row, i) => {
      const s = segs[i];
      if (!s) return;
      if (i === active && !row.contains(area)) row.parts.target.parentElement?.append(area);
      if (row.parts.source.lang !== job?.src || row.parts.target.lang !== lang) {
        for (const [el, code] of [[row.parts.source, job?.src ?? ""], [row.parts.target, lang]] as const) {
          el.lang = code;
          el.dir = direction(code);
        }
      }
      paintRow(row, { segment: s, number: i + 1, place: list.position(i), size: list.items().length, active: i === active, problems: openOnly(findings.get(s.id) ?? []).length, failed: failed.has(s.id), terms: hints.get(s.id)?.terms ?? [], shut: shut(s), starts: !!s.share && s.share !== segs[i - 1]?.share });
    },
  });
  scroller.append(list.el, empty);

  const twice = (s: Segment) => (same.get(s.source) ?? 0) > 1;
  const countSame = () => {
    same = new Map();
    for (const s of segs) if (s.source.trim()) same.set(s.source, (same.get(s.source) ?? 0) + 1);
  };

  const wanted = (s: Segment): boolean => {
    if (part && s.share !== part) return false;
    if (filter === "open" && s.state !== "new" && s.state !== "draft") return false;
    if (filter === "changed" && !s.before) return false;
    if (filter === "repeated" && !twice(s)) return false;
    if (filter === "problems" && !findings.has(s.id)) return false;
    if (filter !== "all" && filter !== "open" && filter !== "changed" && filter !== "repeated" && filter !== "problems" && s.state !== filter) return false;
    const q = search.value.trim().toLowerCase();
    return !q || s.source.toLowerCase().includes(q) || s.target.toLowerCase().includes(q) || s.note.toLowerCase().includes(q);
  };

  const applyOrder = () => {
    const order: number[] = [];
    segs.forEach((s, i) => (wanted(s) || i === active) && order.push(i));
    list.setOrder(order);
    empty.hidden = order.length > 0 || loading;
    setText(empty, segs.length ? t("No segment matches that.") : t("There is nothing to translate on this page."));
  };

  const progress = () => {
    const p = { total: 0, new: 0, draft: 0, translated: 0, reviewed: 0, approved: 0, changed: 0, repeated: 0, words: 0, done_words: 0 };
    for (const s of segs) {
      if (part && s.share !== part) continue;
      p.total++;
      p[s.state]++;
      if (twice(s)) p.repeated++;
      if (s.before) p.changed++;
    }
    return p;
  };

  let countFrame = 0;
  const paintCounts = () => {
    if (countFrame) return;
    countFrame = requestAnimationFrame(() => {
      countFrame = 0;
      const p = loading && target ? { ...target.progress, repeated: 0 } : progress();
      paintMeter(bar, p);
      setText(done, `${share(p)}%`);
      const n: Record<Filter, number> = { all: p.total, open: p.new + p.draft, changed: p.changed, repeated: p.repeated, problems: troubled(), new: p.new, draft: p.draft, translated: p.translated, reviewed: p.reviewed, approved: p.approved };
      for (const [id, x] of filterBtns) {
        setText(x.count, String(n[id]));
        x.el.hidden = id !== filter && ((id === "changed" && !p.changed) || (id === "repeated" && !p.repeated) || (id === "problems" && !findings.size && !checked));
        setAttr(x.el, "aria-selected", id === filter ? "true" : "false");
      }
    });
  };

  const setFilter = (id: Filter) => {
    keepDraft();
    filter = id;
    scroller.scrollTop = 0;
    const s = at();
    if (!s || !wanted(s)) {
      const first = segs.findIndex(wanted);
      if (first >= 0) activate(first, false);
      else {
        const was = active;
        active = -1;
        list.pin(-1);
        area.remove();
        if (was >= 0) list.patch(was);
        paintSide();
      }
    }
    applyOrder();
    if (active >= 0) list.reveal(active);
    paintCounts();
  };

  const paintHead = () => {
    if (!job || !target) return;
    setText(title, job.title || t("Untitled"));
    setText(pair, t("{source} to {target}", { source: langName(job.src), target: langName(lang) }));
    access.hidden = canEdit();
    setText(stateBtn.querySelector("span") as HTMLElement, targetLabel(target.state));
    setAttr(stateBtn, "data-target", target.state);
    fillBtn.hidden = !canEdit();
    stateBtn.disabled = !canEdit();
    if (part && !target.parts.some((x) => x.id === part)) part = "";
    paintParts();
    paintCounts();
    paintTask();
  };

  const paintTask = () => {
    const x = target?.task;
    const on = !!x && x.state === "running";
    taskBar.hidden = !on;
    clearTimeout(taskTimer);
    if (!x) return;
    if (on) {
      const p = taskBar.querySelector("progress") as HTMLProgressElement;
      p.max = Math.max(1, x.total);
      p.value = x.done;
      setText(taskText, t("Filling in: {done} of {total}", { done: x.done, total: x.total }));
      taskStop.hidden = !canEdit();
      const mine = run.signal;
      taskTimer = setTimeout(() => {
        void api.job(jobId).then((j) => {
          if (mine.aborted) return;
          take(j);
          if (target?.task?.state !== "running") {
            if (target?.task?.error) toast({ id: "tr-task", tone: "danger", message: target.task.error });
            void refresh();
          }
        }, () => undefined);
      }, 900);
    }
  };

  const take = (j: Job) => {
    job = j;
    target = j.targets.find((x) => x.lang === lang) ?? target;
    paintHead();
    paintSide();
  };

  const paintMissing = () => {
    const s = at();
    const row = s ? list.row(active) : undefined;
    if (s && row) markMissing(row.parts.source, s.source, area.value, !!area.value && editable(s));
  };

  const problemRows = new WeakMap<Element, (f: Finding, ok: boolean) => void>();
  const settleProblem = async (f: Finding, reason: string): Promise<void> => {
    await api.accept(jobId, lang, f.id, f.rule, reason);
    await recheck();
  };

  const paintSide = () => {
    const s = at();
    const help = s ? hints.get(s.id) : undefined;
    const ok = editable(s);
    setAttr(side, "data-empty", s ? null : "true");
    confirmBtn.disabled = !ok || !area.value.trim();
    reviewBtn.disabled = approveBtn.disabled = !ok || !target?.can_approve || !area.value.trim();
    buttons.hidden = !canEdit();
    reviewBtn.hidden = approveBtn.hidden = !target?.can_approve;
    lockBtn.disabled = !s;
    setAttr(lockBtn, "aria-pressed", s?.locked ? "true" : "false");
    changedSec.hidden = !s?.before;
    const diffKey = s?.before ? `${s.before}\u0000${s.source}` : "";
    if (changedText.dataset.key !== diffKey) {
      changedText.dataset.key = diffKey;
      changedText.replaceChildren(...(s?.before ? diffNodes(s.before, s.source) : []));
    }
    const mine = s ? (findings.get(s.id) ?? []) : [];
    problemSec.hidden = mine.length === 0;
    reconcile(problemList, mine, (f) => `${f.rule}:${JSON.stringify(f.values ?? f.message)}`, () => {
      const row = problemRow((f) => openAccept(f, (reason) => settleProblem(f, reason)), (f) => void settleProblem(f, "").catch(engine.reportError));
      problemRows.set(row.el, row.paint);
      return row.el;
    }, (el, f) => problemRows.get(el)?.(f, canEdit() && s?.target === area.value));

    const all = hintsOf(s).map((m, i) => ({ ...m, n: i + 1 }));
    reconcile(
      matchList,
      all,
      (m) => `${m.origin}:${m.target}`,
      () => {
        const el = h("button", { class: "tr-hint", attrs: { type: "button" } }, h("span", { class: "tr-hint__top" }, h("span", { class: "badge" }), h("span", { class: "tr-hint__who" }), h("kbd")), h("span", { class: "tr-hint__text" }), h("span", { class: "tr-hint__src" }));
        el.addEventListener("mousedown", (e) => e.preventDefault());
        el.addEventListener("click", () => useHint(Array.from(matchList.children).indexOf(el)));
        return el;
      },
      (el, m) => {
        const [top, text, src] = Array.from(el.children) as [HTMLElement, HTMLElement, HTMLElement];
        const [badge, who, key] = Array.from(top.children) as [HTMLElement, HTMLElement, HTMLElement];
        const exact = m.origin === "memory" && m.score >= 1;
        setText(badge, m.origin === "machine" ? t("Machine") : `${percent(m.score)}%`);
        badge.className = exact ? "badge badge--accent" : "badge";
        setText(who, [m.meta?.who, m.meta?.when ? formatRelative(new Date(m.meta.when).getTime()) : ""].filter(Boolean).join(", "));
        setText(key, m.n <= 9 ? engine.keymap.text(`alt+${m.n}`) : "");
        key.hidden = m.n > 9 || !ok;
        setText(text, m.target);
        text.lang = lang;
        text.dir = direction(lang);
        src.hidden = m.origin === "machine" || exact;
        if (!src.hidden && s && src.dataset.key !== m.source + s.source) {
          src.dataset.key = m.source + s.source;
          src.replaceChildren(...diffNodes(m.source, s.source));
        }
        (el as HTMLButtonElement).disabled = !ok;
      },
    );
    matchEmpty.hidden = all.length > 0;
    setText(matchEmpty, !s ? "" : help ? t("Nothing in the memory is close enough.") : t("Looking in the memory"));
    const ready = !!worker?.ready;
    machineBtn.hidden = !ready || !ok || !!help?.machine.length;
    machineNote.hidden = ready || !worker || !canEdit();
    setText(machineNote, worker && !worker.installed ? t("Machine translation is not installed on this server. Memory, terms, checks and files work without it.") : t("No translation model for this language pair is installed."));
    const terms = help?.terms ?? [];
    reconcile(
      termList,
      terms.filter((x, i) => terms.findIndex((y) => y.source === x.source && y.target === x.target) === i),
      (x) => x.id || `${x.source}:${x.target}`,
      () => {
        const el = h("button", { class: "tr-termrow", attrs: { type: "button" } }, h("span"), h("span"), h("span", { class: "badge badge--danger" }));
        el.addEventListener("mousedown", (e) => e.preventDefault());
        el.addEventListener("click", () => insertAtCaret(el.children[1]?.textContent ?? ""));
        return el;
      },
      (el, x) => {
        const [a, b, c] = Array.from(el.children) as [HTMLElement, HTMLElement, HTMLElement];
        setText(a, x.source);
        setText(b, x.target);
        setText(c, t("Not to be used"));
        c.hidden = x.status !== "forbidden";
        setAttr(el, "title", x.note || x.definition || null);
        el.disabled = !ok || x.status === "forbidden";
      },
    );
    termEmpty.hidden = terms.length > 0 || !help;
    termBtn.hidden = !canEdit();
    noteArea.disabled = !s || !canEdit();
    if (document.activeElement !== noteArea && noteArea.value !== (s?.note ?? "")) noteArea.value = s?.note ?? "";
    setText(facts, s ? [segLabel(s.state), originLabel(s.origin, s.score), s.locked ? t("Locked") : "", s.solo ? t("Translated separately") : ""].filter(Boolean).join(" · ") : "");
  };

  const apply = (i: number, next: Segment) => {
    const untouched = area.value === segs[i]?.target;
    segs[i] = next;
    if (i === active) {
      if ((document.activeElement !== area || untouched) && area.value !== next.target) {
        area.value = next.target;
        autosize();
      }
      setAttr(area, "readonly", editable(next) ? null : "");
      paintSide();
    }
    list.patch(i);
    if (i === active) paintMissing();
    paintCounts();
  };

  const flush = (id: string): void => {
    if (flying.has(id)) return;
    const body = waiting.get(id);
    const i = index.get(id);
    if (!body || i === undefined || !jobId) return;
    waiting.delete(id);
    const sent = send(id, i, body).finally(() => {
      flying.delete(id);
      if (waiting.has(id) && !failed.has(id)) flush(id);
    });
    flying.set(id, sent);
  };

  const showFilled = (filled: Segment[], prior: unknown[]) => {
    const [id, code, mine] = [jobId, lang, run.signal];
    for (const s of filled) {
      const i = index.get(s.id);
      if (i !== undefined && !waiting.has(s.id) && !flying.has(s.id)) apply(i, s);
    }
    toast({
      id: "tr-repeat",
      message: plural(filled.length, "{count} repeated segment filled in", "{count} repeated segments filled in"),
      action: {
        label: t("Undo"),
        run: () => {
          ownSave = performance.now();
          void api.restore(id, code, prior, Object.fromEntries(filled.map((s) => [s.id, s.updated_at]))).then(() => (mine.aborted ? undefined : refresh()), engine.reportError);
        },
      },
    });
  };

  const send = async (id: string, i: number, change: SegmentChange): Promise<void> => {
    const mine = run.signal;
    ownSave = performance.now();
    try {
      const { segment: saved, page, filled, prior } = await api.saveSegment(jobId, lang, id, { ...change, ...(forced.has(id) ? {} : { updated_at: segs[i]?.updated_at ?? 0 }) });
      forced.delete(id);
      clash.delete(id);
      if (mine.aborted) return;
      if (page === "kept" && change.target) {
        const s = saved.target;
        toast({ id: "tr-kept", tone: "warning", message: t("Someone typed in the translated page. Your text is saved here, and the page keeps theirs."), action: { label: t("Use my text"), run: () => {
          waiting.set(id, { target: s, state: saved.state, ...waiting.get(id), replace: true });
          flush(id);
        } } });
      }
      ownSave = performance.now();
      failed.delete(id);
      const cur = segs[index.get(id) ?? -1];
      const later = waiting.get(id);
      const typing = active === index.get(id) && draftTimer !== undefined && area.value !== saved.target;
      if (cur) apply(index.get(id) as number, later || typing ? { ...saved, target: cur.target, state: cur.state, ...later } : saved);
      if (filled?.length) showFilled(filled, prior ?? []);
      if (target && saved.target && target.state === "new") void api.job(jobId).then((j) => !mine.aborted && take(j), () => undefined);
    } catch (e) {
      if (mine.aborted) return;
      failed.add(id);
      if (!waiting.has(id)) waiting.set(id, change);
      else waiting.set(id, { ...change, ...waiting.get(id) });
      list.patch(i);
      const conflict = e instanceof ApiError && e.code === "segment_changed";
      if (conflict) clash.add(id);
      const again = () => {
        if (conflict) forced.add(id);
        flush(id);
      };
      if (needsProblemsFixed(e)) {
        waiting.delete(id);
        failed.delete(id);
        refused(e);
        void refresh();
        return;
      }
      toast({
        id: "tr-save",
        tone: "danger",
        message: conflict ? t("Someone else changed this segment. Your text is still here.") : errorMessage(e),
        action: conflict ? { label: t("Use my text"), run: again } : { label: t("Try again"), run: again },
      });
      if (!(e instanceof ApiError && (e.code === "network" || e.code === "timeout" || e.status >= 500 || conflict))) {
        waiting.delete(id);
        failed.delete(id);
        void refresh();
      }
    }
  };

  const change = (i: number, body: SegmentChange) => {
    const s = segs[i];
    if (!s) return;
    waiting.set(s.id, { ...waiting.get(s.id), ...body });
    const next = { ...s, ...body };
    if (body.target !== undefined && body.target !== s.target) {
      next.origin = body.target ? (body.origin ?? "person") : "";
      next.score = body.score ?? 0;
    }
    if (body.target === "") next.state = "new";
    if (next.state !== "new" && next.state !== "draft") delete next.before;
    apply(i, next);
    if (body.target !== undefined && findings.has(s.id)) {
      findings.delete(s.id);
      list.patch(i);
      paintSide();
    }
    flush(s.id);
  };

  const from = (): SegmentChange => (placed && placed.target === area.value ? { origin: placed.origin, score: placed.score } : {});

  const keepDraft = () => {
    clearTimeout(draftTimer);
    draftTimer = undefined;
    const s = at();
    if (s && editable(s) && area.value !== s.target) change(active, { target: area.value, state: area.value.trim() ? "draft" : "new", ...from() });
  };

  area.addEventListener("input", () => {
    autosize();
    paintMissing();
    const has = !!area.value.trim();
    if (confirmBtn.disabled === has) paintSide();
    clearTimeout(draftTimer);
    draftTimer = setTimeout(keepDraft, DRAFT_MS);
  });
  area.addEventListener("blur", keepDraft);

  const loadHints = async (i: number): Promise<void> => {
    const s = segs[i];
    if (!s || hints.has(s.id)) return;
    const mine = run.signal;
    try {
      const r = await api.suggest(jobId, lang, s.id, mine);
      if (mine.aborted) return;
      hints.set(s.id, { matches: r.matches, machine: [], terms: placeTerms(s.source, r.terms) });
    } catch {
      if (mine.aborted) return;
      hints.set(s.id, { matches: [], machine: [], terms: [] });
    }
    if (i === active) {
      list.patch(i);
      paintMissing();
      paintSide();
    }
  };

  const activate = (i: number, focus: boolean, centre = false) => {
    const s = segs[i];
    if (!s) return;
    if (i !== active) {
      keepDraft();
      const was = active;
      active = i;
      placed = null;
      list.pin(i);
      if (list.position(i) < 0) applyOrder();
      list.reveal(i, centre);
      if (was >= 0) list.patch(was);
      area.value = s.target;
      area.lang = lang;
      area.dir = direction(lang);
      setAttr(area, "readonly", editable(s) ? null : "");
      list.patch(i);
      autosize();
      list.reveal(i, centre);
      paintMissing();
      paintSide();
      clearTimeout(hintTimer);
      hintTimer = setTimeout(() => {
        void loadHints(i).then(() => {
          const place = list.position(i);
          const next = list.items()[place + 1];
          if (i === active && next !== undefined) void loadHints(next);
        });
      }, hints.has(s.id) ? 0 : 90);
    }
    if (focus) {
      area.focus({ preventScroll: true });
      area.setSelectionRange(area.value.length, area.value.length);
    }
  };

  const step = (from: number, by: 1 | -1, open: boolean, skip = ""): number => {
    const items = list.items();
    for (let k = list.position(from) + by; k >= 0 && k < items.length; k += by) {
      const i = items[k] as number;
      const s = segs[i];
      if (!open || (s && !s.locked && !(skip && s.source === skip && !s.solo && !s.target) && (s.state === "new" || s.state === "draft"))) return i;
    }
    return -1;
  };

  const advance = () => {
    const s = at();
    const next = step(active, 1, true, s && !s.solo && job && job.repeats !== "off" ? s.source : "");
    const to = next >= 0 ? next : step(active, 1, false);
    if (to >= 0) activate(to, true);
    else area.focus({ preventScroll: true });
  };

  const settle = (state: SegState) => {
    const s = at();
    if (!s || !editable(s) || !area.value.trim()) return;
    const lost = missingTags(s.source, area.value);
    clearTimeout(draftTimer);
    draftTimer = undefined;
    if (area.value !== s.target || s.state !== state || s.before) change(active, { target: area.value, state, ...from() });
    if (lost.length) toast({ id: "tr-tags", tone: "warning", message: plural(lost.length, "Confirmed without the placeholder {tags}", "Confirmed without the placeholders {tags}", { tags: lost.join(" ") }) });
    advance();
  };

  const insertText = (text: string) => {
    if (!editable(at()) || !text) return;
    area.focus({ preventScroll: true });
    area.select();
    if (!document.execCommand("insertText", false, text)) {
      area.value = text;
      area.dispatchEvent(new Event("input"));
    }
  };
  const hintsOf = (s: Segment | undefined): Suggestion[] => {
    const x = s ? hints.get(s.id) : undefined;
    return x ? [...x.matches, ...x.machine] : [];
  };
  const useHint = (n: number) => {
    const m = hintsOf(at())[n];
    if (!m) return;
    insertText(m.target);
    placed = m;
  };
  const insertAtCaret = (text: string) => {
    if (!editable(at()) || !text) return;
    area.focus({ preventScroll: true });
    if (!document.execCommand("insertText", false, text)) {
      area.setRangeText(text, area.selectionStart, area.selectionEnd, "end");
      area.dispatchEvent(new Event("input"));
    }
  };

  scroller.addEventListener("click", (e) => {
    const el = e.target as HTMLElement;
    const row = el.closest<HTMLElement>(".tr-row");
    const i = index.get(row?.dataset.id ?? "");
    if (i === undefined) return;
    const tag = el.closest<HTMLElement>("button.tr-tag")?.dataset.tag;
    if (tag) {
      insertAtCaret(tag);
      return;
    }
    if (i === active) {
      if (!el.closest(".tr-row__source")) area.focus({ preventScroll: true });
      return;
    }
    if (getSelection()?.isCollapsed === false && el.closest(".tr-row__source")) return;
    activate(i, true);
  });
  scroller.addEventListener("contextmenu", (e) => {
    const row = (e.target as HTMLElement).closest<HTMLElement>(".tr-row");
    const i = index.get(row?.dataset.id ?? "");
    if (i === undefined || !row || e.target === area) return;
    e.preventDefault();
    activate(i, false);
    const s = at();
    if (!s) return;
    const entries: MenuEntry[] = [];
    const cmd = (id: string, icon: IconName) => {
      const c = engine.commands.get(id);
      if (c && c.enabled?.() !== false) entries.push({ label: c.label(), icon, hint: engine.keymap.chordFor(id)?.join(" ") ?? "", run: () => void engine.commands.run(id) });
    };
    cmd("translate.confirm", "check");
    cmd("translate.approve", "check");
    cmd("translate.copySource", "copy");
    cmd("translate.machine", "translate");
    cmd("translate.addTerm", "plus");
    cmd("translate.lookup", "search");
    cmd("translate.lock", "lock");
    if (canSolo()) entries.push({ label: t("Translate this one separately"), icon: "copy", checked: !!s.solo, run: solo });
    const own = ownerOf(s);
    if (own && target?.leads && job?.can_manage) {
      const last = segs.findLast((x) => x.share === own.id);
      entries.push({ kind: "separator" }, { kind: "heading", label: t("From here to the end of this part") });
      for (const x of target.parts) if (x.id !== own.id) entries.push({ label: t("Give to {name}", { name: nameOf(people.get(x.user_id)) }), icon: "user", run: () => void api.part(jobId, lang, x.id, { from: s.id, to: last?.id ?? s.id }).then((j) => { take(j); void refresh(); }, engine.reportError) });
      entries.push({ kind: "separator" });
    }
    entries.push({ label: t("Open the source page"), icon: "page", run: () => openPage(s, "source_page") }, { label: t("Open the translated page"), icon: "page", run: () => openPage(s, "target_page") });
    openMenu(row.querySelector<HTMLElement>(".tr-row__side") ?? row, entries, { align: "end", label: t("Segment") });
  });

  const openPage = (s: Segment | undefined, which: "source_page" | "target_page") => {
    const p = target?.pages.find((x) => x.target_page === s?.page) ?? target?.pages[0];
    if (p) engine.openPage(p[which]);
  };

  const refresh = async (): Promise<void> => {
    if (!jobId) return;
    const mine = run.signal;
    const next: Segment[] = [];
    let total = 1;
    try {
      while (next.length < total) {
        const r = await api.segments(jobId, lang, next.length, CHUNK, mine);
        if (mine.aborted) return;
        total = r.total;
        next.push(...r.segments);
        if (!r.segments.length) break;
      }
    } catch (e) {
      if (!mine.aborted && gone(e)) leave();
      return;
    }
    const activeId = at()?.id;
    const unmoved = next.length === segs.length && next.every((s, i) => s.id === segs[i]?.id);
    if (unmoved) {
      next.forEach((s, i) => {
        const cur = segs[i] as Segment;
        if (s.updated_at === cur.updated_at && s.source === cur.source && s.before === cur.before && s.share === cur.share) return;
        if (waiting.has(s.id) || flying.has(s.id)) return;
        if (s.source !== cur.source) hints.delete(s.id);
        const typing = i === active && draftTimer !== undefined;
        apply(i, typing ? { ...s, target: cur.target, state: cur.state, updated_at: cur.updated_at } : s);
      });
      countSame();
      paintCounts();
      return;
    }
    keepDraft();
    segs = next;
    index = new Map(segs.map((s, i) => [s.id, i]));
    countSame();
    active = activeId ? (index.get(activeId) ?? -1) : -1;
    list.pin(active);
    applyOrder();
    list.patchAll();
    if (active < 0) area.remove();
    paintSide();
    paintCounts();
  };

  const load = async () => {
    const mine = run.signal;
    loading = true;
    try {
      const j = await api.job(jobId);
      if (mine.aborted) return;
      job = j;
      target = j.targets.find((x) => x.lang === lang) ?? null;
      if (!target) {
        leave();
        return;
      }
      const me = engine.state.get("me")?.user.id;
      part = target.leads ? "" : (target.parts.find((x) => x.user_id === me && x.state === "open")?.id ?? "");
      if (target.parts.length)
        void peopleOf(engine, j.workspace_id).then((m) => {
          people = m;
          if (!mine.aborted) paintParts();
        }, () => undefined);
      paintHead();
      let total = 1;
      while (segs.length < total) {
        const r = await api.segments(jobId, lang, segs.length, CHUNK, mine);
        if (mine.aborted) return;
        const first = segs.length === 0;
        for (const s of r.segments) {
          index.set(s.id, segs.length);
          segs.push(s);
        }
        total = r.total;
        if (!r.segments.length) break;
        applyOrder();
        if (first) {
          const open = segs.findIndex((s) => wanted(s) && !s.locked && (s.state === "new" || s.state === "draft"));
          activate(Math.max(0, open < 0 ? segs.findIndex(wanted) : open), !matchMedia("(hover: none)").matches, true);
        }
        await new Promise((r2) => requestAnimationFrame(r2));
      }
    } catch (e) {
      if (mine.aborted) return;
      if (gone(e)) leave();
      engine.reportError(e);
    } finally {
      if (!mine.aborted) {
        loading = false;
        countSame();
        applyOrder();
        list.patchAll();
        paintCounts();
        paintSide();
      }
    }
  };

  const leave = () => engine.navigate({ name: "translations", at: "" }, { replace: true });

  const reset = () => {
    keepDraft();
    const [oldJob, oldLang] = [jobId, lang];
    for (const [id, body] of waiting) if (!clash.has(id)) void (flying.get(id) ?? Promise.resolve()).then(() => api.saveSegment(oldJob, oldLang, id, body)).catch(engine.reportError);
    run.abort();
    run = new AbortController();
    for (const x of [draftTimer, hintTimer, reloadTimer, taskTimer]) clearTimeout(x);
    draftTimer = undefined;
    area.remove();
    segs = [];
    index = new Map();
    active = -1;
    list.pin(-1);
    list.setOrder([]);
    findings = new Map();
    checked = false;
    same = new Map();
    lookup.reset();
    hints.clear();
    failed.clear();
    waiting.clear();
    flying.clear();
    forced.clear();
    clash.clear();
    filter = "all";
    part = "";
    parts.paint(null, people, "");
    search.value = "";
    job = null;
    target = null;
    jobId = lang = "";
    scroller.scrollTop = 0;
  };

  const troubled = () => [...findings.values()].filter((l) => openOnly(l).length > 0).length;
  const recheck = async (): Promise<boolean> => {
    const mine = run.signal;
    const found = await api.check(jobId, lang);
    if (mine.aborted) return false;
    checked = true;
    findings = new Map();
    for (const f of found) {
      const l = findings.get(f.id);
      if (l) l.push(f);
      else findings.set(f.id, [f]);
    }
    list.patchAll();
    paintMissing();
    paintSide();
    paintCounts();
    return true;
  };
  const refused = (e: unknown) => {
    const left = needsProblemsFixed(e);
    if (!left) {
      engine.reportError(e);
      return;
    }
    void recheck().then((ok) => ok && setFilter("problems"), () => undefined);
    toast({ id: "tr-state", tone: "warning", message: plural(left, "Not approved: {count} segment has an open problem. Fix it, or accept it with a reason.", "Not approved: {count} segments have open problems. Fix them, or accept each with a reason.") });
  };
  const check = async () => {
    if (!jobId) return;
    keepDraft();
    checkBtn.disabled = true;
    try {
      if (!(await recheck())) return;
      const n = troubled();
      if (n) setFilter("problems");
      else if (filter === "problems") setFilter("all");
      toast({ id: "tr-check", tone: n ? "warning" : "success", message: n ? plural(n, "{count} segment has a problem", "{count} segments have a problem") : t("No problems found") });
    } catch (e) {
      engine.reportError(e);
    } finally {
      checkBtn.disabled = false;
    }
  };

  const fill = (body: { memory: boolean; machine: boolean }) => {
    keepDraft();
    api.pretranslate(jobId, lang, body).then((task) => {
      if (!target) return;
      target = { ...target, task };
      paintTask();
    }, engine.reportError);
  };
  menuButton(
    fillBtn,
    () => [
      { label: t("From the memory"), icon: "restore", run: () => fill({ memory: true, machine: false }) },
      ...(worker?.ready ? [{ label: t("From the memory, then by machine"), icon: "translate" as const, run: () => fill({ memory: true, machine: true }) }] : []),
      ...(!worker?.ready ? [{ label: t("Set up machine translation"), icon: "settings" as const, run: () => engine.openOverlay("workspace", "translation") }] : []),
    ],
    { align: "end", label: t("Fill in") },
  );
  taskStop.addEventListener("click", () => void api.stop(jobId, lang).then(() => api.job(jobId)).then(take, engine.reportError));
  checkBtn.addEventListener("click", () => void check());
  menuButton(
    filesBtn,
    () => [
      {
        label: t("Save the translated file"),
        icon: "download",
        run: () => {
          keepDraft();
          if (job) void Promise.allSettled([...flying.values()]).then(() => job && openDelivery(engine, job, lang));
        },
      },
      { label: t("Export the list of problems"), icon: "table", run: () => void recheck().then((ok) => ok && job && saveProblems(job, lang, segs, findings), engine.reportError) },
      { kind: "separator" },
      { label: t("Export XLIFF"), icon: "download", run: () => void saveFile(api.xliffUrl(jobId, lang), `${job?.title || "translation"}.${lang}.xlf`).catch(engine.reportError) },
      ...(canEdit()
        ? [
            {
              label: t("Import XLIFF"),
              icon: "upload" as const,
              run: () =>
                void chooseFiles(".xlf,.xliff,.xml", false).then(async ([file]) => {
                  if (!file) return;
                  try {
                    const r = await api.xliffIn(jobId, lang, file);
                    importedMessage(r);
                    await refresh();
                  } catch (e) {
                    engine.reportError(e);
                  }
                }),
            },
          ]
        : []),
    ],
    { align: "end", label: t("Files") },
  );
  const moveTo = (state: Target["state"]) => {
    keepDraft();
    api.updateTarget(jobId, lang, { state }).then((j) => {
      take(j);
      void refresh();
    }, (e: unknown) => {
      if (e instanceof ApiError && e.code === "not_ready") {
        toast({ id: "tr-state", tone: "warning", message: plural(Number(e.data.left ?? 0), "{count} segment is not translated yet", "{count} segments are not translated yet") });
        setFilter("open");
      } else refused(e);
    });
  };
  menuButton(stateBtn, () => (target ? stateEntries(target, moveTo) : []), { align: "end", label: t("State") });
  menuButton(
    moreBtn,
    () => {
      if (!job || !target) return [];
      const entries: MenuEntry[] = [
        { label: t("Open the source page"), icon: "page", run: () => openPage(at(), "source_page") },
        { label: t("Open the translated page"), icon: "page", run: () => openPage(at(), "target_page") },
        { label: t("Word count"), icon: "hash", run: count },
        ...(at() ? [{ label: t("Earlier versions"), icon: "restore" as const, run: earlier }] : []),
      ];
      if (job.can_manage) {
        const now = job.repeats;
        const names: [Repeats, string][] = [["forward", t("Fill in the ones that follow")], ["all", t("Fill in all of them")], ["off", t("Do not fill in")]];
        entries.push({ kind: "heading", label: t("Repeated segments") }, ...names.map(([repeats, label]) => ({ label, checked: now === repeats, run: () => void api.update(jobId, { repeats }).then(take, engine.reportError) })), { kind: "separator" });
        const strict = !!job.strict;
        entries.push({ label: t("Approve only without open problems"), checked: strict, run: () => void api.update(jobId, { strict: !strict }).then(take, engine.reportError) }, { kind: "separator" });
      }
      if (target.can_approve && canEdit()) {
        entries.push({
          label: t("Approve everything translated"),
          icon: "check",
          run: () =>
            void confirmDialog({ title: t("Approve everything translated?"), body: t("Every segment that is translated or reviewed becomes approved and goes into the memory."), confirm: t("Approve") }).then((ok) => {
              if (ok) api.approve(jobId, lang).then(() => refresh(), refused);
            }),
        });
      }
      return [...entries, ...targetEntries(engine, moreBtn, job, target, take, leave)];
    },
    { align: "end", label: t("More actions") },
  );

  confirmBtn.addEventListener("click", () => settle("translated"));
  reviewBtn.addEventListener("click", () => settle("reviewed"));
  approveBtn.addEventListener("click", () => settle("approved"));
  const lock = () => {
    const s = at();
    if (!s || !canEdit()) return;
    keepDraft();
    change(active, { locked: !s.locked });
  };
  lockBtn.addEventListener("click", lock);
  const canSolo = () => {
    const s = at();
    return !!s && canEdit() && (twice(s) || !!s.solo);
  };
  const solo = () => {
    const s = at();
    if (!s || !canSolo()) return;
    keepDraft();
    change(active, { solo: !s.solo });
  };
  const earlier = () => {
    const s = at();
    if (!s || !job) return;
    keepDraft();
    openHistory(engine, job, lang, s, editable(s) ? (text) => {
      if (at()?.id === s.id) change(active, { target: text, state: "draft" });
    } : null);
  };
  const count = () => {
    if (!job) return;
    keepDraft();
    openAnalysis(engine, job, lang);
  };
  const saveNote = () => {
    const s = at();
    if (s && canEdit() && noteArea.value.trim() !== s.note) change(active, { note: noteArea.value.trim() });
  };
  noteArea.addEventListener("change", saveNote);
  let searchTimer: ReturnType<typeof setTimeout> | undefined;
  search.addEventListener("input", () => {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(() => {
      applyOrder();
      paintCounts();
    }, 120);
  });
  search.addEventListener("keydown", (e) => {
    if (e.key !== "Enter" && e.key !== "ArrowDown") return;
    const first = list.items()[0];
    if (first !== undefined) activate(first, true);
    e.preventDefault();
  });

  const machine = async () => {
    const s = at();
    const i = active;
    if (!s || !worker?.ready || !editable(s)) return;
    machineBtn.disabled = true;
    const mine = run.signal;
    try {
      const r = await api.machine(jobId, lang, s.id, mine);
      if (mine.aborted) return;
      const cur = hints.get(s.id) ?? { matches: [], machine: [], terms: [] };
      hints.set(s.id, { ...cur, machine: r.matches });
      if (i === active) {
        paintSide();
        if (!area.value.trim() && r.matches[0]) useHint(hintsOf(s).indexOf(r.matches[0]));
      }
    } catch (e) {
      if (!mine.aborted) engine.reportError(e);
    } finally {
      machineBtn.disabled = false;
    }
  };
  machineBtn.addEventListener("click", () => void machine());
  const term = () => {
    const s = at();
    if (!s || !job || !canEdit()) return;
    const picked = getSelection()?.toString().trim() ?? "";
    const chosen = area.value.slice(area.selectionStart, area.selectionEnd).trim();
    const source = picked && s.source.includes(picked) ? picked : "";
    openTermDialog(engine, job.workspace_id, { source, target: chosen, src: job.src, tgt: lang }, () => {
      hints.delete(s.id);
      void loadHints(active);
    });
  };
  termBtn.addEventListener("click", term);

  engine.state.watch("translation", (e) => {
    if (!e || e.type !== "translation" || !jobId || !target?.pages.some((p) => p.target_page === e.page_id || p.source_page === e.page_id)) return;
    if (performance.now() - ownSave < 1500) return;
    clearTimeout(reloadTimer);
    const mine = run.signal;
    reloadTimer = setTimeout(() => {
      void api.job(jobId).then((j) => !mine.aborted && take(j), () => undefined);
      void refresh();
    }, 600);
  });
  engine.state.watch("me", () => {
    if (!jobId) return;
    paintHead();
    paintSide();
  });
  engine.state.watch("live", (s) => {
    if (s !== "live") return;
    for (const id of [...waiting.keys()]) flush(id);
  });
  addEventListener("pagehide", () => {
    const s = at();
    if (s && editable(s) && area.value !== s.target) api.saveLeaving(jobId, lang, s.id, { target: area.value, state: area.value.trim() ? "draft" : "new", ...(forced.has(s.id) ? {} : { updated_at: s.updated_at }) });
  });

  return {
    open(id, code) {
      if (id === jobId && code === lang) {
        root.hidden = false;
        list.render();
        return;
      }
      reset();
      jobId = id;
      lang = code;
      root.hidden = false;
      setText(title, "");
      setText(pair, "");
      access.hidden = true;
      void api.worker().then((w) => {
        worker = w;
        paintSide();
      }, () => undefined);
      void load();
    },
    close() {
      root.hidden = true;
      reset();
    },
    active: () => !root.hidden && active >= 0,
    editing: () => document.activeElement === area,
    can: (what) => {
      const s = at();
      if (what === "lock") return !!s && canEdit();
      if (what === "solo") return canSolo();
      if (what === "machine") return editable(s) && !!worker?.ready;
      if (what === "approve") return editable(s) && !!target?.can_approve;
      return editable(s);
    },
    confirm: () => settle("translated"),
    mark: settle,
    move: (by) => {
      const to = active < 0 ? (list.items()[0] ?? -1) : step(active, by, false);
      if (to >= 0) activate(to, true);
    },
    nextOpen: () => {
      const to = step(active, 1, true);
      if (to >= 0) activate(to, true);
      else toast({ id: "tr-open", message: t("Nothing is left to do after this segment.") });
    },
    insert: (n) => useHint(n - 1),
    copySource: () => insertText(at()?.source ?? ""),
    nextTag: () => {
      const s = at();
      const tag = s ? missingTags(s.source, area.value)[0] : undefined;
      if (tag) insertAtCaret(tag);
    },
    lock,
    note: () => noteArea.focus(),
    machine: () => void machine(),
    term,
    lookup: () => {
      const picked = document.activeElement === area ? area.value.slice(area.selectionStart, area.selectionEnd) : (getSelection()?.toString() ?? "");
      const words = picked.replace(/\{\d{1,6}\}/g, "").trim();
      lookup.find(words.length <= 200 && at()?.source.replace(/\{\d{1,6}\}/g, "").includes(words) ? words : "");
    },
    solo,
    count,
    find: () => {
      search.focus();
      search.select();
    },
    check: () => void check(),
  };
}
