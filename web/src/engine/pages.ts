import { ApiError } from "./api";
import type { Client, MoveTarget, PageChanges } from "./client";
import { compareKeys, keyBetween } from "./order";
import type { Favorite, LiveEvent, Page, TagInfo, Teamspace } from "./types";

export type StoreChange =
  | { kind: "upsert"; page: Page; prev: Page | undefined }
  | { kind: "remove"; pages: Page[] }
  | { kind: "loaded"; workspaceId: string }
  | { kind: "favorites" }
  | { kind: "tags"; workspaceId: string }
  | { kind: "teams"; workspaceId: string }
  | { kind: "trash"; workspaceId: string };

interface Edit {
  values: PageChanges;
  inflight: PageChanges | null;
  timer: ReturnType<typeof setTimeout> | undefined;
  held?: boolean;
  tries?: number;
}

export interface TagCount {
  tag: string;
  count: number;
}

const DEBOUNCE_MS = 350;
const RETRY_MAX = 60_000;
const HELD_KEY = "formmd.pageEdits";

const slot = (workspaceId: string, parentId: string) => `${workspaceId}:${parentId}`;
const home = (p: Page) => slot(p.workspace_id, p.detached ? "" : p.parent_id);

export class PageStore {
  private pages = new Map<string, Page>();
  private byParent = new Map<string, Set<string>>();
  private sorted = new Map<string, Page[]>();
  private loadedWs = new Set<string>();
  private loading = new Map<string, Promise<void>>();
  private favs: { id: string; key: string }[] = [];
  private colors = new Map<string, Map<string, string>>();
  private tagList = new Map<string, TagCount[]>();
  private tagTimers = new Map<string, ReturnType<typeof setTimeout>>();
  private teams = new Map<string, Teamspace[]>();
  private edits = new Map<string, Edit>();
  private listeners = new Set<(c: StoreChange) => void>();

  constructor(
    private readonly api: Client,
    private readonly onError: (e: unknown) => void,
  ) {}

  subscribe(fn: (c: StoreChange) => void): () => void {
    this.listeners.add(fn);
    return () => this.listeners.delete(fn);
  }

  private emit(c: StoreChange): void {
    for (const fn of [...this.listeners]) {
      try {
        fn(c);
      } catch (e) {
        console.error(e);
      }
    }
  }

  get(id: string): Page | undefined {
    return this.pages.get(id);
  }

  isLoaded(workspaceId: string): boolean {
    return this.loadedWs.has(workspaceId);
  }

  loadedWorkspaces(): string[] {
    return [...this.loadedWs];
  }

  children(workspaceId: string, parentId: string): Page[] {
    const k = slot(workspaceId, parentId);
    let list = this.sorted.get(k);
    if (!list) {
      list = [...(this.byParent.get(k) ?? [])]
        .map((id) => this.pages.get(id))
        .filter((p): p is Page => p !== undefined && !p.is_template)
        .sort((a, b) => compareKeys(a.sort_key, b.sort_key) || compareKeys(a.id, b.id));
      this.sorted.set(k, list);
    }
    return list;
  }

  hasChildren(page: Page): boolean {
    return (this.byParent.get(slot(page.workspace_id, page.id))?.size ?? 0) > 0;
  }

  all(workspaceId: string): Page[] {
    const out: Page[] = [];
    for (const p of this.pages.values()) if (p.workspace_id === workspaceId && !p.row) out.push(p);
    return out;
  }

  ancestors(id: string): Page[] {
    const out: Page[] = [];
    const seen = new Set<string>();
    let p = this.pages.get(id);
    while (p?.parent_id && !seen.has(p.parent_id)) {
      seen.add(p.parent_id);
      const parent = this.pages.get(p.parent_id);
      if (!parent) break;
      out.unshift(parent);
      p = parent;
    }
    return out;
  }

