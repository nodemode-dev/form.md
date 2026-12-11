type Mermaid = (typeof import("mermaid"))["default"];

interface RenderRequest {
  type: "render";
  id: string;
  code: string;
  theme?: string;
}

const MAX_CODE = 1_000_000;

const stage = document.getElementById("stage") as HTMLElement;
let engine: Promise<Mermaid> | null = null;
let queue: Promise<unknown> = Promise.resolve();
let seq = 0;

const PALETTE = {
  dark: ["#a78bfa", "#60a5fa", "#2dd4bf", "#4ade80", "#fbbf24", "#fb923c", "#fb7185", "#f472b6", "#22d3ee", "#a3e635", "#9a8cff", "#94a3b8"],
  neutral: ["#7c3aed", "#2563eb", "#0f766e", "#15803d", "#b45309", "#c2410c", "#be123c", "#be185d", "#0e7490", "#4d7c0f", "#5a46e0", "#64748b"],
};

interface SankeySize {
  width: number;
  height: number;
}

function csvCells(line: string): string[] {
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

function sankeySize(code: string): SankeySize | null {
  const lines = code.split("\n").map((l) => l.trim());
  const head = lines.findIndex((l) => l && !l.startsWith("%%"));
  if (head < 0 || !/^sankey(-beta)?$/.test(lines[head] ?? "")) return null;
  const next = new Map<string, Set<string>>();
  const nodes = new Set<string>();
  const into = new Map<string, number>();
  for (const line of lines.slice(head + 1)) {
    if (!line || line.startsWith("%%")) continue;
    const [a, b] = csvCells(line);
    if (!a || !b) continue;
    nodes.add(a);
    nodes.add(b);
    const out = next.get(a) ?? new Set<string>();
    next.set(a, out);
    if (!out.has(b)) {
      out.add(b);
      into.set(b, (into.get(b) ?? 0) + 1);
    }
  }
  if (!nodes.size) return null;
  const depth = new Map<string, number>();
  const queue = [...nodes].filter((n) => !into.get(n));
  for (const n of queue) depth.set(n, 0);
  const left = new Map(into);
  for (let i = 0; i < queue.length; i++) {
    const n = queue[i] ?? "";
    for (const m of next.get(n) ?? []) {
      depth.set(m, Math.max(depth.get(m) ?? 0, (depth.get(n) ?? 0) + 1));
      const k = (left.get(m) ?? 1) - 1;
      left.set(m, k);
      if (k === 0) queue.push(m);
    }
  }
  const perColumn = new Map<number, number>();
  for (const n of nodes) {
    const d = depth.get(n) ?? 0;
    perColumn.set(d, (perColumn.get(d) ?? 0) + 1);
  }
  const columns = Math.max(1, perColumn.size);
  const busiest = Math.max(...perColumn.values());
  return { width: Math.max(900, columns * 300), height: Math.max(420, busiest * 34 + 80) };
}

function settings(theme: "dark" | "neutral", sankey: SankeySize | null) {
  const pal = PALETTE[theme];
  const pie = Object.fromEntries(pal.map((c, i) => [`pie${i + 1}`, c]));
  return {
    startOnLoad: false,
    securityLevel: "strict",
    theme,
    themeVariables: { ...pie, pieStrokeColor: theme === "dark" ? "#111113" : "#ffffff", xyChart: { plotColorPalette: pal.join(", ") } },
    deterministicIds: true,
    fontFamily: "Arial, Helvetica, sans-serif",
    htmlLabels: false,
    maxTextSize: MAX_CODE,
    maxEdges: 20_000,
    flowchart: { htmlLabels: false },
    ...(sankey ? { sankey: { width: sankey.width, height: sankey.height, useMaxWidth: false, showValues: true, nodePadding: 14, linkColor: "gradient", nodeAlignment: "justify" as const } } : {}),
  } as const;
}

function load(): Promise<Mermaid> {
  engine ??= import("mermaid").then((m) => m.default);
  return engine;
}

function fit(svg: string): { svg: string; w: number; h: number } {
  const doc = new DOMParser().parseFromString(svg, "image/svg+xml");
  const root = doc.documentElement;
  const box = (root.getAttribute("viewBox") ?? "").split(/[\s,]+/).map(Number);
  const w = Math.ceil(box[2] ?? 0) || 600;
  const h = Math.ceil(box[3] ?? 0) || 400;
  root.setAttribute("width", String(w));
  root.setAttribute("height", String(h));
  root.removeAttribute("style");
  root.setAttribute("xmlns", "http://www.w3.org/2000/svg");
  return { svg: new XMLSerializer().serializeToString(root), w, h };
}

async function render(req: RenderRequest): Promise<void> {
  const id = `diagram${++seq}`;
  try {
    const mermaid = await load();
    mermaid.initialize(settings(req.theme === "dark" ? "dark" : "neutral", sankeySize(req.code)));
    const { svg } = await mermaid.render(id, req.code, stage);
    parent.postMessage({ type: "done", id: req.id, ...fit(svg) }, "*");
  } catch (e) {
    const message = e instanceof Error ? e.message : String(e);
    parent.postMessage({ type: "error", id: req.id, message: message.slice(0, 600) }, "*");
  } finally {
    document.getElementById(id)?.remove();
    document.getElementById(`d${id}`)?.remove();
    stage.replaceChildren();
  }
}

addEventListener("message", (e: MessageEvent) => {
  if (e.source !== parent) return;
  const d = e.data as RenderRequest | null;
  if (!d || d.type !== "render" || typeof d.id !== "string" || typeof d.code !== "string") return;
  if (d.code.length > MAX_CODE) {
    parent.postMessage({ type: "error", id: d.id, message: `This diagram is ${d.code.length.toLocaleString("en")} characters; the most that can be drawn is ${MAX_CODE.toLocaleString("en")}.` }, "*");
    return;
  }
  queue = queue.then(() => render(d));
});

parent.postMessage({ type: "ready" }, "*");
