import type { Engine } from "../../engine";
import { ApiError, request, upload } from "../../engine/api";

export type SegState = "new" | "draft" | "translated" | "reviewed" | "approved";
export type TargetState = "new" | "translating" | "review" | "approved";
export type Origin = "" | "machine" | "memory" | "person" | "import" | "repeat";
export type Repeats = "off" | "forward" | "all";

export const SEG_STATES: readonly SegState[] = ["new", "draft", "translated", "reviewed", "approved"];
export const TARGET_STATES: readonly TargetState[] = ["new", "translating", "review", "approved"];

export type Progress = Record<SegState, number> & { total: number; changed: number; words: number; done_words: number };

export interface Part {
  id: string;
  user_id: string;
  due_at: number;
  state: "open" | "done";
  segments: number;
  words: number;
  left: number;
  done_words: number;
}

export interface Team {
  lang: string;
  people: string[];
  reviewer: string;
}

export interface Project {
  id: string;
  workspace_id: string;
  name: string;
  note: string;
  src: string;
  teams: Team[];
  due_at: number;
  closed_at: number;
  can_manage: boolean;
  jobs: number;
  words: number;
  done_words: number;
  late: number;
  languages: { lang: string; jobs: number; words: number; done_words: number; states: Record<string, number>; late: number }[];
  people: { user_id: string; words: number; left_words: number; review_words: number; parts: number; next_due: number; late: number }[];
}

export interface PageRef {
  source_page: string;
  target_page: string;
  title: string;
  target_title: string;
  access: string;
  progress: Progress;
}

export interface Task {
  id: string;
  kind: string;
  state: string;
  done: number;
  total: number;
  error?: string;
}

export interface Target {
  lang: string;
  state: TargetState;
  assignee: string;
  reviewer: string;
  due_at: number;
  updated_at: number;
  pages: PageRef[];
  progress: Progress;
  task?: Task;
  can_edit: boolean;
  can_approve: boolean;
  leads: boolean;
  parts: Part[];
}

export interface Job {
  id: string;
  workspace_id: string;
  title: string;
  source_kind: "page" | "import";
  format: string;
  src: string;
  state: TargetState;
  note: string;
  share_memory: boolean;
  repeats: Repeats;
  strict: boolean;
  file?: string;
  kept?: string;
  project_id?: string;
  created_at: number;
  created_by: string;
  updated_at: number;
  can_manage: boolean;
  targets: Target[];
}

export interface Tag {
  n: number;
  kind: string;
  name?: string;
}

export interface Segment {
  id: string;
  page: string;
  source: string;
  target: string;
  state: SegState;
  origin: Origin;
  score: number;
  note: string;
  locked: boolean;
  solo?: boolean;
  share?: string;
  before?: string;
  tags?: Tag[];
  updated_at: number;
}

export interface Suggestion {
  source: string;
  target: string;
  score: number;
  origin: "memory" | "machine";
  meta?: { who?: string; when?: string; document?: string };
}

export interface PhraseHit {
  source: string;
  target: string;
  start: number;
  end: number;
  meta?: { who?: string; when?: string; document?: string };
}

export interface Amount {
  segments: number;
  words: number;
  characters: number;
}

export interface Analysis {
  bands: Record<string, Amount>;
  total: Amount;
  pages: { source_page: string; title: string; bands: Record<string, Amount>; total: Amount }[];
}

export interface Term {
  id: string;
  source: string;
  target: string;
  src: string;
  tgt: string;
  status: "preferred" | "allowed" | "forbidden";
  note: string;
  definition: string;
  subject?: string;
}

export interface TermHit extends Term {
  start: number;
  end: number;
}

export interface Finding {
  id: string;
  rule: string;
  message: string;
  values?: string[] | null;
  accepted?: { reason: string; by: string; at: number };
}

export interface Earlier {
  target: string;
  state: SegState;
  origin: Origin;
  by: string;
  at: number;
}

