import type { Engine } from "../../engine";
import { t } from "../../engine/i18n";
import { h, ref } from "../../ui/dom";
import { type EditorHandle, mountEditor } from "./editor";
import { mountLinks } from "./links";
import { openNewJob } from "./newjob";
import { createView } from "./view";
import "../../styles/translation.css";

export function translatePage(engine: Engine, id: string): void {
  void openNewJob(engine, id).catch(engine.reportError);
}

let mounted = false;

export function mountTranslation(engine: Engine): void {
  if (mounted) return;
  mounted = true;
  const { state } = engine;
  const root = ref("view-translations");
  const view = createView(engine);
  const host = h("div", { class: "tr-host" });
  root.append(view.el, host);
  const editor = mountEditor(engine, host);

  const show = () => {
    const r = state.get("route");
    if (r.name !== "translations") {
      editor.close();
      return;
    }
    const [job, lang] = r.at.split("/");
    const editing = !!job && !!lang;
    view.el.hidden = editing;
    host.hidden = !editing;
    root.toggleAttribute("data-editing", editing);
    if (editing) editor.open(job, lang);
    else {
      editor.close();
      view.show(r.at);
    }
  };
  register(engine, editor);
  state.watch("route", show);
  show();
  mountLinks(engine);
}

function register(engine: Engine, editor: EditorHandle): void {
  const { commands, keymap, state } = engine;
  const group = () => t("Translation");
  const openPage = () => {
    const r = state.get("route");
    return r.name === "page" ? r.id : "";
  };
  const inEditor = () => editor.active();
  const add = (id: string, label: () => string, description: string, run: () => void, enabled: () => boolean, mutates = true, chords: string[] = []) => {
    commands.register({ id, label, group, description, run, enabled, mutates });
    if (chords.length) keymap.register({ id, command: id, chords, scope: "view", whileTyping: true, when: inEditor });
  };
  add("translate.page", () => t("Translate this page"), "Opens the dialog that makes translated pages of the open page. Needs an open page and write access to the workspace.", () => translatePage(engine, openPage()), () => !!openPage() && engine.canWrite() && (engine.pages.get(openPage()) ?? state.get("detail"))?.kind === "doc");
  add("translate.open", () => t("Translations"), "Switches the view to the workspace's translations, a table or a board of every language with its state and progress. Does not change any data.", () => engine.navigate({ name: "translations", at: "" }), () => !!state.get("workspaceId"), false);
  add("translate.memory", () => t("Translation memory"), "Opens the workspace's translation memory, where it can be searched, imported and exported. Does not change any data.", () => engine.navigate({ name: "translations", at: "memory" }), () => !!state.get("workspaceId"), false);
  add("translate.terms", () => t("Translation terms"), "Opens the workspace's list of terms and their translations. Does not change any data.", () => engine.navigate({ name: "translations", at: "terms" }), () => !!state.get("workspaceId"), false);
  add("translate.settings", () => t("Machine translation settings"), "Opens the settings page that shows whether machine translation is installed and lists its models.", () => engine.openOverlay("workspace", "translation"), () => engine.workspace() !== null && engine.workspace()?.role !== "guest", false);
  add("translate.confirm", () => t("Confirm the segment and go on"), "In the translation editor, marks the current segment translated and moves to the next one that is not done.", () => editor.confirm(), () => editor.can("edit"), true, ["mod+enter"]);
  add("translate.review", () => t("Mark the segment reviewed and go on"), "In the translation editor, marks the current segment reviewed and moves on. Needs the right to approve.", () => editor.mark("reviewed"), () => editor.can("approve"), true, ["mod+alt+enter"]);
  add("translate.approve", () => t("Approve the segment and go on"), "In the translation editor, approves the current segment and moves on. Needs the right to approve.", () => editor.mark("approved"), () => editor.can("approve"), true, ["mod+shift+enter"]);
  add("translate.next", () => t("Next segment"), "In the translation editor, moves to the next segment.", () => editor.move(1), inEditor, false, ["alt+arrowdown"]);
  add("translate.prev", () => t("Previous segment"), "In the translation editor, moves to the previous segment.", () => editor.move(-1), inEditor, false, ["alt+arrowup"]);
  add("translate.nextOpen", () => t("Next segment to do"), "In the translation editor, moves to the next segment that is new or a draft.", () => editor.nextOpen(), inEditor, false, ["alt+shift+arrowdown"]);
  add("translate.copySource", () => t("Copy the source into the translation"), "In the translation editor, replaces the current translation with the source text.", () => editor.copySource(), () => editor.can("edit"), true, ["alt+s"]);
  add("translate.nextTag", () => t("Insert the next missing placeholder"), "In the translation editor, puts the next placeholder of the source that the translation lacks at the caret.", () => editor.nextTag(), () => editor.can("edit"), true, ["alt+p"]);
  add("translate.machine", () => t("Translate by machine"), "In the translation editor, asks the installed translation model for the current segment.", () => editor.machine(), () => editor.can("machine"), true, ["alt+m"]);
  add("translate.lock", () => t("Lock or unlock"), "In the translation editor, locks or unlocks the current segment.", () => editor.lock(), () => editor.can("lock"), true, ["alt+l"]);
  add("translate.note", () => t("Write a note for this segment"), "In the translation editor, moves the caret to the note of the current segment.", () => editor.note(), () => editor.can("lock"), false, ["alt+o"]);
  add("translate.addTerm", () => t("Add a term"), "In the translation editor, opens the dialog for a new term, filled with the selected words.", () => editor.term(), () => editor.can("lock"), true, ["alt+t"]);
  add("translate.lookup", () => t("Look up"), "In the translation editor, looks the selected words up in earlier translations and in the PDFs of the connected FormCite library. Does not change any data.", () => editor.lookup(), inEditor, false, ["alt+k"]);
  add("translate.solo", () => t("Translate this one separately"), "In the translation editor, stops or allows filling the current segment from another segment with the same text.", () => editor.solo(), () => editor.can("solo"), true, ["alt+r"]);
  add("translate.count", () => t("Word count"), "In the translation editor, shows how many words repeat, are in the memory or are new. Does not change any data.", () => editor.count(), inEditor, false);
  add("translate.find",() => t("Find in segments"), "In the translation editor, moves the caret to the search field.", () => editor.find(), inEditor, false, ["mod+f"]);
  add("translate.check", () => t("Check the translation"), "In the translation editor, checks every segment for missing placeholders, numbers, terms and punctuation, and lists the problems.", () => editor.check(), inEditor, false, ["alt+c"]);
  for (let n = 1; n <= 9; n++) {
    const id = `translate.insert${n}`;
    commands.register({ id, label: () => t("Insert suggestion {n}", { n }), group, description: `In the translation editor, replaces the current translation with suggestion ${n}.`, run: () => editor.insert(n), enabled: () => editor.can("edit"), hidden: () => !inEditor(), mutates: true });
    keymap.register({ id, command: id, chords: [`alt+${n}`], scope: "view", whileTyping: true, when: inEditor });
  }
}
