import { t } from "../../engine/i18n";
import { h, setAttr, setText } from "../../ui/dom";
import { iconNode } from "../../ui/icons";
import type { Drawing } from "./diagram";

export interface Renderer {
  draw(code: string, dark: boolean): Promise<Drawing>;
  dark(): boolean;
  watch(fn: () => void): () => void;
}

export interface Flow {
  source: string;
  target: string;
  value: number;
}

const MIN_ZOOM = 0.05;
const MAX_ZOOM = 8;
const STEP = 1.25;
const MAX_STAGE = 0.7;
const BUSY = 80;
const TOP_CHOICES = [25, 50, 100];

function csvCell(v: string): string {
  return /[",\n]/.test(v) ? `"${v.replace(/"/g, '""')}"` : v;
}

export function topFlows(flows: Flow[], n: number): string {
  const kept = [...flows].sort((a, b) => b.value - a.value).slice(0, n);
  return ["sankey-beta", "", ...kept.map((f) => `${csvCell(f.source)},${csvCell(f.target)},${f.value}`)].join("\n");
}

function cells(line: string): string[] {
  const out: string[] = [];
  let cur = "";
  let quoted = false;
  for (let i = 0; i < line.length; i++) {
    const ch = line[i];
    if (quoted) {
      if (ch === '"' && line[i + 1] === '"') {
        cur += '"';
        i++;
      } else if (ch === '"') quoted = false;
      else cur += ch;
    } else if (ch === '"') quoted = true;
    else if (ch === ",") {
      out.push(cur.trim());
      cur = "";
    } else cur += ch;
  }
  out.push(cur.trim());
  return out;
}

export function sankeyFlows(code: string): Flow[] | null {
  const lines = code.split("\n").map((l) => l.trim());
  const head = lines.findIndex((l) => l && !l.startsWith("%%"));
  if (head < 0 || !/^sankey(-beta)?$/.test(lines[head] ?? "")) return null;
  const out: Flow[] = [];
  for (const line of lines.slice(head + 1)) {
    if (!line || line.startsWith("%%")) continue;
    const [source, target, raw] = cells(line);
    const value = Number(raw);
    if (source && target && Number.isFinite(value)) out.push({ source, target, value });
  }
  return out;
}

const fmt = (n: number) => n.toLocaleString(undefined, { maximumFractionDigits: 2 });
const pct = (n: number) => `${(n * 100).toLocaleString(undefined, { maximumFractionDigits: 1 })}%`;

interface Column<R> {
  label: string;
  num?: boolean;
  get: (r: R) => string | number;
  show?: (r: R) => string;
  bar?: (r: R) => number;
}

class SortTable<R> {
  readonly dom: HTMLElement;
  private body: HTMLTableSectionElement;
  private headCells: HTMLElement[] = [];
  private sortBy: number;
  private desc = true;
  private filter = "";
  private rows: R[] = [];
  private count: HTMLElement;

  constructor(
    private readonly cols: Column<R>[],
    defaultSort: number,
    private readonly text: (r: R) => string,
  ) {
    this.sortBy = defaultSort;
    const search = h("input", { class: "dview__search", attrs: { type: "search", placeholder: t("Filter"), "aria-label": t("Filter") } });
    search.addEventListener("input", () => {
      this.filter = search.value.trim().toLowerCase();
      this.paint();
    });
    const tr = h("tr");
    cols.forEach((c, i) => {
      const b = h("button", { class: "dview__sort", attrs: { type: "button" }, text: c.label });
      b.addEventListener("click", () => {
        if (this.sortBy === i) this.desc = !this.desc;
        else {
          this.sortBy = i;
          this.desc = !!c.num;
        }
        this.paint();
      });
      const th = h("th", { attrs: { scope: "col", "data-num": c.num ? "true" : "false" } }, b);
      this.headCells.push(th);
      tr.append(th);
    });
    this.body = h("tbody");
    this.count = h("p", { class: "dview__count" });
    this.dom = h("div", { class: "dview__table" }, h("div", { class: "dview__head" }, search, this.count), h("div", { class: "dview__scroll" }, h("table", {}, h("thead", {}, tr), this.body)));
  }

  set(rows: R[]): void {
    this.rows = rows;
    this.paint();
  }

  private paint(): void {
    const col = this.cols[this.sortBy];
    if (!col) return;
    const shown = this.rows.filter((r) => !this.filter || this.text(r).toLowerCase().includes(this.filter));
    shown.sort((a, b) => {
      const x = col.get(a);
      const y = col.get(b);
      const c = typeof x === "number" && typeof y === "number" ? x - y : String(x).localeCompare(String(y));
      return this.desc ? -c : c;
    });
    this.headCells.forEach((th, i) => setAttr(th, "aria-sort", i === this.sortBy ? (this.desc ? "descending" : "ascending") : null));
    setText(this.count, shown.length === this.rows.length ? `${fmt(this.rows.length)} ${t("rows")}` : `${fmt(shown.length)} / ${fmt(this.rows.length)} ${t("rows")}`);
    const frag = document.createDocumentFragment();
    for (const r of shown.slice(0, 2000)) {
      const tr = h("tr");
      for (const c of this.cols) {
        const td = h("td", { attrs: { "data-num": c.num ? "true" : "false" } });
        const label = c.show ? c.show(r) : String(c.get(r));
        if (c.bar) {
          const bar = h("span", { class: "dview__bar" });
          bar.style.setProperty("--w", `${Math.max(0, Math.min(1, c.bar(r))) * 100}%`);
          td.append(bar, h("span", { text: label }));
        } else td.textContent = label;
        tr.append(td);
      }
      frag.append(tr);
    }
    this.body.replaceChildren(frag);
  }
}

interface NodeRow {
  name: string;
  into: number;
  out: number;
}

export class DiagramCanvas {
  readonly dom: HTMLElement;
  readonly tools: HTMLElement;
  private stage: HTMLElement;
  private layer: HTMLElement;
  private zoomLabel: HTMLButtonElement;
  private tabs: HTMLElement;
  private links: SortTable<Flow & { share: number }>;
  private nodes: SortTable<NodeRow>;
  private panes: Record<string, HTMLElement>;
  private view = "diagram";
  private w = 0;
  private hgt = 0;
  private scale = 1;
  private x = 0;
  private y = 0;
  private fitted = true;
  private full = false;
  private drag: { id: number; x: number; y: number; ox: number; oy: number } | null = null;
  private resize: ResizeObserver;
  private flowsOf = "";
  private maxLink = 0;
  private maxNode = 0;
  private flows: Flow[] = [];
  private top = 0;
  private topBox: HTMLElement;
  private note: HTMLElement;
  private alt: HTMLImageElement;
  private fullSize = { w: 0, h: 0 };
  private altSeq = 0;
  private unwatch: () => void;

  constructor(
    private readonly img: HTMLImageElement,
    private readonly render: Renderer,
  ) {
    const btn = (label: string, tip: string, run: () => void, child?: Node) => {
      const b = h("button", { class: "dview__btn", attrs: { type: "button", "aria-label": tip, "data-tip": tip } }, child ?? label);
      b.addEventListener("click", run);
      return b;
    };
    this.zoomLabel = btn("100%", t("Fit to view"), () => this.fit());
    this.zoomLabel.classList.add("dview__zoom");
    const zoom = h(
      "div",
      { class: "dview__group", attrs: { role: "group", "aria-label": t("Zoom") } },
      btn("−", t("Zoom out"), () => this.zoomBy(1 / STEP)),
      this.zoomLabel,
      btn("+", t("Zoom in"), () => this.zoomBy(STEP)),
      btn("1:1", t("Actual size"), () => this.zoomTo(1)),
    );
    const fullBtn = btn("", t("Full screen"), () => this.setFull(!this.full), iconNode("expand"));
    this.tabs = h("div", { class: "dview__tabs", attrs: { role: "tablist", "aria-label": t("View") } });
    this.topBox = h("div", { class: "dview__group dview__top", attrs: { role: "group", "aria-label": t("Flows shown") } });
    this.note = h("p", { class: "dview__note" });
    this.note.hidden = true;
    this.tools = h("div", { class: "dview__tools" }, this.tabs, this.topBox, h("span", { class: "dview__spacer" }), zoom, fullBtn);
    this.alt = h("img", { class: "diagram__img dview__alt", attrs: { alt: "", decoding: "async" } });
    this.alt.hidden = true;
    this.layer = h("div", { class: "dview__layer" }, img, this.alt);
    this.stage = h("div", { class: "dview__stage", attrs: { tabindex: "0", "aria-label": t("Diagram. Drag to move, Ctrl or Command and scroll to zoom.") } }, this.layer);
    this.links = new SortTable<Flow & { share: number }>(
      [
        { label: t("From"), get: (r) => r.source },
        { label: t("To"), get: (r) => r.target },
        { label: t("Value"), num: true, get: (r) => r.value, show: (r) => fmt(r.value), bar: (r) => r.value / (this.maxLink || 1) },
        { label: t("Share of From"), num: true, get: (r) => r.share, show: (r) => pct(r.share) },
      ],
      2,
      (r) => `${r.source} ${r.target}`,
    );
    this.nodes = new SortTable<NodeRow>(
      [
        { label: t("Node"), get: (r) => r.name },
        { label: t("In"), num: true, get: (r) => r.into, show: (r) => fmt(r.into), bar: (r) => r.into / (this.maxNode || 1) },
        { label: t("Out"), num: true, get: (r) => r.out, show: (r) => fmt(r.out), bar: (r) => r.out / (this.maxNode || 1) },
        { label: t("Continued"), num: true, get: (r) => (r.into ? r.out / r.into : 0), show: (r) => (r.into ? pct(Math.min(1, r.out / r.into)) : "") },
      ],
      1,
      (r) => r.name,
    );
    this.panes = { diagram: this.stage, links: this.links.dom, nodes: this.nodes.dom };
    this.links.dom.hidden = true;
    this.nodes.dom.hidden = true;
    this.dom = h("div", { class: "dview", attrs: { "data-view": "diagram" } }, this.tools, this.note, this.stage, this.links.dom, this.nodes.dom);
    this.unwatch = render.watch(() => {
      if (this.top) this.drawTop();
    });
    this.setTabs(false);
    this.wire();
    this.resize = new ResizeObserver(() => {
      if (this.fitted) this.fit();
      else this.layout();
    });
    this.resize.observe(this.stage);
  }

  private setTabs(sankey: boolean): void {
    const list: [string, string][] = sankey
      ? [
          ["diagram", t("Diagram")],
          ["links", t("Flows")],
          ["nodes", t("Nodes")],
        ]
      : [];
    this.tabs.replaceChildren(
      ...list.map(([id, label]) => {
        const b = h("button", { class: "dview__tab", attrs: { type: "button", role: "tab", "data-tab": id, "aria-selected": id === this.view ? "true" : "false" }, text: label });
        b.addEventListener("click", () => this.show(id));
        return b;
      }),
    );
    if (!sankey && this.view !== "diagram") this.show("diagram");
  }

  private show(id: string): void {
    this.view = id;
    setAttr(this.dom, "data-view", id);
    for (const b of Array.from(this.tabs.children) as HTMLElement[]) setAttr(b, "aria-selected", b.dataset.tab === id ? "true" : "false");
    for (const [k, el] of Object.entries(this.panes)) el.hidden = k !== id;
    this.note.hidden = id !== "diagram" || !this.top;
    if (id === "diagram") this.fit();
  }

  setSource(code: string): void {
    if (code === this.flowsOf) return;
    this.flowsOf = code;
    const flows = sankeyFlows(code);
    this.setTabs(!!flows && flows.length > 0);
    this.flows = flows ?? [];
    this.paintTop(this.flows.length > BUSY ? (this.top || 50) : 0);
    if (!flows) return;
    const outOf = new Map<string, number>();
    const inTo = new Map<string, number>();
    for (const f of flows) {
      outOf.set(f.source, (outOf.get(f.source) ?? 0) + f.value);
      inTo.set(f.target, (inTo.get(f.target) ?? 0) + f.value);
    }
    this.maxLink = Math.max(0, ...flows.map((f) => f.value));
    this.links.set(flows.map((f) => ({ ...f, share: f.value / (outOf.get(f.source) || 1) })));
    const names = new Set([...outOf.keys(), ...inTo.keys()]);
    const rows = [...names].map((name) => ({ name, into: inTo.get(name) ?? 0, out: outOf.get(name) ?? 0 }));
    this.maxNode = Math.max(0, ...rows.map((r) => Math.max(r.into, r.out)));
    this.nodes.set(rows);
  }

  setSize(w: number, hgt: number): void {
    this.fullSize = { w, h: hgt };
    if (!this.top) this.useSize(w, hgt);
  }

  private useSize(w: number, hgt: number): void {
    if (w === this.w && hgt === this.hgt) return;
    this.w = w;
    this.hgt = hgt;
    this.fit();
  }

  private paintTop(n: number): void {
    const many = this.flows.length > TOP_CHOICES[0]!;
    this.topBox.hidden = !many;
    if (!many) n = 0;
    const choices = TOP_CHOICES.filter((c) => c < this.flows.length);
    this.topBox.replaceChildren(
      h("span", { class: "dview__label", text: t("Show") }),
      ...[...choices, 0].map((c) => {
        const b = h("button", { class: "dview__tab", attrs: { type: "button", "aria-pressed": c === n ? "true" : "false" }, text: c ? `${t("Top")} ${c}` : t("All") });
        b.addEventListener("click", () => this.paintTop(c));
        return b;
      }),
    );
    const changed = n !== this.top;
    this.top = n;
    if (!n) {
      this.note.hidden = true;
      this.alt.hidden = true;
      this.img.hidden = false;
      if (this.fullSize.w) this.useSize(this.fullSize.w, this.fullSize.h);
      return;
    }
    const total = this.flows.reduce((a, f) => a + f.value, 0);
    const shown = [...this.flows].sort((a, b) => b.value - a.value).slice(0, n).reduce((a, f) => a + f.value, 0);
    setText(this.note, `${t("Showing the")} ${fmt(Math.min(n, this.flows.length))} ${t("largest of")} ${fmt(this.flows.length)} ${t("flows")}, ${pct(total ? shown / total : 0)} ${t("of the total")}. ${t("All flows are in the Flows and Nodes tabs.")}`);
    this.note.hidden = this.view !== "diagram";
    if (changed || this.alt.hidden) this.drawTop();
  }

  private drawTop(): void {
    const seq = ++this.altSeq;
    const dark = this.render.dark();
    this.render.draw(topFlows(this.flows, this.top), dark).then(
      (d) => {
        if (seq !== this.altSeq || !this.top) return;
        this.alt.src = d.url;
        setAttr(this.alt, "data-tone", dark ? "dark" : null);
        this.alt.width = d.w;
        this.alt.height = d.h;
        this.alt.hidden = false;
        this.img.hidden = true;
        this.w = 0;
        this.useSize(d.w, d.h);
      },
      () => {
        if (seq === this.altSeq) this.paintTop(0);
      },
    );
  }

  private wire(): void {
    const s = this.stage;
    s.addEventListener("pointerdown", (e) => {
      if (e.button !== 0) return;
      this.drag = { id: e.pointerId, x: e.clientX, y: e.clientY, ox: this.x, oy: this.y };
      s.setPointerCapture(e.pointerId);
      s.classList.add("is-dragging");
      e.preventDefault();
    });
    s.addEventListener("pointermove", (e) => {
      if (!this.drag || e.pointerId !== this.drag.id) return;
      this.x = this.drag.ox + e.clientX - this.drag.x;
      this.y = this.drag.oy + e.clientY - this.drag.y;
      this.fitted = false;
      this.layout();
    });
    const end = (e: PointerEvent) => {
      if (!this.drag || e.pointerId !== this.drag.id) return;
      this.drag = null;
      s.classList.remove("is-dragging");
    };
    s.addEventListener("pointerup", end);
    s.addEventListener("pointercancel", end);
    s.addEventListener(
      "wheel",
      (e) => {
        if (!e.ctrlKey && !e.metaKey && !this.full) return;
        e.preventDefault();
        const r = s.getBoundingClientRect();
        const dy = Math.max(-60, Math.min(60, e.deltaMode === 1 ? e.deltaY * 20 : e.deltaY));
        this.zoomAt(this.scale * Math.exp(-dy * 0.004), e.clientX - r.left, e.clientY - r.top);
      },
      { passive: false },
    );
    s.addEventListener("dblclick", () => this.fit());
    s.addEventListener("keydown", (e) => {
      if (e.key === "+" || e.key === "=") this.zoomBy(STEP);
      else if (e.key === "-" || e.key === "_") this.zoomBy(1 / STEP);
      else if (e.key === "0") this.fit();
      else if (e.key === "Escape" && this.full) this.setFull(false);
      else if (e.key.startsWith("Arrow")) {
        const d = e.shiftKey ? 120 : 40;
        if (e.key === "ArrowLeft") this.x += d;
        if (e.key === "ArrowRight") this.x -= d;
        if (e.key === "ArrowUp") this.y += d;
        if (e.key === "ArrowDown") this.y -= d;
        this.fitted = false;
        this.layout();
      } else return;
      e.preventDefault();
    });
  }

  private onKey = (e: KeyboardEvent) => {
    if (e.key === "Escape") this.setFull(false);
  };

  private setFull(on: boolean): void {
    if (this.full === on) return;
    this.full = on;
    this.dom.classList.toggle("dview--full", on);
    if (on) document.addEventListener("keydown", this.onKey);
    else document.removeEventListener("keydown", this.onKey);
    requestAnimationFrame(() => {
      this.fit();
      if (on) this.stage.focus();
    });
  }

  private stageHeight(): number {
    if (this.full || !this.w) return this.stage.clientHeight;
    const width = this.stage.clientWidth || this.w;
    const natural = this.hgt * Math.min(1, width / this.w);
    return Math.max(160, Math.min(natural, innerHeight * MAX_STAGE));
  }

  fit(): void {
    if (!this.w || !this.hgt) return;
    if (!this.full) this.stage.style.blockSize = `${Math.round(this.stageHeight())}px`;
    const sw = this.stage.clientWidth;
    const sh = this.stage.clientHeight;
    if (!sw || !sh) return;
    this.scale = Math.min(1, sw / this.w, sh / this.hgt);
    this.x = (sw - this.w * this.scale) / 2;
    this.y = (sh - this.hgt * this.scale) / 2;
    this.fitted = true;
    this.layout();
  }

  private zoomBy(f: number): void {
    this.zoomAt(this.scale * f, this.stage.clientWidth / 2, this.stage.clientHeight / 2);
  }

  private zoomTo(s: number): void {
    this.zoomAt(s, this.stage.clientWidth / 2, this.stage.clientHeight / 2);
  }

  private zoomAt(next: number, cx: number, cy: number): void {
    const s = Math.max(MIN_ZOOM, Math.min(MAX_ZOOM, next));
    this.x = cx - ((cx - this.x) * s) / this.scale;
    this.y = cy - ((cy - this.y) * s) / this.scale;
    this.scale = s;
    this.fitted = false;
    this.layout();
  }

  private layout(): void {
    this.layer.style.transform = `translate(${this.x}px, ${this.y}px) scale(${this.scale})`;
    this.layer.style.inlineSize = `${this.w}px`;
    this.layer.style.blockSize = `${this.hgt}px`;
    setText(this.zoomLabel, `${Math.round(this.scale * 100)}%`);
  }

  destroy(): void {
    this.unwatch();
    this.resize.disconnect();
    document.removeEventListener("keydown", this.onKey);
  }
}
