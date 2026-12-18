import type { MarkType } from "prosemirror-model";
import type { EditorView } from "prosemirror-view";
import type { t as T } from "../../engine/i18n";
import type { Rect } from "../../ui/floating";
import type { PromptOptions } from "./popover";

export function editLink(view: EditorView, type: MarkType, openPrompt: (o: PromptOptions) => () => void, rect: (view: EditorView) => Rect | null, t: typeof T): void {
  let { from, to } = view.state.selection;
  if (from === to) {
    const $pos = view.state.selection.$from;
    const mark = type.isInSet($pos.marks());
    if (!mark) return;
    const start = $pos.start();
    let run = -1;
    let a = -1;
    let b = -1;
    $pos.parent.forEach((n, off) => {
      const s = start + off;
      if (mark.isInSet(n.marks)) {
        if (run < 0) run = s;
        if (a < 0 && s <= from && from <= s + n.nodeSize) a = run;
      } else {
        if (a >= 0 && b < 0) b = s;
        run = -1;
      }
    });
    if (a < 0) return;
    from = a;
    to = b < 0 ? $pos.end() : b;
  }
  let current = "";
  view.state.doc.nodesBetween(from, to, (n) => {
    const m = type.isInSet(n.marks);
    if (m && !current) current = String(m.attrs.href);
  });
  openPrompt({
    label: t("Link"),
    placeholder: t("Paste a link or a page path"),
    action: current ? t("Save") : t("Link"),
    value: current,
    allowEmpty: !!current,
    rect: () => rect(view),
    onSubmit: (raw) => {
      let href = raw.trim();
      const tr = view.state.tr.removeMark(from, to, type);
      if (href) {
        if (!/^(https?:\/\/|mailto:|\/|#)/i.test(href)) href = `https://${href}`;
        tr.addMark(from, to, type.create({ href }));
      }
      view.dispatch(tr);
    },
    onClose: () => view.focus(),
  });
}
