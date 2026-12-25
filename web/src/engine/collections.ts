import { ApiError } from "./api";
import type { Client } from "./client";
import { t } from "./i18n";
import type {
  Collection,
  CollectionView,
  ComputedValue,
  GroupLabel,
  GroupResult,
  LaneResult,
  LiveEvent,
  Member,
  Property,
  QueryInput,
  QueryResult,
  RowData,
  RowRef,
  SchemaOp,
  ViewConfig,
  ViewType,
} from "./types";

const OUTBOX_KEY = "formmd.rowOutbox";
const DELETE_KEY = "formmd.rowDeletes";
const CREATE_KEY = "formmd.rowCreates";

interface CreateEntry {
  col: string;
  body: { id: string; title?: string; values?: Record<string, unknown>; before_id?: string; after_id?: string; top?: boolean };
  at: number;
}

function newRowId(): string {
  const abc = "abcdefghijklmnopqrstuvwxyz234567";
  const bytes = crypto.getRandomValues(new Uint8Array(16));
  let bits = 0;
  let acc = 0;
  let out = "";
  for (const b of bytes) {
    acc = (acc << 8) | b;
    bits += 8;
    while (bits >= 5) {
      out += abc[(acc >> (bits - 5)) & 31];
      bits -= 5;
    }
  }
  if (bits > 0) out += abc[(acc << (5 - bits)) & 31];
  return out;
}

function localRow(id: string, c: CreateEntry): RowData {
  return { id, title: c.body.title ?? "", icon: "", sort_key: "", values: (c.body.values ?? {}) as RowData["values"], number: 0, version: 0, created_at: c.at, created_by: "", updated_at: c.at, updated_by: "" };
}

type RowTarget = { before_id?: string; after_id?: string; values?: Record<string, unknown> };

interface HistoryStep {
  col: string;
  key: string;
  at: number;
  undo: () => unknown;
  redo: () => unknown;
}

interface OutboxEntry {
  col: string;
  values: Record<string, unknown>;
  title?: string;
  at: number;
}

interface RowBody {
  title?: string;
  values?: Record<string, unknown>;
}

const RETRY_MAX = 60_000;

const unsent = (e: unknown): e is ApiError => e instanceof ApiError && (e.status === 0 || e.status >= 500);

export function groupLabels<T extends GroupLabel>(list: T[] | undefined): T[] | undefined {
  for (const g of list ?? []) {
    const k = g.label_key;
    if (k === "none") g.label = t("No {name}", { name: g.label_arg ?? "" });
    else if (k === "checked") g.label = t("Checked");
    else if (k === "unchecked") g.label = t("Unchecked");
    else if (k === "todo") g.label = t("To do");
    else if (k === "doing") g.label = t("In progress");
    else if (k === "done") g.label = t("Complete");
    if ("groups" in g) groupLabels(g.groups as GroupLabel[]);
  }
  return list;
}

export type SessionChange = { kind: "rows"; ids: string[] } | { kind: "reset" } | { kind: "loading"; on: boolean };

export interface SessionOptions {
  limit?: number;
  groupLimit?: number;
  search?: string;
  range?: QueryInput["range"];
  dateRange?: QueryInput["date_range"];
  noGroups?: boolean;
  filter?: QueryInput["filter"];
  ids?: string[];
  watch?: () => void;
  tree?: string;
  expanded?: string[];
}

const PAGE = 100;

export class QuerySession {
  readonly rows = new Map<string, RowData>();
  readonly refs = new Map<string, RowRef>();
  slots: (string | undefined)[] = [];
  total = 0;
  groups: GroupResult[] | undefined;
  lanes: LaneResult[] | undefined;
  calcs: Record<string, ComputedValue | null> | undefined;
  loaded = false;
  epoch = 0;
  private listeners = new Set<(c: SessionChange) => void>();
  private seq = 0;
  private windows = new Map<number, AbortController>();
  private visible: [number, number] = [0, PAGE];
  private pumpTimer: ReturnType<typeof setTimeout> | undefined;
  private pumpSince = 0;
  private refreshTimer: ReturnType<typeof setTimeout> | undefined;
  private dirty = new Set<string>();
  private dirtyAll = false;
  private extraGroups = new Map<string, number>();
  closed = false;

  constructor(
    private readonly store: CollectionStore,
    readonly collectionId: string,
    public viewId: string,
    public options: SessionOptions = {},
  ) {}

  on(fn: (c: SessionChange) => void): () => void {
    this.listeners.add(fn);
    return () => this.listeners.delete(fn);
  }

  emit(c: SessionChange): void {
    for (const fn of this.listeners) fn(c);
  }

  close(): void {
    this.closed = true;
    clearTimeout(this.refreshTimer);
    clearTimeout(this.pumpTimer);
    this.dropWindows();
    this.listeners.clear();
    this.store.release(this);
  }

  private input(offset: number, limit: number): QueryInput {
    const o = this.options;
    const input: QueryInput = { view_id: this.viewId, offset, limit };
    if (o.groupLimit) input.group_limit = o.groupLimit;
    if (o.search) input.search = o.search;
    if (o.range) input.range = o.range;
    if (o.dateRange) input.date_range = o.dateRange;
    if (o.noGroups) input.no_groups = true;
    if (o.filter) input.filter = o.filter;
    if (o.ids) input.ids = o.ids;
    if (o.tree) {
      input.tree = o.tree;
      input.expanded = o.expanded ?? [];
    }
    return input;
  }