  subtree(id: string): Page[] {
    const root = this.pages.get(id);
    if (!root) return [];
    const out: Page[] = [root];
    for (let i = 0; i < out.length; i++) {
      const cur = out[i];
      if (cur) out.push(...this.children(cur.workspace_id, cur.id));
    }
    return out;
  }

  private index(p: Page): void {
    if (p.row) return;
    const k = home(p);
    let set = this.byParent.get(k);
    if (!set) {
      set = new Set();
      this.byParent.set(k, set);
    }
    set.add(p.id);
    this.sorted.delete(k);
  }

  private unindex(p: Page): void {
    const k = home(p);
    this.byParent.get(k)?.delete(p.id);
    this.sorted.delete(k);
  }

  private withEdits(p: Page): Page {
    const e = this.edits.get(p.id);
    if (!e) return p;
    return { ...p, ...e.inflight, ...e.values };
  }

  private retag(workspaceId: string): void {
    if (!this.tagList.has(workspaceId)) return;
    clearTimeout(this.tagTimers.get(workspaceId));
    this.tagTimers.set(
      workspaceId,
      setTimeout(() => void this.loadTags(workspaceId).catch(this.onError), 600),
    );
  }

  private put(next: Page): void {
    const prev = this.pages.get(next.id);
    if (prev && prev.tags.join("\n") !== next.tags.join("\n")) this.retag(next.workspace_id);
    if (prev?.detached && next.detached === undefined && prev.parent_id === next.parent_id && prev.workspace_id === next.workspace_id) next = { ...next, detached: true };
    if (prev?.access && next.access === undefined) next = { ...next, access: prev.access };
    if (prev) {
      if (home(prev) !== home(next) || prev.sort_key !== next.sort_key) {
        this.unindex(prev);
        this.index(next);
      } else {
        this.sorted.delete(home(next));
      }
    } else {
      this.index(next);
    }
    this.pages.set(next.id, next);
    this.emit({ kind: "upsert", page: next, prev });
  }

  upsert(server: Page): void {
    this.put(this.withEdits(server));
  }

  private drop(ids: Iterable<string>): void {
    const gone: Page[] = [];
    for (const id of ids) {
      const p = this.pages.get(id);
      if (!p) continue;
      this.unindex(p);
      this.pages.delete(id);
      this.byParent.delete(slot(p.workspace_id, p.id));
      if (p.tags.length) this.retag(p.workspace_id);
      gone.push(p);
    }
    if (gone.length) this.emit({ kind: "remove", pages: gone });
  }

  seed(workspaceId: string, pages: Page[]): void {
    for (const p of this.all(workspaceId)) {
      this.unindex(p);
      this.pages.delete(p.id);
    }
    for (const p of pages) {
      const live = this.withEdits(p);
      this.pages.set(p.id, live);
      this.index(live);
    }
    this.loadedWs.add(workspaceId);
    this.emit({ kind: "loaded", workspaceId });
  }

  load(workspaceId: string, force = false): Promise<void> {
    if (!force && this.loadedWs.has(workspaceId)) return Promise.resolve();
    const running = this.loading.get(workspaceId);
    if (running) return running;
    const job = Promise.all([this.api.workspaces.pages(workspaceId), this.api.workspaces.teamspaces(workspaceId)])
      .then(([r, t]) => {
        this.seedTeams(workspaceId, t.teamspaces);
        this.seed(workspaceId, r.pages);
      })
      .finally(() => this.loading.delete(workspaceId));
    this.loading.set(workspaceId, job);
    return job;
  }

  forget(workspaceId: string): void {
    this.loadedWs.delete(workspaceId);
    this.drop(this.all(workspaceId).map((p) => p.id));
  }

  async reloadAll(): Promise<void> {
    await Promise.all([...this.loadedWs].map((ws) => this.load(ws, true).catch(this.onError)));
    await this.loadFavorites().catch(this.onError);
  }

