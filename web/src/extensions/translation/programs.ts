import type { Engine } from "../../engine";
import { t } from "../../engine/i18n";
import { confirmDialog } from "../../ui/dialog";
import { h, setAttr, setText } from "../../ui/dom";
import { button } from "../../ui/form";
import { apiOf, type Program, type Programs } from "./api";

export function sizeText(bytes: number): string {
  if (!bytes) return "";
  const mb = bytes / 1e6;
  return mb >= 1000 ? `${(mb / 1000).toFixed(1)} GB` : `${Math.max(1, Math.round(mb))} MB`;
}

export interface ProgramRow {
  el: HTMLElement;
  load(): void;
  part(): Program | undefined;
}

const TEXT = {
  translate: { title: () => t("Translation program"), ready: () => t("Installed and answering."), offer: (size: string) => t("Not installed on this server. {size} to download, once.", { size }) },
  convert: {
    title: () => t("File conversion"),
    ready: () => t("Installed. PDF and old Word files open, and the layout is kept in every format."),
    offer: (size: string) => t("Opens PDF and old Word files, and keeps the layout in every format. {size} to download, once.", { size }),
  },
};

export function programRow(engine: Engine, id: "translate" | "convert", changed: (part: Program) => void, other: () => string = () => ""): ProgramRow {
  const api = apiOf(engine);
  const text = TEXT[id];
  const act = button(t("Install"), "default");
  const meta = h("span", { class: "row__meta tr-wrap" });
  const el = h("div", { class: "row tr-program", attrs: { role: "status" } }, h("span", { class: "tr-dot" }), h("div", { class: "row__main" }, h("span", { class: "row__title", text: text.title() }), meta), act);
  act.style.visibility = "hidden";
  let data: Programs | null = null;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let was: boolean | null = null;
  const part = () => data?.parts.find((x) => x.id === id);

  const paint = () => {
    const x = part();
    if (!data || !x) return;
    if (was !== x.installed) {
      was = x.installed;
      changed(x);
    }
    const mine = data.task?.part === id ? data.task : null;
    const running = mine?.state === "running";
    const elsewhere = other();
    setAttr(el.firstElementChild as HTMLElement, "data-ok", x.installed || elsewhere ? "true" : "false");
    let line = text.offer(sizeText(x.size));
    if (running && mine) line = mine.done < mine.total ? t("Downloading {done} of {total}", { done: sizeText(mine.done) || "0 MB", total: sizeText(mine.total) }) : t("Unpacking");
    else if (elsewhere) line = elsewhere;
    else if (x.installed) line = text.ready();
    else if (!x.supported) line = t("This kind of computer cannot run it.");
    else if (mine?.state === "failed") line = mine.error ?? "";
    else if (!data.can_manage) line = `${line} ${t("An owner or admin of this server can install it in Settings.")}`;
    setText(meta, line);
    setText(act.querySelector("span") as HTMLElement, x.installed ? t("Remove") : t("Install"));
    act.style.visibility = data.can_manage && x.supported && (x.installed || !elsewhere) ? "visible" : "hidden";
    act.disabled = data.task?.state === "running";
    clearTimeout(timer);
    if (data.task?.state === "running") timer = setTimeout(() => el.isConnected && load(), 700);
  };
  const take = (p: Programs) => {
    data = p;
    paint();
  };
  const load = () => void api.programs().then(take, engine.reportError);
  act.addEventListener("click", () => {
    const x = part();
    if (!x) return;
    if (!x.installed) {
      act.disabled = true;
      api.installProgram(id).then(take, (e: unknown) => {
        act.disabled = false;
        engine.reportError(e);
      });
      return;
    }
    void confirmDialog({ title: t("Remove {name}?", { name: text.title() }), body: t("It can be downloaded again later."), confirm: t("Remove"), variant: "danger" }).then((yes) => {
      if (yes) api.removeProgram(id).then(take, engine.reportError);
    });
  });
  return { el, load, part };
}