  private absorb(r: QueryResult): void {
    for (const row of r.rows) this.rows.set(row.id, this.store.overlay(row));
    for (const [k, v] of Object.entries(r.refs)) this.refs.set(k, v);
  }

  seed(r: QueryResult): void {
    this.absorb(r);
    this.apply(r, 0);
    this.loaded = true;
  }

  private apply(r: QueryResult, offset: number): void {
    this.total = r.total;
    this.groups = groupLabels(r.groups);
    this.lanes = groupLabels(r.lanes);
    this.calcs = r.calcs;
    this.epoch = r.epoch;
    if (!r.groups && !r.lanes) {
      const order = r.order.filter((id) => !this.store.deletedLocally(id));
      const removed = r.order.length - order.length;
      let added = 0;
      if (offset + r.order.length >= r.total) {
        for (const row of this.store.localRows(this.collectionId)) {
          if (order.includes(row.id)) continue;
          this.rows.set(row.id, row);
          order.push(row.id);
          added += 1;
        }
      }
      this.total = r.total - removed + added;
      if (this.slots.length !== this.total) this.slots.length = this.total;
      order.forEach((id, i) => {
        this.slots[offset + i] = id;
      });
    } else {
      this.slots = [];
    }
  }

  async load(): Promise<void> {
    const mine = ++this.seq;
    this.emit({ kind: "loading", on: true });
    try {
      const limit = this.options.limit ?? PAGE;
      await this.store.viewSaved(this.viewId);
      if (mine !== this.seq || this.closed) return;
      const r = await this.store.api.collections.query(this.collectionId, this.input(0, limit));
      if (mine !== this.seq || this.closed) return;
      this.absorb(r);
      this.slots = [];
      this.apply(r, 0);
      this.dropWindows();
      this.extraGroups.clear();
      this.loaded = true;
      this.emit({ kind: "reset" });
    } finally {
      if (mine === this.seq) this.emit({ kind: "loading", on: false });
    }
  }

  setVisible(start: number, end: number): void {
    const moved = start !== this.visible[0] || end !== this.visible[1];
    this.visible = [start, end];
    for (const [off, ctl] of this.windows) {
      if (off + PAGE > start - PAGE && off < end + PAGE) continue;
      ctl.abort();
      this.windows.delete(off);
    }
    if (!moved && this.pumpTimer === undefined) return this.pump();
    const now = performance.now();
    if (this.pumpTimer === undefined) this.pumpSince = now;
    else if (now - this.pumpSince < 220) clearTimeout(this.pumpTimer);
    else return;
    this.pumpTimer = setTimeout(() => {
      this.pumpTimer = undefined;
      this.pump();
    }, 70);
  }

  private pump(): void {
    if (this.closed) return;
    const [start, end] = this.visible;
    for (let off = Math.floor(start / PAGE) * PAGE; off < end && off < this.total && this.windows.size < 3; off += PAGE) {
      if (this.windows.has(off)) continue;
      for (let i = off; i < Math.min(off + PAGE, this.total); i++) {
        if (this.slots[i] !== undefined) continue;
        this.window(off);
        break;
      }
    }
  }

  private dropWindows(): void {
    for (const ctl of this.windows.values()) ctl.abort();
    this.windows.clear();
  }

  private window(offset: number): void {
    const mine = this.seq;
    const ctl = new AbortController();
    this.windows.set(offset, ctl);
    this.store.api.collections
      .query(this.collectionId, this.input(offset, PAGE), ctl.signal)
      .then(
        (r) => {
          if (this.windows.get(offset) === ctl) this.windows.delete(offset);
          if (mine !== this.seq || this.closed || ctl.signal.aborted || !r) return;
          this.absorb(r);
          this.apply(r, offset);
          this.emit({ kind: "reset" });
          this.pump();
        },
        (e) => {
          if (this.windows.get(offset) === ctl) this.windows.delete(offset);
          if (!ctl.signal.aborted) this.store.onError(e);
        },
      );
  }

  async moreInGroup(groupKey: string, laneKey?: string): Promise<void> {
    const k = `${laneKey ?? ""}|${groupKey}`;
    const have = this.extraGroups.get(k) ?? 0;
    const shown = this.groupRows(groupKey, laneKey).length;
    const input = this.input(Math.max(have, shown), PAGE);
    input.group_key = groupKey;
    if (laneKey !== undefined) input.lane_key = laneKey;
    const r = await this.store.api.collections.query(this.collectionId, input);
    if (this.closed) return;
    this.absorb(r);
    const target = this.findGroup(groupKey, laneKey);
    const fresh = laneKey !== undefined ? r.lanes?.[0]?.groups.find((g) => g.key === groupKey) : r.groups?.find((g) => g.key === groupKey);
    if (target && fresh) {
      const seen = new Set(target.rows);
      for (const id of fresh.rows) if (!seen.has(id)) target.rows.push(id);
      target.count = fresh.count;
    }
    this.extraGroups.set(k, target?.rows.length ?? 0);
    this.emit({ kind: "reset" });
  }

  findGroup(key: string, laneKey?: string): GroupResult | undefined {
    if (laneKey !== undefined) return this.lanes?.find((l) => l.key === laneKey)?.groups.find((g) => g.key === key);
    return this.groups?.find((g) => g.key === key);
  }