  apply(e: LiveEvent): void {
    switch (e.type) {
      case "page":
        if (e.page.trashed_at) this.drop([e.page.id]);
        else if (e.page.row) {
          if (this.pages.has(e.page.id)) this.upsert(e.page);
          else this.retag(e.workspace_id);
        } else if (this.loadedWs.has(e.workspace_id) || this.pages.has(e.page.id) || this.isFavorite(e.page.id)) this.upsert(e.page);
        return;
      case "page_removed":
        this.drop(e.ids);
        return;
      case "workspace":
        if (e.what === "trash") this.emit({ kind: "trash", workspaceId: e.workspace_id });
        else if (e.what === "tags") void this.loadTags(e.workspace_id).catch(this.onError);
        else if (e.what === "teamspaces" && this.teams.has(e.workspace_id)) void this.loadTeams(e.workspace_id).catch(this.onError);
        else if ((e.what === "pages" || e.what === "shares") && this.loadedWs.has(e.workspace_id)) void this.load(e.workspace_id, true).catch(this.onError);
        return;
      case "user":
        if (e.what === "favorites") void this.loadFavorites().catch(this.onError);
        else if (e.what === "teamspaces" || e.what === "shares") void this.reloadAll();
        return;
      default:
        return;
    }
  }

  favorites(): Page[] {
    const out: Page[] = [];
    for (const f of this.favs) {
      const p = this.pages.get(f.id);
      if (p) out.push(p);
    }
    return out;
  }

  isFavorite(id: string): boolean {
    return this.favs.some((f) => f.id === id);
  }

  seedFavorites(list: Favorite[]): void {
    const next = list.map((f) => ({ id: f.id, key: f.favorite_key })).sort((a, b) => compareKeys(a.key, b.key));
    for (const f of list) {
      const { favorite_key: _, ...page } = f;
      if (!this.pages.has(f.id) || !this.loadedWs.has(f.workspace_id)) this.upsert(page);
    }
    const same = next.length === this.favs.length && next.every((f, i) => f.id === this.favs[i]?.id && f.key === this.favs[i]?.key);
    this.favs = next;
    if (!same) this.emit({ kind: "favorites" });
  }

  async loadFavorites(): Promise<void> {
    const r = await this.api.favorites.list();
    this.seedFavorites(r.favorites);
  }

  async toggleFavorite(id: string): Promise<boolean> {
    const was = this.isFavorite(id);
    const before = this.favs;
    if (was) this.favs = this.favs.filter((f) => f.id !== id);
    else this.favs = [...this.favs, { id, key: keyBetween(this.favs.at(-1)?.key ?? "", "") }];
    this.emit({ kind: "favorites" });
    try {
      if (was) await this.api.favorites.remove(id);
      else await this.api.favorites.add(id);
    } catch (e) {
      this.favs = before;
      this.emit({ kind: "favorites" });
      throw e;
    }
    return !was;
  }

  async moveFavorite(id: string, afterId: string): Promise<void> {
    const rest = this.favs.filter((f) => f.id !== id);
    const i = afterId ? rest.findIndex((f) => f.id === afterId) : -1;
    const prev = i >= 0 ? (rest[i]?.key ?? "") : "";
    const next = rest[i + 1]?.key ?? "";
    const before = this.favs;
    rest.splice(i + 1, 0, { id, key: keyBetween(prev, next) });
    this.favs = rest;
    this.emit({ kind: "favorites" });
    try {
      await this.api.favorites.add(id, afterId ? { after_id: afterId } : { top: true });
    } catch (e) {
      this.favs = before;
      this.emit({ kind: "favorites" });
      throw e;
    }
  }

  tagColor(workspaceId: string, tag: string): string {
    return this.colors.get(workspaceId)?.get(tag.toLowerCase()) ?? "";
  }

