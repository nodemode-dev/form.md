import type { Engine, Member } from "../../engine";
import { ApiError } from "../../engine/api";
import { formatDate } from "../../engine/format";
import { currentLang, plural, t } from "../../engine/i18n";
import { avatar, updateAvatar } from "../../ui/avatar";
import { confirmDialog, simpleDialog } from "../../ui/dialog";
import { h, setAttr, setText } from "../../ui/dom";
import { actions, button, chooseFiles } from "../../ui/form";
import { iconNode } from "../../ui/icons";
import { type MenuEntry, openMenu } from "../../ui/menu";
import { toast } from "../../ui/toast";
import { apiOf, type ImportResult, type Job, type Target, type TargetChange, type TargetState, TARGET_STATES } from "./api";
import { langName, languageSelect, targetLabel } from "./labels";
import { nameOf } from "./people";

export async function saveFile(url: string, name: string): Promise<void> {
  const res = await fetch(url, { credentials: "same-origin" });
  if (!res.ok) {
    const body = (await res.json().catch(() => null)) as { error?: { code?: string; message?: string } } | null;
    throw new ApiError(res.status, body?.error?.code ?? "http_error", body?.error?.message ?? `HTTP ${res.status}`);
  }
  download(URL.createObjectURL(await res.blob()), name);
}

