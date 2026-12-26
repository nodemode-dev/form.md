import type { Engine } from "../../engine";
import { plural, t } from "../../engine/i18n";
import { h, ref, setAttr, setText } from "../../ui/dom";
import { button } from "../../ui/form";
import { iconNode } from "../../ui/icons";
import { reconcile } from "../../ui/list";
import { openMenu } from "../../ui/menu";
import { apiOf, type Job, type PageRef, type Target } from "./api";
import { langName, meter, paintMeter, share, targetLabel } from "./labels";
import { goTo, openNewJob } from "./newjob";
import { changedLabel } from "./shared";

interface Link {
  job: Job;
  target: Target;
  page: PageRef;
}

export function mountLinks(engine: Engine): void {
  const { state } = engine;
  const api = apiOf(engine);
  const actions = ref("page-actions");
  const chipText = h("span");
  const chipMark = h("span", { class: "tr-chip__mark" }, iconNode("refresh"));
  const chip = h("button", { class: "btn btn--ghost tr-chip", attrs: { type: "button", "aria-haspopup": "menu", "aria-expanded": "false" } }, iconNode("translate"), chipText, chipMark);
  chip.hidden = true;
  actions.prepend(chip);

  const title = h("h2", { class: "page-body__title" });
  const origin = h("p", { class: "tr-origin-line" }, h("span"), h("span", { class: "tr-line__changed" }), button(t("Open the translation editor"), "ghost", "translate"));
  const list = h("div", { class: "rows tr-links" });
  const box = h("section", { class: "tr-page" }, title, origin, list);
  box.hidden = true;
  let shown = "";
  let made: Link[] = [];
  let from: Link | undefined;
  let seq = 0;

  const paint = () => {
    const changed = (from ? from.page.progress.changed : made.reduce((n, x) => n + x.page.progress.changed, 0)) > 0;
    chip.hidden = !from && !made.length;
    if (!chip.hidden) {
      setText(chipText, from ? langName(from.target.lang) : plural(made.length, "{count} translation", "{count} translations"));
      chipMark.hidden = !changed;
      setAttr(chip, "data-tip", from ? (changed ? t("The source page changed after this was translated") : t("Translated from {language}", { language: langName(from.job.src) })) : changed ? t("The page changed after it was translated") : t("Translations of this page"));
    }
    box.hidden = chip.hidden;
    if (box.hidden) return;
    const body = document.querySelector<HTMLElement>("[data-ref='view-page'] .page-body");
    if (body && box.parentElement !== body) body.append(box);
    setText(title, from ? t("Translation") : t("Translations"));
    origin.hidden = !from;
    list.hidden = !!from;
    if (from) {
      const [text, mark, open] = Array.from(origin.children) as [HTMLElement, HTMLElement, HTMLButtonElement];
      if (text.dataset.key !== from.page.source_page + from.page.title) {
        text.dataset.key = from.page.source_page + from.page.title;
        const a = h("a", { class: "ref", attrs: { href: `/p/${from.page.source_page}` }, text: from.page.title || t("Untitled") });
        const id = from.page.source_page;
        a.addEventListener("click", (e) => {
          if (e.metaKey || e.ctrlKey || e.shiftKey) return;
          e.preventDefault();
          engine.openPage(id);
        });
        text.replaceChildren(document.createTextNode(`${t("Translated from {language}", { language: langName(from.job.src) })}: `), a);
      }
      mark.hidden = !changed;
      setText(mark, changedLabel(from.page.progress.changed));
      open.hidden = false;
      return;
    }
    reconcile(
      list,
      made,
      (x) => `${x.job.id}/${x.target.lang}`,
      () => {
        const edit = button(t("Edit"), "ghost");
        return h("div", { class: "row tr-link", attrs: { "data-open": "true" } }, meter(), h("div", { class: "row__main" }, h("a", { class: "row__title" }), h("span", { class: "row__meta" })), h("div", { class: "row__actions" }, h("span", { class: "tr-line__changed" }), edit));
      },
      (row, x) => {
        row.dataset.at = `${x.job.id}/${x.target.lang}`;
        paintMeter(row.querySelector(".tr-meter") as HTMLElement, x.page.progress);
        const a = row.querySelector("a") as HTMLAnchorElement;
        setText(a, langName(x.target.lang));
        setAttr(a, "href", `/p/${x.page.target_page}`);
        a.dataset.page = x.page.target_page;
        setText(row.querySelector(".row__meta") as HTMLElement, `${targetLabel(x.target.state)} · ${share(x.page.progress)}%`);
        const mark = row.querySelector(".tr-line__changed") as HTMLElement;
        mark.hidden = !x.page.progress.changed;
        setText(mark, changedLabel(x.page.progress.changed));
      },
    );
  };

  origin.querySelector("button")?.addEventListener("click", () => from && goTo(engine, from.job, from.target.lang));
  list.addEventListener("click", (e) => {
    const el = e.target as HTMLElement;
    const row = el.closest<HTMLElement>(".tr-link");
    const x = made.find((y) => `${y.job.id}/${y.target.lang}` === row?.dataset.at);
    if (!x || e.metaKey || e.ctrlKey || e.shiftKey) return;
    if (el.closest("a")) {
      e.preventDefault();
      engine.openPage(x.page.target_page);
    } else if (el.closest(".btn")) goTo(engine, x.job, x.target.lang);
  });
  chip.addEventListener("click", () => {
    const id = shown;
    openMenu(
      chip,
      from
        ? [
            { label: t("Open the source page"), icon: "page", run: () => from && engine.openPage(from.page.source_page) },
            { label: t("Open the translation editor"), icon: "translate", run: () => from && goTo(engine, from.job, from.target.lang) },
          ]
        : [
            ...made.map((x) => ({ label: langName(x.target.lang), icon: "page" as const, hint: x.page.progress.changed ? t("Source changed") : `${share(x.page.progress)}%`, run: () => engine.openPage(x.page.target_page) })),
            ...(engine.canWrite() ? [{ kind: "separator" as const }, { label: t("Add a language"), icon: "plus" as const, run: () => void openNewJob(engine, id).catch(engine.reportError) }] : []),
          ],
      { align: "end", label: t("Translations of this page") },
    );
  });

  const load = async () => {
    const r = state.get("route");
    const id = r.name === "page" ? r.id : "";
    if (id !== shown) {
      shown = id;
      made = [];
      from = undefined;
      paint();
    }
    const mine = ++seq;
    if (!id) return;
    const jobs = await api.jobs({ page_id: id }).catch(() => [] as Job[]);
    if (mine !== seq) return;
    const all = jobs.flatMap((job) => job.targets.flatMap((target) => target.pages.map((page) => ({ job, target, page }))));
    from = all.find((x) => x.page.target_page === id);
    made = all.filter((x) => x.page.source_page === id);
    paint();
  };

  let timer: ReturnType<typeof setTimeout> | undefined;
  const soon = (ms: number) => {
    clearTimeout(timer);
    timer = setTimeout(() => void load(), ms);
  };
  state.watch("route", () => void load());
  state.watch("translation", (e) => {
    if (!e || e.type !== "translation" || !shown) return;
    if (e.page_id === shown || made.some((x) => x.page.target_page === e.page_id) || from) soon(400);
    else if (!made.length) soon(1200);
  });
  void load();
}