  seedTags(workspaceId: string, tags: TagInfo[]): void {
    const m = new Map<string, string>();
    for (const t of tags) if (t.color) m.set(t.tag.toLowerCase(), t.color);
    this.colors.set(workspaceId, m);
    this.tagList.set(
      workspaceId,
      tags.map((t) => ({ tag: t.tag, count: t.count })),
    );
    this.emit({ kind: "tags", workspaceId });
  }

  async loadTags(workspaceId: string): Promise<void> {
    const r = await this.api.workspaces.tags(workspaceId);
    this.seedTags(workspaceId, r.tags);
  }

  teamspaces(workspaceId: string): Teamspace[] {
    return this.teams.get(workspaceId) ?? [];
  }

  teamspace(workspaceId: string, id: string): Teamspace | undefined {
    return this.teams.get(workspaceId)?.find((t) => t.id === id);
  }

  seedTeams(workspaceId: string, list: Teamspace[]): void {
    const prev = this.teams.get(workspaceId);
    const sorted = [...list].sort((a, b) => compareKeys(a.sort_key, b.sort_key) || compareKeys(a.id, b.id));
    if (prev && JSON.stringify(prev) === JSON.stringify(sorted)) return;
    this.teams.set(workspaceId, sorted);
    this.emit({ kind: "teams", workspaceId });
  }

  async loadTeams(workspaceId: string): Promise<void> {
    const r = await this.api.workspaces.teamspaces(workspaceId);
    this.seedTeams(workspaceId, r.teamspaces);
  }

  teamOf(id: string): string {
    const p = this.pages.get(id);
    if (!p) return "";
    return (p.parent_id && !p.detached ? this.ancestors(id)[0]?.teamspace_id : p.teamspace_id) ?? "";
  }

  roots(workspaceId: string, teamspaceId: string): Page[] {
    return this.children(workspaceId, "").filter((p) => !p.detached && (p.teamspace_id ?? "") === teamspaceId);
  }

  shared(workspaceId: string): Page[] {
    return this.children(workspaceId, "").filter((p) => p.detached);
  }

  previewTagColor(workspaceId: string, tag: string, color: string): void {
    let m = this.colors.get(workspaceId);
    if (!m) this.colors.set(workspaceId, (m = new Map()));
    const k = tag.toLowerCase();
    if ((m.get(k) ?? "") === color) return;
    if (color) m.set(k, color);
    else m.delete(k);
    this.emit({ kind: "tags", workspaceId });
  }

  async setTagColor(workspaceId: string, tag: string, color: string, was = this.tagColor(workspaceId, tag)): Promise<void> {
    this.previewTagColor(workspaceId, tag, color);
    try {
      await this.api.workspaces.setTagColor(workspaceId, tag, color);
    } catch (e) {
      this.previewTagColor(workspaceId, tag, was);
      throw e;
    }
  }

