import type { Node as PMNode } from "prosemirror-model";
import type { EditorView } from "prosemirror-view";
import type { FileInfo } from "../../engine";
import { t } from "../../engine/i18n";
import type { Rect } from "../../ui/floating";
import { chooseFiles } from "../../ui/form";
import type { BlockRef } from "./commands";
import type { EditorCtx } from "./context";
import type { PromptOptions } from "./popover";

export interface BlockEditDeps {
  openPrompt: (o: PromptOptions) => () => void;
  rect: (view: EditorView, pos: number) => Rect | null;
  upload: (form: FormData, onProgress: (p: number) => void) => Promise<FileInfo>;
  dims: (file: File) => Promise<{ w: number; h: number } | null>;
  nodeFor: (file: FileInfo, size: { w: number; h: number } | null) => PMNode;
  embedFor: (ctx: EditorCtx, url: string) => Promise<PMNode>;
  refetchBookmark: (ctx: EditorCtx, view: EditorView, id: string) => void;
  embedProvider: (url: string) => string;
}

function findById(view: EditorView, id: string): { node: PMNode; pos: number } | null {
  let out: { node: PMNode; pos: number } | null = null;
  view.state.doc.descendants((n, pos) => {
    if (!out && n.attrs.id === id) out = { node: n, pos };
    return !out;
  });
  return out;
}

function relink(d: BlockEditDeps, ctx: EditorCtx, view: EditorView, id: string, url: string): void {
  const found = id ? findById(view, id) : null;
  if (!found || !ctx.writable() || String(found.node.attrs.url ?? "") === url) return;
  if (found.node.type.name === "bookmark" && !d.embedProvider(url)) {
    view.dispatch(view.state.tr.setNodeMarkup(found.pos, undefined, { ...found.node.attrs, url, title: "", description: "", site: "", image: "", icon: "", fetched: false }));
    d.refetchBookmark(ctx, view, id);
    return;
  }
  void d.embedFor(ctx, url).then((node) => {
    const at = view.isDestroyed ? null : findById(view, id);
    if (at) view.dispatch(view.state.tr.replaceWith(at.pos, at.pos + at.node.nodeSize, node.type.create({ ...node.attrs, id }, node.content, node.marks)));
  }, ctx.engine.reportError);
}

export function renameFile(d: BlockEditDeps, view: EditorView, ref: BlockRef): void {
  d.openPrompt({
    label: t("Rename"),
    placeholder: t("File name"),
    value: String(ref.node.attrs.name ?? ""),
    action: t("Save"),
    rect: () => d.rect(view, ref.pos),
    onSubmit: (value) => {
      const node = view.state.doc.nodeAt(ref.pos);
      if (!node || node.type !== ref.node.type || node.attrs.id !== ref.node.attrs.id) return;
      view.dispatch(view.state.tr.setNodeMarkup(ref.pos, undefined, { ...node.attrs, name: value }));
    },
    onClose: () => view.focus(),
  });
}

export function editUrl(d: BlockEditDeps, ctx: EditorCtx, view: EditorView, ref: BlockRef): void {
  d.openPrompt({
    label: t("Edit link"),
    placeholder: t("Paste a link"),
    value: String(ref.node.attrs.url ?? ""),
    action: t("Save"),
    rect: () => d.rect(view, ref.pos),
    onSubmit: (value) => {
      let url = value.trim();
      if (!/^[a-z][a-z0-9+.-]*:/i.test(url)) url = `https://${url}`;
      relink(d, ctx, view, String(ref.node.attrs.id ?? ""), url);
    },
    onClose: () => view.focus(),
  });
}

export function replaceMedia(d: BlockEditDeps, ctx: EditorCtx, view: EditorView, pos: number): void {
  const old = view.state.doc.nodeAt(pos);
  const pageId = ctx.pageId();
  const id = String(old?.attrs.id ?? "");
  if (!old || !id || !pageId || !ctx.writable()) return;
  const kind = old.type.name;
  void chooseFiles(kind === "file" ? "" : `${kind}/*`, false).then(async (files) => {
    const file = files[0];
    if (!file || view.isDestroyed) return;
    const form = new FormData();
    form.append("purpose", "attachment");
    form.append("page_id", pageId);
    form.append("name", file.name);
    form.append("file", file);
    const busy = (on: boolean) => {
      const at = findById(view, id);
      const dom = at ? view.nodeDOM(at.pos) : null;
      if (dom instanceof HTMLElement) dom.toggleAttribute("aria-busy", on);
    };
    busy(true);
    try {
      const [info, size] = await Promise.all([d.upload(form, () => undefined), d.dims(file)]);
      const at = view.isDestroyed ? null : findById(view, id);
      if (!at) return;
      const made = d.nodeFor(info, size);
      const caption = made.type.spec.attrs?.caption ? { caption: String(at.node.attrs.caption ?? "") } : {};
      view.dispatch(view.state.tr.replaceWith(at.pos, at.pos + at.node.nodeSize, made.type.create({ ...made.attrs, ...caption, id })));
      view.focus();
    } catch (e) {
      ctx.engine.reportError(e);
    } finally {
      if (!view.isDestroyed) busy(false);
    }
  });
}