  groupRows(key: string, laneKey?: string): string[] {
    return this.findGroup(key, laneKey)?.rows ?? [];
  }

  scheduleRefresh(ids: string[]): void {
    if (this.closed) return;
    if (ids.length) for (const id of ids) this.dirty.add(id);
    else this.dirtyAll = true;
    clearTimeout(this.refreshTimer);
    this.refreshTimer = setTimeout(() => {
      if (this.options.watch) {
        this.dirty.clear();
        this.dirtyAll = false;
        this.options.watch();
        return;
      }
      const all = this.dirtyAll;
      const list = [...this.dirty];
      const mine = this.seq + 1;
      void this.refresh(all ? [] : list)
        .then(() => {
          if (this.seq !== mine) return;
          if (all) this.dirtyAll = false;
          for (const id of list) this.dirty.delete(id);
        })
        .catch((e) => this.store.onError(e));
    }, 120);
  }

  async refresh(changed: string[] = []): Promise<void> {
    const mine = ++this.seq;
    if (this.groups || this.lanes) {
      const r = await this.store.api.collections.query(this.collectionId, this.input(0, this.options.limit ?? PAGE));
      if (mine !== this.seq || this.closed) return;
      const keep = new Map<string, number>();
      const visit = (gs: GroupResult[] | undefined, lane = "") => {
        for (const g of gs ?? []) keep.set(`${lane}|${g.key}`, g.rows.length);
      };
      visit(this.groups);
      for (const l of this.lanes ?? []) visit(l.groups, l.key);
      this.absorb(r);
      this.apply(r, 0);
      this.extraGroups.clear();
      this.emit({ kind: "reset" });
      for (const [k, n] of keep) {
        const [lane, key] = k.split("|") as [string, string];
        const g = this.findGroup(key, lane === "" && !this.lanes ? undefined : lane);
        if (g && n > g.rows.length && g.count > g.rows.length) void this.moreInGroup(key, lane === "" && !this.lanes ? undefined : lane);
      }
      return;
    }
    const [start, end] = this.visible;
    const off = Math.max(0, Math.floor(start / PAGE) * PAGE);
    const lim = Math.min(1000, Math.max(PAGE, Math.ceil((end - off) / PAGE) * PAGE));
    const r = await this.store.api.collections.query(this.collectionId, this.input(off, lim));
    if (mine !== this.seq || this.closed) return;
    const lengthChanged = r.total !== this.total;
    const before = this.slots.slice(off, off + lim).join(",");
    this.absorb(r);
    if (lengthChanged) {
      this.slots = [];
      this.slots.length = r.total;
    } else {
      for (let i = 0; i < this.slots.length; i++) if (i < off || i >= off + lim) this.slots[i] = undefined;
    }
    this.apply(r, off);
    this.dropWindows();
    const after = this.slots.slice(off, off + lim).join(",");
    if (lengthChanged || before !== after || this.calcs) this.emit({ kind: "reset" });
    else this.emit({ kind: "rows", ids: changed.length ? changed.filter((id) => this.rows.has(id)) : r.order });
  }

  insertLocal(row: RowData, top: boolean): void {
    this.rows.set(row.id, row);
    if (!this.groups && !this.lanes) {
      if (top) this.slots.unshift(row.id);
      else this.slots.push(row.id);
      this.total += 1;
    }
    this.emit({ kind: "reset" });
  }

  hide(ids: string[]): void {
    const gone = new Set(ids);
    const before = this.slots.length;
    this.slots = this.slots.filter((x) => x === undefined || !gone.has(x));
    this.total = Math.max(0, this.total - (before - this.slots.length));
    const trim = (gs: GroupResult[]) => {
      for (const g of gs) g.rows = g.rows.filter((id) => !gone.has(id));
    };
    if (this.groups) trim(this.groups);
    if (this.lanes) for (const l of this.lanes) trim(l.groups);
    for (const id of ids) this.rows.delete(id);
    this.emit({ kind: "reset" });
  }

  patch(row: RowData): void {
    if (!this.rows.has(row.id)) return;
    this.rows.set(row.id, row);
    this.emit({ kind: "rows", ids: [row.id] });
  }

  ordered(): string[] {
    if (this.groups || this.lanes) {
      const out: string[] = [];
      const seen = new Set<string>();
      const take = (gs: GroupResult[]) => {
        for (const g of gs) for (const id of g.rows) if (!seen.has(id)) (seen.add(id), out.push(id));
      };
      if (this.lanes) for (const l of this.lanes) take(l.groups);
      if (this.groups) take(this.groups);
      return out;
    }
    return this.slots.filter((x): x is string => x !== undefined);
  }
}

export class CollectionStore {
  private cols = new Map<string, Collection>();
  private listeners = new Map<string, Set<(c: Collection) => void>>();
  private loading = new Map<string, Promise<Collection>>();
  private sessions = new Set<QuerySession>();
  private members = new Map<string, Promise<Member[]>>();
  private memberCache = new Map<string, Map<string, Member>>();
  private pending = new Map<string, { values: Record<string, unknown>; title?: string; timer?: ReturnType<typeof setTimeout>; inflight: boolean }>();
  private firstPages = new Map<string, { result: QueryResult; at: number }>();
  private replaying: Promise<void> | null = null;
  private box: Record<string, OutboxEntry> | null = null;
  private dels: Record<string, string> | null = null;
  private made: Record<string, CreateEntry> | null = null;
  onQueued: ((count: number) => void) | null = null;

