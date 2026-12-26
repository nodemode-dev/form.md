import type { Engine } from "../../engine";
import { t } from "../../engine/i18n";
import { confirmDialog } from "../../ui/dialog";
import { h, setAttr, setText } from "../../ui/dom";
import { button, section } from "../../ui/form";
import { iconNode } from "../../ui/icons";
import { reconcile } from "../../ui/list";
import { apiOf, type Model, type WorkerStatus } from "./api";
import { langName } from "./labels";
import { noteLine } from "./shared";
import "../../styles/translation.css";

const VARIABLE = "FORMMD_TRANSLATE_WORKER";

function sizeText(bytes: number): string {
  if (!bytes) return "";
  const mb = bytes / 1e6;
  return mb >= 1000 ? `${(mb / 1000).toFixed(1)} GB` : `${Math.max(1, Math.round(mb))} MB`;
}

function pairsText(m: Model): string {
  const parts = m.pairs.split(",").map((x) => x.trim()).filter(Boolean);
  if (parts.length > 6) return t("{count} languages", { count: parts.length });
  return parts.map((x) => x.split(" > ").map(langName).join(" > ")).join(", ");
}

export function buildTranslationSettings(engine: Engine, panel: HTMLElement): () => void {
  const api = apiOf(engine);
  let data: WorkerStatus | null = null;
  let timer: ReturnType<typeof setTimeout> | undefined;

  const top = section(t("Machine translation"), t("form.md translates on this server with models you install. No text is sent to anyone else."));
  const worker = h("div", { class: "row" }, h("span", { class: "tr-dot" }), h("div", { class: "row__main" }, h("span", { class: "row__title", text: t("Translation program") }), h("span", { class: "row__meta tr-wrap" })), h("span", { class: "badge" }));
  const model = h("div", { class: "row" }, h("span", { class: "tr-dot" }), h("div", { class: "row__main" }, h("span", { class: "row__title", text: t("Models") }), h("span", { class: "row__meta tr-wrap" })), h("span", { class: "badge" }));
  const how = noteLine(t("Install the FormAI translation program on the server, then set {name} to its folder and start form.md again.", { name: VARIABLE }));
  const still = noteLine(t("Everything else works without it: the memory, terms, checks, notes, review and files."), "check");
  top.append(h("div", { class: "rows" }, worker, model), how, still);

  const models = section(t("Models"), t("A model is downloaded once and stays on this server."));
  const list = h("div", { class: "rows" });
  const only = noteLine(t("Only an owner or admin of this server can install or remove models."));
  models.append(list, only);
  panel.append(top, models);

  const paintFact = (row: HTMLElement, ok: boolean, text: string) => {
    const [dot, main, badge] = Array.from(row.children) as [HTMLElement, HTMLElement, HTMLElement];
    setAttr(dot, "data-ok", ok ? "true" : "false");
    setText(main.children[1] as HTMLElement, text);
    setText(badge, ok ? t("Ready") : t("Missing"));
    badge.className = ok ? "badge badge--accent" : "badge badge--danger";
  };

  const paint = () => {
    if (!data) return;
    const d = data;
    const busy = d.task?.state === "running";
    const answered = d.installed && (d.models.length > 0 || busy);
    paintFact(worker, answered, answered ? t("Installed and answering.") : d.installed ? t("Installed, but it does not answer: {reason}", { reason: d.reason }) : t("Not installed on this server."));
    const count = d.models.filter((m) => m.installed).length;
    paintFact(model, count > 0, count ? t("{count} installed", { count }) : d.installed ? t("None is installed yet. Choose one below.") : t("They can be installed once the program is there."));
    how.hidden = d.installed;
    models.hidden = !d.installed || (!d.models.length && !busy);
    only.hidden = d.can_manage;
    reconcile(
      list,
      d.models,
      (m) => m.id,
      (m) => {
        const act = button("", "default");
        act.addEventListener("click", () => {
          const cur = data?.models.find((x) => x.id === m.id);
          if (!cur) return;
          if (!cur.installed) {
            act.disabled = true;
            api.installModel(cur.id).then(() => load(), (e: unknown) => {
              act.disabled = false;
              engine.reportError(e);
            });
            return;
          }
          void confirmDialog({ title: t("Remove {name}?", { name: cur.name }), body: t("It can be downloaded again later."), confirm: t("Remove"), variant: "danger" }).then((yes) => {
            if (yes) api.removeModel(cur.id).then(() => load(), engine.reportError);
          });
        });
        return h("div", { class: "row" }, iconNode("translate"), h("div", { class: "row__main" }, h("span", { class: "row__title" }), h("span", { class: "row__meta tr-wrap" })), act);
      },
      (row, m) => {
        const main = row.children[1] as HTMLElement;
        setText(main.children[0] as HTMLElement, m.name);
        setText(main.children[1] as HTMLElement, [sizeText(m.size), m.licence, pairsText(m)].filter(Boolean).join(" · "));
        const act = row.children[2] as HTMLButtonElement;
        setText(act.querySelector("span") as HTMLElement, m.installed ? t("Remove") : t("Install"));
        act.hidden = !d.can_manage;
        act.disabled = busy;
      },
    );
    task.hidden = !busy && d.task?.state !== "failed";
    if (busy && d.task) {
      const bar = task.firstElementChild as HTMLProgressElement;
      bar.hidden = false;
      if (d.task.total > 0) {
        bar.max = d.task.total;
        bar.value = d.task.done;
      } else bar.removeAttribute("value");
      setText(task.lastElementChild as HTMLElement, d.task.total > 0 ? t("Installing a model: {done} of {total}", { done: sizeText(d.task.done) || "0 MB", total: sizeText(d.task.total) }) : t("Installing a model"));
    } else if (!task.hidden) {
      (task.firstElementChild as HTMLElement).hidden = true;
      setText(task.lastElementChild as HTMLElement, d.task?.error ?? "");
    }
    clearTimeout(timer);
    if (busy) timer = setTimeout(() => panel.isConnected && !panel.hidden && load(), 1000);
  };
  const task = h("div", { class: "tr-task", attrs: { role: "status" } }, h("progress", { attrs: { max: "1" } }), h("span"));
  task.hidden = true;
  models.append(task);

  const load = () => {
    void api.worker().then((d) => {
      if (!d.models.length && d.task?.state === "running" && data) d.models = data.models;
      data = d;
      paint();
    }, engine.reportError);
  };
  how.hidden = models.hidden = true;
  load();
  return load;
}
