import { DOMSerializer, type Node as PMNode } from "prosemirror-model";
import { NodeSelection, Plugin } from "prosemirror-state";
import type { EditorView, NodeView } from "prosemirror-view";
import { insertBlock } from "./commands";
import type { EditorCtx } from "./context";
import { registerNodeView } from "./nodeviews";

type Panel = typeof import("./cite-panel");

let panel: Promise<Panel> | null = null;

function loadPanel(): Promise<Panel> {
  panel ??= import("./cite-panel").catch((e: unknown) => {
    panel = null;
    throw e;
  });
  return panel;
}

export function openCitation(ctx: EditorCtx, view: EditorView, pos?: number): void {
  void loadPanel().then((m) => m.citationDialog(ctx, view, pos), ctx.engine.reportError);
}

export function openBibliography(ctx: EditorCtx, view: EditorView, insert: boolean): void {
  void loadPanel().then((m) => m.bibliographyDialog(ctx, view, insert ? (node) => void insertBlock(view, node) : undefined), ctx.engine.reportError);
}

class CiteView implements NodeView {
  readonly dom: HTMLElement;

  constructor(
    private node: PMNode,
    view: EditorView,
    getPos: () => number | undefined,
    ctx: EditorCtx,
  ) {
    this.dom = this.draw();
    const edit = (e: Event) => {
      e.preventDefault();
      if (!view.editable || !ctx.writable() || (e as MouseEvent).detail > 1) return;
      if (this.node.isInline) openCitation(ctx, view, getPos());
      else openBibliography(ctx, view, false);
    };
    this.dom.addEventListener("click", edit);
    this.dom.addEventListener("cite-edit", edit);
    this.dress();
  }

  private draw(): HTMLElement {
    return DOMSerializer.renderSpec(document, this.node.type.spec.toDOM!(this.node)).dom as HTMLElement;
  }

  private dress(): void {
    const { node } = this;
    void import("./cite-view").then((m) => node === this.node && m.dress(this.dom, node), () => undefined);
  }

  update(node: PMNode): boolean {
    if (node.type !== this.node.type) return false;
    if (node.attrs !== this.node.attrs) {
      this.node = node;
      const next = this.draw();
      for (const n of ["data-block", "data-stale"]) if (!next.hasAttribute(n)) this.dom.removeAttribute(n);
      for (const a of Array.from(next.attributes)) if (a.name !== "class") this.dom.setAttribute(a.name, a.value);
      this.dom.replaceChildren(...Array.from(next.childNodes));
      this.dress();
    }
    return true;
  }

  selectNode(): void {
    this.dom.classList.add("is-selected");
  }

  deselectNode(): void {
    this.dom.classList.remove("is-selected");
  }

  stopEvent(e: Event): boolean {
    return this.node.isInline && (e.type === "click" || e.type === "mousedown");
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
        const dom = e.key === "Enter" && sel instanceof NodeSelection && /^(citation|bibliography)$/.test(sel.node.type.name) ? view.nodeDOM(sel.from) : null;
        return !!dom && !dom.dispatchEvent(new Event("cite-edit", { cancelable: true }));
      },
    },
  });
}

for (const name of ["citation", "bibliography"]) registerNodeView(name, (ctx) => (node, view, getPos) => new CiteView(node, view, getPos, ctx));