  constructor(
    readonly api: Client,
    readonly onError: (e: unknown) => void,
  ) {}

  get(id: string): Collection | undefined {
    return this.cols.get(id);
  }

  seed(c: Collection): void {
    this.set(c);
  }

  seedQuery(q: { view_id: string; result: QueryResult }): void {
    this.firstPages.set(q.view_id, { result: q.result, at: Date.now() });
  }

  takeBootQuery(viewId: string): QueryResult | null {
    const q = this.firstPages.get(viewId);
    this.firstPages.delete(viewId);
    if (!q || Date.now() - q.at > 15000) return null;
    return q.result;
  }

  private set(c: Collection): void {
    this.cols.set(c.id, c);
    for (const fn of this.listeners.get(c.id) ?? []) fn(c);
  }

  subscribe(id: string, fn: (c: Collection) => void): () => void {
    let set = this.listeners.get(id);
    if (!set) {
      set = new Set();
      this.listeners.set(id, set);
    }
    set.add(fn);
    return () => set?.delete(fn);
  }

  load(id: string, force = false, view?: string): Promise<Collection> {
    if (!force) {
      const have = this.cols.get(id);
      if (have) return Promise.resolve(have);
      const busy = this.loading.get(id);
      if (busy) return busy;
    }
    const job = this.api.collections
      .get(id, force ? undefined : view)
      .then((r) => {
        if (r.first) this.seedQuery(r.first);
        const c = this.withEdits(r.collection);
        this.set(c);
        return c;
      })
      .finally(() => this.loading.delete(id));
    this.loading.set(id, job);
    return job;
  }

  prop(colId: string, propId: string): Property | undefined {
    return this.cols.get(colId)?.schema.find((p) => p.id === propId);
  }

  session(colId: string, viewId: string, options: SessionOptions = {}): QuerySession {
    const s = new QuerySession(this, colId, viewId, options);
    this.sessions.add(s);
    return s;
  }

  release(s: QuerySession): void {
    this.sessions.delete(s);
  }

  people(workspaceId: string): Promise<Member[]> {
    let job = this.members.get(workspaceId);
    if (!job) {
      job = this.api.workspaces
        .members(workspaceId)
        .then((r) => {
          this.memberCache.set(workspaceId, new Map(r.members.map((m) => [m.user_id, m])));
          return r.members;
        })
        .catch((e) => {
          this.members.delete(workspaceId);
          throw e;
        });
      this.members.set(workspaceId, job);
    }
    return job;
  }

  person(workspaceId: string, id: string): Member | undefined {
    return this.memberCache.get(workspaceId)?.get(id);
  }

  async schema(colId: string, ops: SchemaOp[]): Promise<void> {
    const before = this.cols.get(colId)?.schema ?? [];
    const r = await this.api.collections.schema(colId, ops);
    const c = this.cols.get(colId);
    if (c) this.set({ ...c, schema: r.schema });
    void this.load(colId, true).catch(this.onError);
    if (!this.undoing) this.recordSchema(colId, ops, before, r.schema);
  }

  private recordSchema(colId: string, ops: SchemaOp[], before: Property[], after: Property[]): void {
    const back: SchemaOp[] = [];
    const again: SchemaOp[] = [];
    const prev = (list: Property[], id: string) => list[list.findIndex((p) => p.id === id) - 1]?.id ?? "";
    for (const op of ops) {
      const old = before.find((p) => p.id === op.id);
      if (op.op === "add") {
        const made = after.find((p) => !before.some((b) => b.id === p.id) && !again.some((x) => x.prop?.id === p.id));
        if (!made || (made.type === "relation" && op.two_way)) return this.forget(colId);
        back.unshift({ op: "delete", id: made.id });
        again.push({ op: "add", prop: made, after: prev(after, made.id), restore: true });
        continue;
      }
      if (!old) continue;
      const next = op.prop ?? {};
      const lost = op.op === "update" && ((!!next.type && next.type !== old.type) || (!!next.options && (old.options ?? []).some((o) => !next.options?.some((n) => n.id === o.id))) || (op.two_way !== undefined && op.two_way !== !!old.pair));
      if (lost || (op.op === "delete" && old.pair)) return this.forget(colId);
      back.unshift(op.op === "delete" ? { op: "add", prop: old, after: prev(before, old.id), restore: true } : op.op === "move" ? { op: "move", id: old.id, after: prev(before, old.id) } : { op: "update", id: old.id, prop: old });
      again.push(op);
    }
    if (back.length) this.record(colId, `schema:${again.map((o) => o.id ?? o.prop?.id).join()}`, () => this.schema(colId, back), () => this.schema(colId, again));
  }

  localView(colId: string, viewId: string, change: Partial<CollectionView>): void {
    const c = this.cols.get(colId);
    if (!c) return;
    this.set({ ...c, views: c.views.map((v) => (v.id === viewId ? { ...v, ...change } : v)) });
  }

  private viewTimers = new Map<string, ReturnType<typeof setTimeout>>();
  private viewEdits = new Map<string, { change: Partial<CollectionView>; seq: number }>();
  private viewWaiters = new Map<string, (() => void)[]>();

  viewSaved(viewId: string): Promise<void> {
    if (!this.viewEdits.has(viewId)) return Promise.resolve();
    return new Promise((resolve) => this.viewWaiters.set(viewId, [...(this.viewWaiters.get(viewId) ?? []), resolve]));
  }

