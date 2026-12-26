import { DOMSerializer, type Node as PMNode } from "prosemirror-model";
import { NodeSelection, Plugin } from "prosemirror-state";
import type { EditorView, NodeView } from "prosemirror-view";
import { type BibEntry, readList, type RichRun, richSpec } from "../../engine/doc/schema";
import { t } from "../../engine/i18n";
import { h, setAttr } from "../../ui/dom";
import { insertBlock } from "./commands";
import type { EditorCtx } from "./context";
import { registerNodeView } from "./nodeviews";

type Panel = typeof import("./cite-panel");
type GetPos = () => number | undefined;

export interface CiteSource {
  id: string;
  csl?: Record<string, unknown>;
  locator?: string;
  label?: string;
}

let panel: Promise<Panel> | null = null;

function loadPanel(): Promise<Panel> {
  panel ??= import("./cite-panel").catch((e: unknown) => {
    panel = null;
    throw e;
  });
  return panel;
}

export function openCitation(ctx: EditorCtx, view: EditorView, pos?: number): void {
  void loadPanel().then((m) => m.citationDialog(ctx, view, pos, sourceTitle),ctx.engine.reportError);
}

export function openBibliography(ctx: EditorCtx, view: EditorView, insert: boolean): void {
  void loadPanel().then((m) => m.bibliographyDialog(ctx, view, insert ? (node) => void insertBlock(view, node) : undefined),ctx.engine.reportError);
}

function richNodes(runs: RichRun[] | undefined, text: string): Node[] {
  return richSpec(runs, text).map((s) => DOMSerializer.renderSpec(document, s).dom);
}

function sourceTitle(s: CiteSource): string {
  const title = typeof s.csl?.title === "string" ? s.csl.title : "";
  const parts = (s.csl?.issued as { "date-parts"?: unknown[][] } | undefined)?.["date-parts"];
  const year = parts?.[0]?.[0];
  return [title || t("Untitled"), year ? String(year) : ""].filter(Boolean).join(", ");
}

class CitationView implements NodeView {
  readonly dom: HTMLElement;
  private sig = "";

  constructor(
    private node: PMNode,
    private readonly view: EditorView,
    private readonly getPos: GetPos,
    private readonly ctx: EditorCtx,
  ) {
    this.dom = h("span", { class: "citation", attrs: { contenteditable: "false" } });
    this.dom.addEventListener("click", (e) => {
      e.preventDefault();
      this.edit();
    });
    this.dom.addEventListener("cite-edit", () => this.edit());
    this.paint();
  }

  private paint(): void {
    const { items, text, rich, stale } = this.node.attrs;
    const sig = [items, text, rich, stale].join("\u0000");
    if (sig === this.sig) return;
    this.sig = sig;
    this.dom.replaceChildren(...richNodes(rich ? readList<RichRun>(rich) : undefined, String(text || t("Citation"))));
    const titles = readList<CiteSource>(items).map(sourceTitle);
    setAttr(this.dom, "data-stale", stale ? "true" : null);
    setAttr(this.dom, "title", [...titles, stale ? t("Update citations formats this again.") : ""].filter(Boolean).join("\n") || null);
  }

  private edit(): void {
    if (this.view.editable && this.ctx.writable()) openCitation(this.ctx, this.view, this.getPos());
  }

  update(node: PMNode): boolean {
    if (node.type !== this.node.type) return false;
    this.node = node;
    this.paint();
    return true;
  }

  selectNode(): void {
    this.dom.classList.add("is-selected");
  }

  deselectNode(): void {
    this.dom.classList.remove("is-selected");
  }

  stopEvent(e: Event): boolean {
    return e.type === "click" || e.type === "mousedown";
  }

  ignoreMutation(): boolean {
    return true;
  }
}

class BibliographyView implements NodeView {
  readonly dom: HTMLElement;
  private sig = "";

  constructor(
    private node: PMNode,
    private readonly view: EditorView,
    private readonly ctx: EditorCtx,
  ) {
    this.dom = h("div", { class: "bibliography", attrs: { contenteditable: "false" } });
    this.dom.addEventListener("click", () => this.edit());
    this.dom.addEventListener("cite-edit", () => this.edit());
    this.paint();
  }

  private paint(): void {
    setAttr(this.dom, "data-block", this.node.attrs.id ? String(this.node.attrs.id) : null);
    const raw = String(this.node.attrs.entries ?? "");
    if (raw === this.sig) return;
    this.sig = raw;
    const list = readList<BibEntry>(raw);
    if (list.length) this.dom.replaceChildren(...list.map((e) => h("p", { class: "bibliography__entry" }, ...richNodes(e.rich, String(e.text ?? "")))));
    else this.dom.replaceChildren(h("p", { class: "bibliography__empty", text: t("Sources cited on this page are listed here.") }));
  }

  private edit(): void {
    if (this.view.editable && this.ctx.writable()) openBibliography(this.ctx, this.view, false);
  }

  update(node: PMNode): boolean {
    if (node.type !== this.node.type) return false;
    this.node = node;
    this.paint();
    return true;
  }

  selectNode(): void {
    this.dom.classList.add("is-selected");
  }

  deselectNode(): void {
    this.dom.classList.remove("is-selected");
  }

  ignoreMutation(): boolean {
    return true;
  }
}

export function citeKeys(): Plugin {
  return new Plugin({
    props: {
      handleKeyDown(view, e) {
        const sel = view.state.selection;
        if (e.key !== "Enter" || !(sel instanceof NodeSelection)) return false;
        if (sel.node.type.name !== "citation" && sel.node.type.name !== "bibliography") return false;
        const dom = view.nodeDOM(sel.from);
        if (!(dom instanceof HTMLElement)) return false;
        dom.dispatchEvent(new CustomEvent("cite-edit"));
        return true;
      },
    },
  });
}

registerNodeView("citation", (ctx) => (node, view, getPos) => new CitationView(node, view, getPos, ctx));
registerNodeView("bibliography", (ctx) => (node, view) => new BibliographyView(node, view, ctx));