function download(at: string, name: string): void {
  const a = h("a", { attrs: { href: at, download: name.replace(/[\\/:*?"<>|]+/g, "-") } });
  a.hidden = true;
  document.body.append(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(at), 60000);
}

export function saveCSV(rows: (string | number)[][], name: string): void {
  const cell = (v: string | number) => {
    const s = String(v);
    const safe = /^[=+\-@\t\r]/.test(s) ? `'${s}` : s;
    return /[",\n\r]/.test(safe) ? `"${safe.replace(/"/g, '""')}"` : safe;
  };
  download(URL.createObjectURL(new Blob([`\uFEFF${rows.map((r) => r.map(cell).join(",")).join("\r\n")}\r\n`], { type: "text/csv" })), name);
}

const CSV_COLUMNS = ["source", "target", "status", "note", "definition", "subject", "src", "tgt"] as const;

export async function saveTermsCSV(engine: Engine, ws: string, q: { src: string; tgt: string }): Promise<void> {
  const lines = [CSV_COLUMNS.join(",")];
  const cell = (v: string) => (/[",\n\r]/.test(v) ? `"${v.replace(/"/g, '""')}"` : v);
  for (let offset = 0; ; offset += 500) {
    const page = await apiOf(engine).terms(ws, { ...q, limit: 500, offset });
    for (const x of page) lines.push(CSV_COLUMNS.map((c) => cell(x[c] ?? "")).join(","));
    if (page.length < 500) break;
  }
  const at = URL.createObjectURL(new Blob([`\uFEFF${lines.join("\r\n")}\r\n`], { type: "text/csv" }));
  download(at, "terms.csv");
}

export function importedMessage(r: ImportResult): void {
  const problems = r.problems ?? [];
  toast({
    id: "tr-import",
    tone: problems.length ? "warning" : "success",
    message: `${t("Read {read}: {added} new, {merged} joined, {skipped} left out.", { read: r.read, added: r.added, merged: r.merged, skipped: r.skipped })}${problems[0] ? ` ${problems[0]}` : ""}`,
  });
}

export function importFile(engine: Engine, ws: string, kind: "tmx" | "tbx" | "terms.csv", after: () => void): void {
  const accept = { tmx: ".tmx,.xml", tbx: ".tbx,.xml", "terms.csv": ".csv,.txt" }[kind];
  void chooseFiles(accept, false).then(async ([file]) => {
    if (!file) return;
    const pair = kind === "terms.csv" ? await askPair() : { src: "", tgt: "" };
    if (!pair) return;
    try {
      importedMessage(await apiOf(engine).fileIn(ws, kind, file, pair.src, pair.tgt));
      after();
    } catch (e) {
      engine.reportError(e);
    }
  });
}

function askPair(): Promise<{ src: string; tgt: string } | null> {
  return new Promise((resolve) => {
    let out: { src: string; tgt: string } | null = null;
    simpleDialog(
      t("Languages in this file"),
      (body, close) => {
        const src = languageSelect("en");
        const tgt = languageSelect("de");
        const go = button(t("Import"), "primary", undefined, "submit");
        const cancel = button(t("Cancel"), "ghost");
        cancel.addEventListener("click", close);
        const form = h("form", { class: "form-grid" }, h("div", { class: "form-row" }, labelled(t("From"), src), labelled(t("Into"), tgt)), actions(cancel, go));
        form.addEventListener("submit", (e) => {
          e.preventDefault();
          out = { src: src.value, tgt: tgt.value };
          close();
        });
        body.append(form);
        return src;
      },
      () => resolve(out),
    );
  });
}

export function labelled(text: string, control: HTMLElement): HTMLLabelElement {
  return h("label", { class: "field" }, h("span", { class: "field__label", text }), control);
}

export function stateEntries(target: Target, go: (s: TargetState) => void): MenuEntry[] {
  return TARGET_STATES.filter((s) => s !== "approved" || target.can_approve).map((s) => ({ label: targetLabel(s), checked: target.state === s, run: () => target.state !== s && go(s) }));
}

export function pickPerson(engine: Engine, anchor: HTMLElement, ws: string, current: string, label: string, pick: (id: string) => void): void {
  void engine.collections.people(ws).then((people) => {
    openMenu(
      anchor,
      [
        { label: t("Nobody"), checked: !current, run: () => pick("") },
        ...people.filter((m) => !m.disabled).map((m) => ({ label: m.name || m.email, lead: avatar(m.name || m.email, m.color, false, m.avatar), checked: m.user_id === current, run: () => pick(m.user_id) })),
      ],
      { align: "end", label },
    );
  }, engine.reportError);
}

export function pickDue(anchor: HTMLElement, current: number, pick: (at: number) => void): void {
  void Promise.all([import("../database/panel"), import("../database/datepicker")]).then(([{ openPanel }, { datePicker }]) => {
    let chosen = current;
    openPanel(
      anchor,
      (panel) =>
        panel.append(
          datePicker({
            value: current ? { start: dayOf(current) } : null,
            allowEnd: false,
            allowTime: false,
            onChange: (v) => (chosen = v?.start ? endOfDay(v.start) : 0),
          }),
        ),
      { align: "end", label: t("Due"), onClose: () => chosen !== current && pick(chosen) },
    );
  });
}

export function numbers(n: number): string {
  return new Intl.NumberFormat(currentLang()).format(n);
}

export function whoText(target: Target, people: Map<string, Member>): string {
  if (target.state === "review" && target.reviewer) return nameOf(people.get(target.reviewer));
  if (target.parts.length) return [...new Set(target.parts.map((x) => nameOf(people.get(x.user_id))))].join(", ");
  return target.assignee ? nameOf(people.get(target.assignee)) : t("Nobody");
}

export function dayOf(ms: number): string {
  const d = new Date(ms);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}

export function endOfDay(day: string): number {
  const [y, m, d] = day.slice(0, 10).split("-").map(Number);
  return y && m && d ? new Date(y, m - 1, d, 23, 59, 0).getTime() : 0;
}

export function targetEntries(engine: Engine, anchor: HTMLElement, job: Job, target: Target, done: (j: Job) => void, removed: () => void): MenuEntry[] {
  if (!job.can_manage) return [];
  const api = apiOf(engine);
  const set = (body: TargetChange) => void api.updateTarget(job.id, target.lang, body).then(done, engine.reportError);
  const later = (fn: () => void) => () => requestAnimationFrame(fn);
  const entries: MenuEntry[] = [
    { kind: "separator" },
    { label: t("Translator"), icon: "user", run: later(() => pickPerson(engine, anchor, job.workspace_id, target.assignee, t("Translator"), (assignee) => set({ assignee }))) },
    ...(target.leads ? [{ label: t("Split between translators"), icon: "users" as const, run: later(() => void import("./split").then((m) => m.openSplit(engine, job, target, done)).catch(engine.reportError)) }] : []),
    { label: t("Reviewer"), icon: "check", run: later(() => pickPerson(engine, anchor, job.workspace_id, target.reviewer, t("Reviewer"), (reviewer) => set({ reviewer }))) },
    { label: t("Due"), icon: "calendar", hint: target.due_at ? formatDate(target.due_at) : "", run: later(() => pickDue(anchor, target.due_at, (due_at) => set({ due_at }))) },
    { label: t("Add a language"), icon: "plus", run: later(() => addLanguage(engine, job, done)) },
    { label: t("Project"), icon: "board", run: later(() => pickProject(engine, anchor, job, done)) },
    { kind: "separator" },
  ];
  if (job.targets.length > 1) {
    entries.push({
      label: t("Remove {language}", { language: langName(target.lang) }),
      icon: "close",
      danger: true,
      run: () =>
        void confirmDialog({ title: t("Remove {language}?", { language: langName(target.lang) }), body: t("The segments go. The translated pages stay as ordinary pages."), confirm: t("Remove"), variant: "danger" }).then((ok) => {
          if (ok) api.removeTarget(job.id, target.lang).then(removed, engine.reportError);
        }),
    });
  }
  entries.push({
    label: t("Delete this translation"),
    icon: "trash",
    danger: true,
    run: () =>
      void confirmDialog({ title: t("Delete this translation?"), body: t("The segments of every language go. The translated pages stay as ordinary pages."), confirm: t("Delete"), variant: "danger" }).then((ok) => {
        if (ok) api.remove(job.id).then(removed, engine.reportError);
      }),
  });
  return entries;
}

function pickProject(engine: Engine, anchor: HTMLElement, job: Job, done: (j: Job) => void): void {
  const api = apiOf(engine);
  void api.projects(job.workspace_id).then((list) => {
    const put = (project_id: string) => void api.update(job.id, { project_id }).then(done, engine.reportError);
    const open = list.filter((x) => !x.closed_at || x.id === job.project_id);
    openMenu(anchor, [{ label: t("No project"), checked: !job.project_id, run: () => put("") }, ...open.map((x) => ({ label: x.name, checked: x.id === job.project_id, run: () => put(x.id) }))], { align: "end", label: t("Project") });
  }, engine.reportError);
}

function addLanguage(engine: Engine, job: Job, done: (j: Job) => void): void {
  simpleDialog(t("Add a language"), (body, close) => {
    const pick = languageSelect("", t("Choose a language"));
    for (const o of Array.from(pick.options)) o.disabled = o.value === job.src || job.targets.some((x) => x.lang === o.value);
    const go = button(t("Add"), "primary", undefined, "submit");
    const cancel = button(t("Cancel"), "ghost");
    cancel.addEventListener("click", close);
    const form = h("form", { class: "form-grid" }, labelled(t("Language"), pick), actions(cancel, go));
    form.addEventListener("submit", (e) => {
      e.preventDefault();
      if (!pick.value) return;
      go.disabled = true;
      apiOf(engine).addTarget(job.id, pick.value).then(
        (j) => {
          done(j);
          close();
        },
        (err: unknown) => {
          go.disabled = false;
          engine.reportError(err);
        },
      );
    });
    body.append(form);
    return pick;
  });
}

export function personCell(): HTMLElement {
  const face = avatar("", "");
  return h("span", { class: "person" }, face, h("span"));
}

export function paintPerson(el: HTMLElement, m: Member | undefined, none: string): void {
  const [face, name] = Array.from(el.children) as [HTMLElement, HTMLElement];
  face.hidden = !m;
  if (m) updateAvatar(face, m.name || m.email, m.color, m.avatar);
  setText(name, m ? m.name || m.email : none);
  setAttr(el, "data-none", m ? null : "true");
}

export function paintDue(el: HTMLElement, target: Target): void {
  setText(el, target.due_at ? formatDate(target.due_at) : "");
  setAttr(el, "data-late", target.due_at && target.due_at < Date.now() && target.state !== "approved" ? "true" : null);
}

export function noteLine(text: string, icon: Parameters<typeof iconNode>[0] = "info"): HTMLElement {
  return h("p", { class: "tr-note", attrs: { role: "note" } }, iconNode(icon), h("span", { text }));
}

export function changedLabel(n: number): string {
  return plural(n, "{count} source change", "{count} source changes");
}