  updateView(colId: string, viewId: string, change: { name?: string; type?: ViewType; config?: ViewConfig }, debounce = 0): Promise<void> {
    const before = this.cols.get(colId)?.views.find((x) => x.id === viewId);
    if (before) {
      const back: { name?: string; type?: ViewType; config?: ViewConfig } = {};
      if (change.name !== undefined) back.name = before.name;
      if (change.type !== undefined) back.type = before.type;
      if (change.config !== undefined) back.config = structuredClone(before.config ?? {});
      if (JSON.stringify(back) !== JSON.stringify(change)) this.record(colId, `view:${viewId}`, () => this.updateView(colId, viewId, back), () => this.updateView(colId, viewId, change));
    }
    const prior = this.viewEdits.get(viewId);
    const seq = (prior?.seq ?? 0) + 1;
    this.viewEdits.set(viewId, { change: { ...prior?.change, ...change }, seq });
    this.localView(colId, viewId, change);
    clearTimeout(this.viewTimers.get(viewId));
    const settle = () => {
      if (this.viewEdits.get(viewId)?.seq !== seq) return;
      this.viewEdits.delete(viewId);
      const waiting = this.viewWaiters.get(viewId) ?? [];
      this.viewWaiters.delete(viewId);
      for (const fn of waiting) fn();
    };
    return new Promise((resolve) => {
      this.viewTimers.set(
        viewId,
        setTimeout(() => {
          const v = this.cols.get(colId)?.views.find((x) => x.id === viewId);
          const body: { name?: string; type?: ViewType; config?: ViewConfig } = {};
          if (change.name !== undefined) body.name = v?.name ?? change.name;
          if (change.type !== undefined) body.type = v?.type ?? change.type;
          if (change.config !== undefined) body.config = v?.config ?? change.config;
          this.api.collections
            .updateView(viewId, body)
            .then(() => {
              settle();
              resolve();
            })
            .catch((e) => {
              settle();
              this.onError(e);
              void this.load(colId, true).catch(() => undefined);
              resolve();
            });
        }, debounce),
      );
    });
  }

  private withEdits(c: Collection): Collection {
    if (!this.viewEdits.size || !c.views.some((v) => this.viewEdits.has(v.id))) return c;
    return { ...c, views: c.views.map((v) => ({ ...v, ...this.viewEdits.get(v.id)?.change })) };
  }

  async createView(colId: string, type: ViewType, name = "", config: ViewConfig = {}, afterId = ""): Promise<CollectionView> {
    const body: { name?: string; type: ViewType; config: ViewConfig; after_id?: string } = { type, config };
    if (name) body.name = name;
    if (afterId) body.after_id = afterId;
    const r = await this.api.collections.createView(colId, body);
    const c = this.cols.get(colId);
    if (c && !c.views.some((v) => v.id === r.view.id)) {
      const views = [...c.views, r.view].sort((a, b) => (a.sort_key < b.sort_key ? -1 : a.sort_key > b.sort_key ? 1 : 0));
      this.set({ ...c, views });
    }
    return r.view;
  }

  async deleteView(colId: string, viewId: string): Promise<void> {
    const c = this.cols.get(colId);
    if (c) this.set({ ...c, views: c.views.filter((v) => v.id !== viewId) });
    try {
      await this.api.collections.deleteView(viewId);
    } catch (e) {
      void this.load(colId, true).catch(() => undefined);
      throw e;
    }
  }

  async moveView(colId: string, viewId: string, afterId: string): Promise<void> {
    const c = this.cols.get(colId);
    if (c) {
      const moving = c.views.find((v) => v.id === viewId);
      const rest = c.views.filter((v) => v.id !== viewId);
      if (moving) {
        const at = afterId ? rest.findIndex((v) => v.id === afterId) + 1 : 0;
        rest.splice(at, 0, moving);
        this.set({ ...c, views: rest });
      }
    }
    await this.api.collections.moveView(viewId, afterId);
  }

  private patchSessions(row: RowData): void {
    this.firstPages.clear();
    for (const s of this.sessions) if (s.collectionId !== undefined) s.patch(row);
  }

  private local(rowId: string): RowData | undefined {
    for (const s of this.sessions) {
      const r = s.rows.get(rowId);
      if (r) return r;
    }
    return undefined;
  }

  setValue(colId: string, rowId: string, propId: string, value: unknown, debounce = 0): void {
    const now = this.local(rowId);
    if (now) {
      const was = propId === "title" ? now.title : (now.values[propId] ?? null);
      if (JSON.stringify(was) !== JSON.stringify(value ?? null)) this.record(colId, `cell:${rowId}:${propId}`, () => this.setValue(colId, rowId, propId, was), () => this.setValue(colId, rowId, propId, value));
      const next: RowData = propId === "title" ? { ...now, title: String(value ?? "") } : { ...now, values: { ...now.values } };
      if (propId !== "title") {
        if (value === null || value === undefined || value === "" || (Array.isArray(value) && value.length === 0)) delete next.values[propId];
        else next.values[propId] = value;
      }
      this.patchSessions(next);
    }
    let p = this.pending.get(rowId);
    if (!p) {
      p = { values: {}, inflight: false };
      this.pending.set(rowId, p);
    }
    if (propId === "title") p.title = String(value ?? "");
    else p.values[propId] = value ?? null;
    clearTimeout(p.timer);
    p.timer = setTimeout(() => void this.flushRow(colId, rowId), debounce);
  }