  cleanTag(raw: string): string {
    return raw.trim().replace(/^#+/, "").replace(/\s+/g, "-").replace(/,/g, "").slice(0, 40);
  }


  tagCounts(workspaceId: string): TagCount[] {
    const byKey = new Map<string, Map<string, number>>();
    for (const p of this.pages.values()) {
      if (p.workspace_id !== workspaceId) continue;
      for (const t of p.tags) {
        const k = t.toLowerCase();
        const variants = byKey.get(k) ?? new Map<string, number>();
        variants.set(t, (variants.get(t) ?? 0) + 1);
        byKey.set(k, variants);
      }
    }
    const out: TagCount[] = [];
    for (const variants of byKey.values()) {
      let best = "";
      let bestN = 0;
      let total = 0;
      for (const [name, n] of variants) {
        total += n;
        if (n > bestN) {
          best = name;
          bestN = n;
        }
      }
      out.push({ tag: best, count: total });
    }
    const server = this.tagList.get(workspaceId);
    if (server) {
      const known = new Set(server.map((c) => c.tag.toLowerCase()));
      out.splice(0, out.length, ...server, ...out.filter((c) => !known.has(c.tag.toLowerCase())));
    }
    return out.sort((a, b) => b.count - a.count || a.tag.localeCompare(b.tag));
  }

  async create(workspaceId: string, parentId = "", afterId = "", teamspaceId = ""): Promise<Page> {
    const body: { workspace_id: string; parent_id?: string; after_id?: string; teamspace_id?: string } = { workspace_id: workspaceId };
    if (parentId) body.parent_id = parentId;
    if (afterId) body.after_id = afterId;
    if (teamspaceId && !parentId) body.teamspace_id = teamspaceId;
    const r = await this.api.pages.create(body);
    this.upsert(r.page);
    return r.page;
  }

  edit(id: string, changes: PageChanges, debounce = true): void {
    const p = this.pages.get(id);
    if (!p) return;
    let e = this.edits.get(id);
    if (!e) {
      e = { values: {}, inflight: null, timer: undefined };
      this.edits.set(id, e);
    }
    Object.assign(e.values, changes);
    if (e.held) this.remember(id);
    this.put({ ...p, ...changes } as Page);
    clearTimeout(e.timer);
    if (debounce) e.timer = setTimeout(() => void this.flush(id), DEBOUNCE_MS);
    else void this.flush(id);
  }

  async flush(id: string): Promise<void> {
    const e = this.edits.get(id);
    if (!e || e.inflight || Object.keys(e.values).length === 0) return;
    clearTimeout(e.timer);
    e.timer = undefined;
    const body = e.values;
    e.inflight = body;
    e.values = {};
    try {
      const page = await this.send(id, body);
      if (this.edits.get(id) !== e) return;
      e.inflight = null;
      e.tries = 0;
      this.release(id, e);
      if (Object.keys(e.values).length === 0 && !e.timer) this.edits.delete(id);
      if (this.pages.has(id) || (!page.row && this.loadedWs.has(page.workspace_id))) this.upsert(page);
      if (Object.keys(e.values).length > 0 && !e.timer) void this.flush(id);
    } catch (err) {
      if (this.edits.get(id) !== e) return;
      e.inflight = null;
      if (err instanceof ApiError && (err.status === 0 || err.status >= 500)) {
        e.values = { ...body, ...e.values };
        e.held = true;
        this.remember(id);
        e.tries = (e.tries ?? 0) + 1;
        clearTimeout(e.timer);
        e.timer = setTimeout(() => void this.flush(id), Math.min(RETRY_MAX, 1000 * 2 ** e.tries));
        if (e.tries === 1) this.onError(err);
        return;
      }
      this.release(id, e);
      if (Object.keys(e.values).length === 0) this.edits.delete(id);
      else if (!e.timer) void this.flush(id);
      this.onError(err);
      try {
        const fresh = await this.api.pages.get(id);
        this.upsert(fresh.page);
      } catch {
        return;
      }
    }
  }

  private async send(id: string, body: PageChanges): Promise<Page> {
    try {
      return (await this.api.pages.update(id, body)).page;
    } catch (e) {
      const parts = Object.entries(body);
      if (!(e instanceof ApiError && e.status === 400) || parts.length < 2) throw e;
      let page: Page | undefined;
      let refused: unknown = e;
      for (const [k, v] of parts) {
        try {
          page = (await this.api.pages.update(id, { [k]: v })).page;
        } catch (x) {
          if (x instanceof ApiError && (x.status === 0 || x.status >= 500)) throw x;
          refused = x;
        }
      }
      if (!page) throw refused;
      this.onError(refused);
      return page;
    }
  }

  private owner = "";

  setOwner(userId: string): void {
    if (userId === this.owner) return;
    this.owner = userId;
    for (const e of this.edits.values()) clearTimeout(e.timer);
    this.edits.clear();
    for (const [id, values] of Object.entries(this.heldEdits())) this.edits.set(id, { values, inflight: null, timer: undefined, held: true });
  }

  private heldEdits(): Record<string, PageChanges> {
    if (!this.owner) return {};
    try {
      const v = JSON.parse(localStorage.getItem(`${HELD_KEY}:${this.owner}`) ?? "{}") as unknown;
      return v && typeof v === "object" ? (v as Record<string, PageChanges>) : {};
    } catch {
      return {};
    }
  }

  private remember(id: string): void {
    if (!this.owner) return;
    const e = this.edits.get(id);
    const all = this.heldEdits();
    if (e?.held) all[id] = { ...e.inflight, ...e.values };
    else delete all[id];
    try {
      if (Object.keys(all).length) localStorage.setItem(`${HELD_KEY}:${this.owner}`, JSON.stringify(all));
      else localStorage.removeItem(`${HELD_KEY}:${this.owner}`);
    } catch {
      return;
    }
  }

  private release(id: string, e: Edit): void {
    if (!e.held) return;
    e.held = false;
    this.remember(id);
  }

  pendingEdits(): boolean {
    return this.edits.size > 0;
  }

  flushAll(): void {
    for (const id of this.edits.keys()) void this.flush(id);
  }

  private keyFor(workspaceId: string, parentId: string, moving: string, beforeId: string, afterId: string): string {
    const sibs = this.children(workspaceId, parentId).filter((p) => p.id !== moving);
    let i = sibs.length;
    if (beforeId) {
      const at = sibs.findIndex((p) => p.id === beforeId);
      if (at >= 0) i = at;
    } else if (afterId) {
      const at = sibs.findIndex((p) => p.id === afterId);
      if (at >= 0) i = at + 1;
    }
    return keyBetween(sibs[i - 1]?.sort_key ?? "", sibs[i]?.sort_key ?? "");
  }

  wouldCycle(id: string, parentId: string): boolean {
    let cur = parentId;
    const seen = new Set<string>();
    while (cur && !seen.has(cur)) {
      if (cur === id) return true;
      seen.add(cur);
      cur = this.pages.get(cur)?.parent_id ?? "";
    }
    return false;
  }

  async move(id: string, target: MoveTarget): Promise<void> {
    const p = this.pages.get(id);
    if (!p) return;
    const ws = target.workspace_id || p.workspace_id;
    const parent = target.parent_id ?? p.parent_id;
    if (ws === p.workspace_id) {
      if (this.wouldCycle(id, parent)) return;
      const key = this.keyFor(ws, parent, id, target.before_id ?? "", target.after_id ?? "");
      const team = parent ? "" : (target.teamspace_id ?? p.teamspace_id ?? "");
      this.put({ ...p, parent_id: parent, sort_key: key, teamspace_id: team, detached: false });
    }
    const body: MoveTarget = { workspace_id: ws, parent_id: parent };
    if (target.teamspace_id !== undefined) body.teamspace_id = target.teamspace_id;
    if (target.before_id) body.before_id = target.before_id;
    if (target.after_id) body.after_id = target.after_id;
    try {
      const r = await this.api.pages.move(id, body);
      if (r.page.workspace_id !== p.workspace_id && !this.loadedWs.has(r.page.workspace_id)) this.drop(this.subtree(id).map((x) => x.id));
      else this.upsert(r.page);
    } catch (e) {
      this.upsert(p);
      throw e;
    }
  }

  async duplicate(id: string, title = ""): Promise<Page> {
    const r = await this.api.pages.duplicate(id, title);
    this.upsert(r.page);
    return r.page;
  }

  async trash(id: string): Promise<Page[]> {
    const gone = this.subtree(id);
    this.drop(gone.map((p) => p.id));
    try {
      await this.api.pages.trash(id);
    } catch (e) {
      for (const p of gone) this.upsert(p);
      throw e;
    }
    return gone;
  }

  async restore(id: string): Promise<Page> {
    const r = await this.api.pages.restore(id);
    if (this.loadedWs.has(r.page.workspace_id)) this.upsert(r.page);
    return r.page;
  }
}