export interface Delivery {
  name: string;
  format: string;
  original: boolean;
  open: number;
  changed: number;
  extra: number;
  left_out: string[];
  layout: boolean;
  notes: string[];
}

export interface Program {
  id: string;
  supported: boolean;
  installed: boolean;
  size: number;
}

export interface Programs {
  parts: Program[];
  task: { state: string; part: string; done: number; total: number; error?: string } | null;
  can_manage: boolean;
}

export interface Model {
  id: string;
  name: string;
  size: number;
  licence: string;
  pairs: string;
  installed: boolean;
}

export interface WorkerStatus {
  installed: boolean;
  ready: boolean;
  reason: string;
  can_manage: boolean;
  models: Model[];
  task: Task | null;
}

export interface ImportResult {
  read: number;
  added: number;
  merged: number;
  skipped: number;
  problems: string[] | null;
}

export interface NewJob {
  pages: string[];
  title?: string;
  src: string;
  targets: string[];
  assignee?: string;
  reviewer?: string;
  due_at?: number;
  note?: string;
  project_id?: string;
}

export type TargetChange = Partial<Pick<Target, "assignee" | "reviewer" | "due_at" | "state">> & { note?: string };
export type SegmentChange = Partial<Pick<Segment, "target" | "state" | "note" | "locked" | "solo" | "updated_at" | "origin" | "score">> & { replace?: boolean };

const ROOT = "/api/translation";
const enc = encodeURIComponent;

function query(values: Record<string, string | number | boolean | undefined>): string {
  const p = new URLSearchParams();
  for (const [k, v] of Object.entries(values)) if (v !== undefined && v !== "" && v !== false) p.set(k, String(v));
  const s = p.toString();
  return s ? `?${s}` : "";
}

export type TranslationApi = ReturnType<typeof translationApi>;

const clients = new WeakMap<Engine, TranslationApi>();

export function apiOf(engine: Engine): TranslationApi {
  let c = clients.get(engine);
  if (!c) clients.set(engine, (c = translationApi(engine)));
  return c;
}

export function placeTerms(text: string, hits: TermHit[]): TermHit[] {
  const at: number[] = [];
  let i = 0;
  let gap = -1;
  for (const c of text) {
    if (/\s/u.test(c)) {
      if (at.length && gap < 0) gap = i;
    } else {
      if (gap >= 0) at.push(gap);
      gap = -1;
      at.push(i);
    }
    i += c.length;
  }
  at.push(gap >= 0 ? gap : i);
  return hits.map((x) => ({ ...x, start: at[x.start] ?? 0, end: at[x.end] ?? 0 })).map((x) => ({ ...x, end: x.end > x.start && /\s/u.test(text[x.end - 1] ?? "") ? x.start + text.slice(x.start, x.end).trimEnd().length : x.end }));
}