  pendingFor(rowId: string): boolean {
    return this.pending.has(rowId);
  }

  async flushRow(colId: string, rowId: string): Promise<void> {
    const p = this.pending.get(rowId);
    if (!p || p.inflight) return;
    clearTimeout(p.timer);
    const body: RowBody = {};
    if (p.title !== undefined) body.title = p.title;
    if (Object.keys(p.values).length) body.values = p.values;
    if (this.outbox()[rowId] || this.creates()[rowId]) {
      this.pending.delete(rowId);
      this.queue(colId, rowId, body);
      void this.replay(true);
      return;
    }
    p.values = {};
    delete p.title;
    p.inflight = true;
    try {
      const row = await this.sendRow(rowId, body);
      p.inflight = false;
      if (!Object.keys(p.values).length && p.title === undefined) this.pending.delete(rowId);
      else void this.flushRow(colId, rowId);
      if (!this.pending.has(rowId)) this.patchSessions(row);
    } catch (e) {
      p.inflight = false;
      if (unsent(e)) {
        clearTimeout(p.timer);
        this.pending.delete(rowId);
        const title = p.title ?? body.title;
        this.queue(colId, rowId, { values: { ...body.values, ...p.values }, ...(title !== undefined ? { title } : {}) });
        this.retryLater();
        return;
      }
      if (!Object.keys(p.values).length && p.title === undefined) this.pending.delete(rowId);
      else void this.flushRow(colId, rowId);
      this.onError(e);
      for (const s of this.sessions) if (s.collectionId === colId) s.scheduleRefresh([rowId]);
    }
  }

  private async sendRow(rowId: string, body: RowBody): Promise<RowData> {
    try {
      return (await this.api.collections.updateRow(rowId, body)).row;
    } catch (e) {
      const parts: RowBody[] = Object.entries(body.values ?? {}).map(([k, v]) => ({ values: { [k]: v } }));
      if (body.title !== undefined) parts.push({ title: body.title });
      if (!(e instanceof ApiError && e.status === 400) || parts.length < 2) throw e;
      let row: RowData | undefined;
      let refused: unknown = e;
      for (const part of parts) {
        try {
          row = (await this.api.collections.updateRow(rowId, part)).row;
        } catch (x) {
          if (unsent(x)) throw x;
          refused = x;
        }
      }
      if (!row) throw refused;
      this.onError(refused);
      return row;
    }
  }

  private retries = 0;
  private retryTimer: ReturnType<typeof setTimeout> | undefined;

  private retryLater(): void {
    clearTimeout(this.retryTimer);
    this.retryTimer = setTimeout(() => void this.replay(true), Math.min(RETRY_MAX, 2000 * 2 ** this.retries++));
  }

  private owner = "";

  setOwner(userId: string): void {
    if (userId === this.owner) return;
    this.owner = userId;
    this.box = null;
    this.made = null;
    this.dels = null;
    if (!userId) return;
    try {
      for (const k of [OUTBOX_KEY, CREATE_KEY, DELETE_KEY]) {
        const legacy = localStorage.getItem(k);
        if (legacy === null) continue;
        if (localStorage.getItem(this.key(k)) === null) localStorage.setItem(this.key(k), legacy);
        localStorage.removeItem(k);
      }
    } catch {
      return;
    }
  }

  private key(base: string): string {
    return `${base}:${this.owner}`;
  }

  private outbox(): Record<string, OutboxEntry> {
    if (this.box) return { ...this.box };
    if (!this.owner) return {};
    try {
      const v = JSON.parse(localStorage.getItem(this.key(OUTBOX_KEY)) ?? "{}");
      this.box = v && typeof v === "object" ? (v as Record<string, OutboxEntry>) : {};
    } catch {
      this.box = {};
    }
    return { ...this.box };
  }

  private saveOutbox(box: Record<string, OutboxEntry>): void {
    this.box = { ...box };
    if (!this.owner) return;
    try {
      if (Object.keys(box).length) localStorage.setItem(this.key(OUTBOX_KEY), JSON.stringify(box));
      else localStorage.removeItem(this.key(OUTBOX_KEY));
    } catch {
      return;
    }
  }

  private queue(colId: string, rowId: string, body: { title?: string; values?: Record<string, unknown> }): void {
    const box = this.outbox();
    const prev = box[rowId];
    const next: OutboxEntry = { col: colId, values: { ...(prev?.values ?? {}), ...(body.values ?? {}) }, at: prev?.at ?? Date.now() };
    const title = body.title ?? prev?.title;
    if (title !== undefined) next.title = title;
    box[rowId] = next;
    this.saveOutbox(box);
    this.onQueued?.(Object.keys(box).length);
  }

  queued(): number {
    return Object.keys(this.outbox()).length + Object.keys(this.deletes()).length + Object.keys(this.creates()).length;
  }

  overlay(row: RowData): RowData {
    if (this.box === null) this.outbox();
    const q = this.box?.[row.id];
    if (!q) return row;
    const values = { ...row.values };
    for (const [k, v] of Object.entries(q.values)) {
      if (v === null || v === "" || (Array.isArray(v) && v.length === 0)) delete values[k];
      else values[k] = v;
    }
    return { ...row, values, ...(q.title !== undefined ? { title: q.title } : {}) };
  }

