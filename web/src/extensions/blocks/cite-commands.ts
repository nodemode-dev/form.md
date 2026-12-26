import type { EditorView } from "prosemirror-view";
import type { Engine } from "../../engine";
import { t } from "../../engine/i18n";
import type { Unsubscribe } from "../../engine/state";
import type { openBibliography as Bibliography, openCitation as Citation } from "./cite";
import type { EditorHost } from "./editor";

export function citeCommands(engine: Engine, host: () => EditorHost | null, openCitation: typeof Citation, openBibliography: typeof Bibliography): Unsubscribe[] {
  const add = (id: string, label: () => string, description: string, run: (ctx: EditorHost, view: EditorView) => void) =>
    engine.commands.register({
      id,
      label,
      group: () => t("Editing"),
      description,
      mutates: false,
      enabled: () => !!host()?.view() && !!host()?.writable(),
      run: () => {
        const ctx = host();
        const view = ctx?.view();
        if (ctx && view) run(ctx, view);
      },
    });
  return [
    add("editor.citation", () => t("Insert citation"), "Opens the citation dialog: the person searches their own FormCite library, picks sources, a page or other locator and the citation style, and the citation goes in at the cursor. Needs an editable page open and FormCite running on the person's computer.", openCitation),
    add("editor.updateCitations", () => t("Update citations"), "Opens a dialog that formats every citation and bibliography on the open page again, in a citation style and language the person chooses. Needs an editable page open and FormCite running on the person's computer.", (ctx, view) => openBibliography(ctx, view, false)),
    add("editor.bibliography", () => t("Insert bibliography"), "Opens a dialog that puts a bibliography of the sources cited on the open page after the block with the cursor. Needs an editable page open and FormCite running on the person's computer.", (ctx, view) => openBibliography(ctx, view, true)),
  ];
}