function translationApi(engine: Engine) {
  const { get, post, patch, del } = engine.api.http;
  const target = (job: string, lang: string) => `${ROOT}/jobs/${enc(job)}/targets/${enc(lang)}`;
  const send = <T>(path: string, file: File) => {
    const form = new FormData();
    form.append("file", file, file.name);
    return upload<T>(fetch, path, form, 600000);
  };
  return {
    jobs: (q: { workspace_id?: string; page_id?: string }) => get<{ jobs: Job[] }>(`${ROOT}/jobs${query(q)}`).then((r) => r.jobs),
    job: (id: string) => get<{ job: Job }>(`${ROOT}/jobs/${enc(id)}`).then((r) => r.job),
    create: (body: NewJob) => request<{ job: Job }>(fetch, "POST", `${ROOT}/jobs`, body, 120000).then((r) => r.job),
    createFrom: (ws: string, file: File, body: Omit<NewJob, "pages">) =>
      send<{ job: Job; warnings?: string[] }>(`${ROOT}/jobs/import${query({ workspace_id: ws, title: body.title, src: body.src, targets: body.targets.join(","), assignee: body.assignee, reviewer: body.reviewer, due_at: body.due_at, note: body.note, project_id: body.project_id })}`, file),
    split: (id: string, lang: string, body: { people: { user_id: string; weight: number; due_at: number }[]; whole_pages: boolean }) => request<{ job: Job }>(fetch, "PUT", `${target(id, lang)}/parts`, body, 60000).then((r) => r.job),
    part: (id: string, lang: string, part: string, body: { user_id?: string; due_at?: number; state?: Part["state"]; from?: string; to?: string }) => patch<{ job: Job }>(`${target(id, lang)}/parts/${enc(part)}`, body).then((r) => r.job),
    projects: (ws: string) => request<{ projects: Project[] }>(fetch, "GET", `${ROOT}/projects${query({ workspace_id: ws })}`, undefined, 60000).then((r) => r.projects),
    saveProject: (id: string, body: Partial<Pick<Project, "workspace_id" | "name" | "note" | "src" | "teams" | "due_at">> & { closed?: boolean }) => (id ? patch<{ project: Project }>(`${ROOT}/projects/${enc(id)}`, body) : post<{ project: Project }>(`${ROOT}/projects`, body)).then((r) => r.project),
    removeProject: (id: string) => del(`${ROOT}/projects/${enc(id)}`),
    update: (id: string, body: { title?: string; note?: string; repeats?: Repeats; strict?: boolean; project_id?: string }) => patch<{ job: Job }>(`${ROOT}/jobs/${enc(id)}`, body).then((r) => r.job),
    remove: (id: string) => del(`${ROOT}/jobs/${enc(id)}`),
    addTarget: (id: string, lang: string) => request<{ job: Job }>(fetch, "POST", `${ROOT}/jobs/${enc(id)}/targets`, { lang }, 120000).then((r) => r.job),
    updateTarget: (id: string, lang: string, body: TargetChange) => patch<{ job: Job }>(target(id, lang), body).then((r) => r.job),
    removeTarget: (id: string, lang: string) => del(target(id, lang)),
    segments: (id: string, lang: string, from: number, count: number, cancel?: AbortSignal) =>
      request<{ segments: Segment[]; total: number }>(fetch, "GET", `${target(id, lang)}/segments${query({ from: from || "0", count })}`, undefined, 60000, cancel),
    saveSegment: (id: string, lang: string, sid: string, body: SegmentChange) => patch<{ segment: Segment; page: string; filled?: Segment[]; prior?: unknown[] }>(`${target(id, lang)}/segments/${enc(sid)}`, body),
    restore: (id: string, lang: string, prior: unknown[], wrote: Record<string, number>) => post(`${target(id, lang)}/restore`, { prior, wrote }),
    analysis: (id: string, lang: string, left: boolean) => request<{ analysis: Analysis }>(fetch, "GET", `${target(id, lang)}/analysis${query({ left: left ? "1" : "" })}`, undefined, 60000).then((r) => r.analysis),
    phrase: (ws: string, text: string, src: string, tgt: string) => get<{ matches: PhraseHit[] | null }>(`${ROOT}/memory/phrase${query({ workspace_id: ws, text, src, tgt, limit: 10 })}`).then((r) => r.matches ?? []),
    saveLeaving: (id: string, lang: string, sid: string, body: SegmentChange) =>
      void fetch(`${target(id, lang)}/segments/${enc(sid)}`, { method: "PATCH", keepalive: true, credentials: "same-origin", headers: { "Content-Type": "application/json", Accept: "application/json" }, body: JSON.stringify(body) }).catch(() => undefined),
    suggest: (id: string, lang: string, sid: string, cancel?: AbortSignal) =>
      request<{ matches: Suggestion[]; terms: TermHit[] }>(fetch, "GET", `${target(id, lang)}/segments/${enc(sid)}/suggest`, undefined, 30000, cancel),
    machine: (id: string, lang: string, sid: string, cancel?: AbortSignal) =>
      request<{ matches: Suggestion[] }>(fetch, "POST", `${target(id, lang)}/segments/${enc(sid)}/machine`, {}, 300000, cancel),
    pretranslate: (id: string, lang: string, body: { memory: boolean; machine: boolean }) => post<{ task: Task }>(`${target(id, lang)}/pretranslate`, body).then((r) => r.task),
    approve: (id: string, lang: string) => request<{ approved: number }>(fetch, "POST", `${target(id, lang)}/approve`, {}, 60000),
    stop: (id: string, lang: string) => del(`${target(id, lang)}/pretranslate`),
    check: (id: string, lang: string) => request<{ findings: Finding[] }>(fetch, "POST", `${target(id, lang)}/check`, {}, 60000).then((r) => r.findings),
    accept: (id: string, lang: string, sid: string, rule: string, reason: string) => post(`${target(id, lang)}/segments/${enc(sid)}/accept`, { rule, reason }),
    history: (id: string, lang: string, sid: string) => get<{ history: Earlier[] }>(`${target(id, lang)}/segments/${enc(sid)}/history`).then((r) => r.history),
    delivery: (id: string, lang: string, format: string) => request<{ delivery: Delivery }>(fetch, "GET", `${target(id, lang)}/file${query({ format, check: "1" })}`, undefined, 300000).then((r) => r.delivery),
    deliveryUrl: (id: string, lang: string, format: string) => `${target(id, lang)}/file${query({ format })}`,
    xliffUrl: (id: string, lang: string) => `${target(id, lang)}/xliff`,
    xliffIn: (id: string, lang: string, file: File) => send<{ result: ImportResult }>(`${target(id, lang)}/xliff`, file).then((r) => r.result),
    memory: (ws: string) => get<{ count: number }>(`${ROOT}/memory${query({ workspace_id: ws })}`),
    lookup: (ws: string, text: string, src: string, tgt: string) => get<{ matches: (Suggestion & { id?: string })[] }>(`${ROOT}/memory/lookup${query({ workspace_id: ws, text, src, tgt })}`).then((r) => r.matches),
    forget: (ws: string, id: string) => del(`${ROOT}/memory/${enc(id)}${query({ workspace_id: ws })}`),
    fileUrl: (ws: string, kind: "tmx" | "tbx") => `${ROOT}/${kind}${query({ workspace_id: ws })}`,
    fileIn: (ws: string, kind: "tmx" | "tbx" | "terms.csv", file: File, src: string, tgt: string) =>
      send<{ result: ImportResult }>(`${ROOT}/${kind}${query({ workspace_id: ws, src, tgt })}`, file).then((r) => r.result),
    terms: (ws: string, q: { src?: string; tgt?: string; search?: string; limit?: number; offset?: number }) => get<{ terms: Term[] }>(`${ROOT}/terms${query({ workspace_id: ws, ...q })}`).then((r) => r.terms),
    saveTerm: (ws: string, body: Partial<Term>) => post<{ term: Term }>(`${ROOT}/terms${query({ workspace_id: ws })}`, body).then((r) => r.term),
    removeTerm: (ws: string, id: string) => del(`${ROOT}/terms/${enc(id)}${query({ workspace_id: ws })}`),
    worker: () => get<WorkerStatus>(`${ROOT}/worker`),
    programs: () => get<{ programs: Programs }>(`${ROOT}/programs`).then((r) => r.programs),
    installProgram: (id: string) => post<{ programs: Programs }>(`${ROOT}/programs/${enc(id)}`).then((r) => r.programs),
    removeProgram: (id: string) => request<{ programs: Programs }>(fetch, "DELETE", `${ROOT}/programs/${enc(id)}`, undefined, 60000).then((r) => r.programs),
    installModel: (id: string) => post<{ task: Task }>(`${ROOT}/worker/models/${enc(id)}`),
    removeModel: (id: string) => del(`${ROOT}/worker/models/${enc(id)}`),
  };
}

export function gone(e: unknown): boolean {
  return e instanceof ApiError && (e.status === 404 || e.status === 403);
}