  private settle(rowId: string, sent: OutboxEntry): void {
    const box = this.outbox();
    const q = box[rowId];
    if (!q) return;
    const left: OutboxEntry = { col: q.col, values: Object.fromEntries(Object.entries(q.values).filter(([k, v]) => !(k in sent.values) || v !== sent.values[k])), at: q.at };
    if (q.title !== undefined && q.title !== sent.title) left.title = q.title;
    if (Object.keys(left.values).length || left.title !== undefined) box[rowId] = left;
    else delete box[rowId];
    this.saveOutbox(box);
  }

  private again = false;

  async replay(quiet = false): Promise<void> {
    if (this.replaying) {
      this.again = true;
      return this.replaying;
    }
    this.replaying = (async () => {
      const had = this.queued();
      const box = this.outbox();
      let offline = false;
      let held = false;
      const made = this.creates();
      for (const [id, c] of Object.entries(made).sort(([, a], [, b]) => a.at - b.at)) {
        try {
          const r = await this.api.collections.createRow(c.col, c.body);
          for (const s of this.sessions) if (s.collectionId === c.col) s.scheduleRefresh([r.row.id]);
        } catch (e) {
          if (unsent(e)) {
            held = true;
            offline = !e.status;
            if (offline) break;
            continue;
          }
          this.onError(e);
        }
        delete made[id];
        this.saveCreates();
      }
      const ids = offline ? [] : Object.keys(box).sort((a, b) => (box[a]?.at ?? 0) - (box[b]?.at ?? 0));
      for (const rowId of ids) {
        const q = box[rowId];
        if (!q || made[rowId]) continue;
        const body: RowBody = {};
        if (q.title !== undefined) body.title = q.title;
        if (Object.keys(q.values).length) body.values = q.values;
        try {
          const row = await this.sendRow(rowId, body);
          this.settle(rowId, q);
          this.patchSessions(this.overlay(row));
        } catch (e) {
          if (unsent(e)) {
            held = true;
            offline = !e.status;
            if (offline) break;
            continue;
          }
          this.settle(rowId, q);
          this.onError(e);
        }
      }
      const dels = this.deletes();
      const byCol = new Map<string, string[]>();
      for (const [id, col] of Object.entries(dels)) byCol.set(col, [...(byCol.get(col) ?? []), id]);
      for (const [col, list] of offline ? [] : byCol) {
        try {
          await this.api.collections.deleteRows(col, list);
        } catch (e) {
          if (unsent(e)) {
            held = true;
            if (!e.status) break;
            continue;
          }
          this.onError(e);
        }
        for (const id of list) delete dels[id];
        this.saveDeletes();
        for (const s of this.sessions) if (s.collectionId === col) s.scheduleRefresh([]);
      }
      if (held) this.retryLater();
      else {
        this.retries = 0;
        clearTimeout(this.retryTimer);
      }
      const left = this.queued();
      if (had && (!quiet || !left)) this.onQueued?.(left);
    })().finally(() => {
      this.replaying = null;
      if (this.again) {
        this.again = false;
        void this.replay(true);
      }
    });
    return this.replaying;
  }

  position(rowId: string, props: string[]): RowTarget | null {
    for (const s of this.sessions) {
      const row = s.rows.get(rowId);
      if (!row) continue;
      const lists = s.lanes ? s.lanes.flatMap((l) => l.groups.map((g) => g.rows)) : s.groups ? s.groups.map((g) => g.rows) : [s.ordered()];
      const list = lists.find((l) => l.includes(rowId)) ?? [];
      const i = list.indexOf(rowId);
      const out: RowTarget = {};
      if (i > 0) out.after_id = list[i - 1] as string;
      else if (list[i + 1]) out.before_id = list[i + 1] as string;
      if (props.length) out.values = Object.fromEntries(props.map((p) => [p, row.values[p] ?? null]));
      return out;
    }
    return null;
  }

  async moveRow(colId: string, rowId: string, target: RowTarget, prior = this.position(rowId, Object.keys(target.values ?? {}))): Promise<RowData> {
    const body: { before_id?: string; after_id?: string; values?: Record<string, unknown>; move: boolean } = { move: true };
    if (target.before_id) body.before_id = target.before_id;
    if (target.after_id) body.after_id = target.after_id;
    if (target.values) body.values = target.values;
    if (this.outbox()[rowId]) await this.replay(true);
    const r = await this.api.collections.updateRow(rowId, body);
    this.patchSessions(r.row);
    const moved = (to: RowTarget) => () => this.moveRow(colId, rowId, to).then(() => this.refreshCol(colId));
    if (prior) this.record(colId, `move:${rowId}`, moved(prior), moved(target));
    return r.row;
  }

  private refreshCol(colId: string): void {
    for (const s of this.sessions) if (s.collectionId === colId) s.scheduleRefresh([]);
  }

  private past: HistoryStep[] = [];
  private future: HistoryStep[] = [];
  private undoing = false;
  private historyJob: Promise<void> = Promise.resolve();

  private record(col: string, key: string, undo: () => unknown, redo: () => unknown): void {
    if (this.undoing) return;
    const at = Date.now();
    const last = this.past[this.past.length - 1];
    if (last && last.key === key && at - last.at < 1000) Object.assign(last, { at, redo });
    else if (this.past.push({ col, key, at, undo, redo }) > 100) this.past.shift();
    this.future = [];
  }

  private forget(col: string): void {
    this.past = this.past.filter((s) => s.col !== col);
    this.future = this.future.filter((s) => s.col !== col);
  }

  canUndo(redo = false): boolean {
    return this.sessions.size > 0 && (redo ? this.future : this.past).length > 0;
  }

  undo(redo = false): Promise<void> {
    const from = redo ? this.future : this.past;
    const s = this.canUndo(redo) ? from.pop() : undefined;
    if (!s) return this.historyJob;
    this.historyJob = this.historyJob.then(async () => {
      this.undoing = true;
      try {
        await (redo ? s.redo() : s.undo());
        s.at = 0;
        (redo ? this.past : this.future).push(s);
      } catch (e) {
        this.onError(e);
      } finally {
        this.undoing = false;
      }
    });
    return this.historyJob;
  }

  private async restoreRows(colId: string, ids: string[]): Promise<void> {
    for (const id of ids) await this.api.pages.restore(id);
    this.refreshCol(colId);
  }

  async createRow(colId: string, body: { title?: string; values?: Record<string, unknown>; before_id?: string; after_id?: string; top?: boolean } = {}): Promise<RowData> {
    let r: { row: RowData };
    try {
      r = await this.api.collections.createRow(colId, body);
    } catch (e) {
      if (!(e instanceof ApiError && e.status === 0)) throw e;
      const id = newRowId();
      const creates = this.creates();
      creates[id] = { col: colId, body: { ...body, id }, at: Date.now() };
      this.saveCreates();
      const row = localRow(id, creates[id]!);
      setTimeout(() => {
        for (const s of this.sessions) if (s.collectionId === colId) s.insertLocal(row, !!body.top);
      }, 0);
      this.onQueued?.(this.queued());
      return row;
    }
    for (const s of this.sessions) if (s.collectionId === colId) s.scheduleRefresh([r.row.id]);
    const id = r.row.id;
    this.record(colId, `add:${id}`, () => this.deleteRows(colId, [id]), () => this.restoreRows(colId, [id]));
    return r.row;
  }

  private creates(): Record<string, CreateEntry> {
    if (!this.made) {
      try {
        const v = this.owner ? JSON.parse(localStorage.getItem(this.key(CREATE_KEY)) ?? "{}") : {};
        this.made = v && typeof v === "object" ? (v as Record<string, CreateEntry>) : {};
      } catch {
        this.made = {};
      }
    }
    return this.made;
  }

  private saveCreates(): void {
    if (!this.owner) return;
    try {
      const c = this.creates();
      if (Object.keys(c).length) localStorage.setItem(this.key(CREATE_KEY), JSON.stringify(c));
      else localStorage.removeItem(this.key(CREATE_KEY));
    } catch {
      return;
    }
  }

  localRows(colId: string): RowData[] {
    return Object.entries(this.creates())
      .filter(([, c]) => c.col === colId)
      .sort(([, a], [, b]) => a.at - b.at)
      .map(([id, c]) => this.overlay(localRow(id, c)));
  }

  async deleteRows(colId: string, ids: string[]): Promise<void> {
    try {
      await this.api.collections.deleteRows(colId, ids);
    } catch (e) {
      if (!(e instanceof ApiError && e.status === 0)) throw e;
      const dels = this.deletes();
      const box = this.outbox();
      const made = this.creates();
      for (const id of ids) {
        if (made[id]) delete made[id];
        else dels[id] = colId;
        delete box[id];
      }
      this.saveCreates();
      this.saveDeletes();
      this.saveOutbox(box);
      for (const s of this.sessions) if (s.collectionId === colId) s.hide(ids);
      this.onQueued?.(this.queued());
      return;
    }
    this.refreshCol(colId);
    this.record(colId, `del:${ids.join()}`, () => this.restoreRows(colId, ids), () => this.deleteRows(colId, ids));
  }

  private deletes(): Record<string, string> {
    if (!this.dels) {
      try {
        const v = this.owner ? JSON.parse(localStorage.getItem(this.key(DELETE_KEY)) ?? "{}") : {};
        this.dels = v && typeof v === "object" ? (v as Record<string, string>) : {};
      } catch {
        this.dels = {};
      }
    }
    return this.dels;
  }

  private saveDeletes(): void {
    if (!this.owner) return;
    try {
      const d = this.deletes();
      if (Object.keys(d).length) localStorage.setItem(this.key(DELETE_KEY), JSON.stringify(d));
      else localStorage.removeItem(this.key(DELETE_KEY));
    } catch {
      return;
    }
  }

  deletedLocally(id: string): boolean {
    return id in this.deletes();
  }

  apply(e: LiveEvent): void {
    if (e.type !== "collection") return;
    this.firstPages.clear();
    if (e.what === "schema" || e.what === "views") {
      if (this.cols.has(e.collection_id)) void this.load(e.collection_id, true).catch(() => undefined);
      if (e.what === "schema") for (const s of this.sessions) if (s.collectionId === e.collection_id) s.scheduleRefresh([]);
      return;
    }
    const ids = (e.ids ?? []).filter((x) => x !== "*");
    for (const s of this.sessions) {
      if (s.collectionId !== e.collection_id) continue;
      if (ids.length && ids.every((id) => this.pending.has(id))) continue;
      s.scheduleRefresh(ids);
    }
  }

  resync(): void {
    void this.replay().finally(() => {
      for (const id of this.cols.keys()) void this.load(id, true).catch(() => undefined);
      for (const s of this.sessions) s.scheduleRefresh([]);
    });
  }
}
