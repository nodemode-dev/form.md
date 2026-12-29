import type { Engine, Member } from "../../engine";
import { t } from "../../engine/i18n";
import { h, setAttr, setText } from "../../ui/dom";
import { button, iconButton, select } from "../../ui/form";
import { type IconName, iconNode } from "../../ui/icons";
import { reconcile } from "../../ui/list";
import { openMenu } from "../../ui/menu";
import { fallbackGlyph, pageIcon, paintIcon } from "../../ui/pageicon";
import { apiOf, type Job, type Target, TARGET_STATES, type TargetState } from "./api";
import { langName, meter, paintMeter, share, targetLabel } from "./labels";
import type { Panel } from "./library";
import { goTo, openNewJob } from "./newjob";
import { changedLabel, paintDue, paintPerson, personCell, stateEntries, targetEntries, whoText } from "./shared";

interface Item {
  key: string;
  job: Job;
  target: Target;
}

type Projects = Panel & { open(id: string): void };

const LAYOUT = "formmd.translations.layout";

export interface TranslationsView {
  el: HTMLElement;
  show(at: string): void;
}

export function createView(engine: Engine): TranslationsView {
  const api = apiOf(engine);
  let jobs: Job[] = [];
  let loadedFor = "";
  let seq = 0;
  let people = new Map<string, Member>();
  let layout: "table" | "board" = "table";
  try {
    if (localStorage.getItem(LAYOUT) === "board") layout = "board";
  } catch {
    layout = "table";
  }
  let where = "";
  let library: { memory: Panel; terms: Panel } | null = null;
  let projects: Projects | null = null;

  const tabs = h("div", { class: "lib-tabs", attrs: { role: "tablist", "aria-label": t("Translations") } });
  const tab = (id: string, label: string, icon: IconName, go: () => void) => {
    const b = h("button", { class: "lib-tab", attrs: { type: "button", role: "tab", "data-tab": id } }, iconNode(icon), h("span", { text: label }));
    b.addEventListener("click", go);
    tabs.append(b);
  };
  const setLayout = (v: "table" | "board") => {
    layout = v;
    try {
      localStorage.setItem(LAYOUT, v);
    } catch {
      where = "";
    }
    if (engine.state.get("route").name === "translations" && where) engine.navigate({ name: "translations", at: "" });
    else paint();
  };
  tab("table", t("Table"), "table", () => setLayout("table"));
  tab("board", t("Board"), "board", () => setLayout("board"));
  tab("projects", t("Projects"), "dashboard", () => engine.navigate({ name: "translations", at: "projects" }));
  tab("memory", t("Translation memory"), "restore", () => engine.navigate({ name: "translations", at: "memory" }));
  tab("terms", t("Terms"), "tag", () => engine.navigate({ name: "translations", at: "terms" }));

  const search = h("input", { class: "input", attrs: { type: "search", placeholder: t("Find a translation"), "aria-label": t("Find a translation"), autocomplete: "off", spellcheck: "false" } });
  const whose = select<"all" | "mine">([["all", t("Everyone's")], ["mine", t("Mine")]], "all");
  whose.setAttribute("aria-label", t("Translator"));
  const lang = select<string>([["", t("All languages")]], "");
  lang.setAttribute("aria-label", t("Language"));
  const add = button(t("New translation"), "primary", "plus");
  add.addEventListener("click", () => void openNewJob(engine).catch(engine.reportError));
  const toolbar = h("div", { class: "lib-toolbar" }, h("span", { class: "search-field lib-search-field" }, iconNode("search"), search), whose, lang, add);

  const head = h("div", { class: "lib-row lib-row--head tr-line", attrs: { "aria-hidden": "true" } }, ...[t("Page"), t("Language"), t("State"), t("Progress"), t("Translator"), t("Due"), ""].map((x) => h("span", { text: x })));
  const rows = h("div", { class: "lib-list", attrs: { role: "list" } });
  const empty = h("p", { class: "lib-empty" });
  const table = h("div", {}, head, rows);
  const cols = h("div", { class: "board__cols tr-board" });
  const board = h("div", {}, cols);
  const lists = h("div", { class: "tr-panel" }, toolbar, table, board, empty);
  const shelf = h("div");
  shelf.hidden = true;
  const el = h("div", { class: "lib tr-lib" }, h("h1", { class: "lib-title", text: t("Translations") }), tabs, lists, shelf);

  const items = (): Item[] => {
    const q = search.value.trim().toLowerCase();
    const me = engine.state.get("me")?.user.id ?? "";
    const out: Item[] = [];
    for (const job of jobs)
      for (const target of job.targets) {
        if (lang.value && target.lang !== lang.value) continue;
        if (whose.value === "mine" && target.assignee !== me && target.reviewer !== me && !target.parts.some((x) => x.user_id === me)) continue;
        if (q && !job.title.toLowerCase().includes(q) && !langName(target.lang).toLowerCase().includes(q)) continue;
        out.push({ key: `${job.id}/${target.lang}`, job, target });
      }
    return out;
  };
  const byKey = (key: string | undefined): Item | undefined => {
    const [id, code] = (key ?? "").split("/");
    const job = jobs.find((j) => j.id === id);
    const target = job?.targets.find((x) => x.lang === code);
    return job && target ? { key: key as string, job, target } : undefined;
  };

  const take = (j: Job) => {
    jobs = jobs.map((x) => (x.id === j.id ? j : x));
    paint();
  };
  const move = (x: Item, state: TargetState) => {
    const before = x.target.state;
    if (before === state) return;
    take({ ...x.job, targets: x.job.targets.map((y) => (y.lang === x.target.lang ? { ...y, state } : y)) });
    api.updateTarget(x.job.id, x.target.lang, { state }).then(take, (e: unknown) => {
      engine.reportError(e);
      void load();
    });
  };
  const menuOf = (anchor: HTMLElement, x: Item) =>
    openMenu(
      anchor,
      [
        { label: t("Open"), icon: "translate", run: () => goTo(engine, x.job, x.target.lang) },
        ...(x.target.pages[0] ? [{ label: t("Open the source page"), icon: "page" as const, run: () => engine.openPage(x.target.pages[0]?.source_page ?? "") }, { label: t("Open the translated page"), icon: "page" as const, run: () => engine.openPage(x.target.pages[0]?.target_page ?? "") }] : []),
        ...(x.target.can_edit ? [{ kind: "heading" as const, label: t("State") }, ...stateEntries(x.target, (s) => move(x, s))] : []),
        ...targetEntries(engine, anchor, x.job, x.target, take, () => void load()),
      ],
      { align: "end", label: t("Translation options") },
    );

  const iconOf = (el_: HTMLElement, x: Item) => {
    const p = engine.pages.get(x.target.pages[0]?.source_page ?? "");
    paintIcon(el_, p?.icon ?? "", fallbackGlyph(p?.kind ?? "doc"));
  };
  const dress = (host: HTMLElement, x: Item) => {
    const part = <T extends HTMLElement>(cls: string) => host.querySelector<T>(`.${cls}`) as T;
    iconOf(part("page-icon"), x);
    setText(part("tr-line__title"), x.job.title || t("Untitled"));
    const changed = part("tr-line__changed");
    changed.hidden = !x.target.progress.changed;
    setText(changed, changedLabel(x.target.progress.changed));
    setText(part("tr-line__lang"), langName(x.target.lang));
    paintMeter(part("tr-meter"), x.target.progress);
    setText(part("tr-line__pct"), `${share(x.target.progress)}%`);
    paintPerson(part("person"), x.target.parts.length && !(x.target.state === "review" && x.target.reviewer) ? undefined : people.get(x.target.state === "review" && x.target.reviewer ? x.target.reviewer : x.target.assignee), whoText(x.target, people));
    paintDue(part("tr-due"), x.target);
  };

  const paintTable = (list: Item[]) => {
    reconcile(
      rows,
      list,
      (x) => x.key,
      (x) => {
        const more = iconButton("more", t("Translation options"));
        const row = h(
          "div",
          { class: "lib-row tr-line", attrs: { role: "listitem", tabindex: "0" } },
          h("span", { class: "lib-row__page" }, pageIcon("", "page"), h("span", { class: "lib-row__text" }, h("span", { class: "lib-row__title tr-line__title" }), h("span", { class: "tr-line__changed" }))),
          h("span", { class: "tr-line__lang" }),
          h("span", {}, h("button", { class: "tr-pill", attrs: { type: "button", "aria-haspopup": "menu" } })),
          h("span", { class: "tr-line__bar" }, meter(), h("span", { class: "tr-line__pct" })),
          h("span", {}, personCell()),
          h("span", { class: "tr-due" }),
          more,
        );
        row.dataset.item = x.key;
        return row;
      },
      (row, x) => {
        dress(row, x);
        const pill = row.querySelector<HTMLButtonElement>(".tr-pill") as HTMLButtonElement;
        setText(pill, targetLabel(x.target.state));
        setAttr(pill, "data-target", x.target.state);
        pill.disabled = !x.target.can_edit;
      },
    );
  };

  const paintBoard = (list: Item[]) => {
    reconcile(
      cols,
      [...TARGET_STATES],
      (s) => s,
      (s) => {
        const col = h("div", { class: "board__col", attrs: { "data-target": s } }, h("div", { class: "board__colhead" }, h("span", { class: "board__label", text: targetLabel(s) }), h("span", { class: "board__count" })), h("div", { class: "board__cards", attrs: { role: "list" } }));
        return col;
      },
      (col, s) => {
        const mine = list.filter((x) => x.target.state === s);
        setText(col.querySelector(".board__count") as HTMLElement, String(mine.length));
        reconcile(
          col.querySelector(".board__cards") as HTMLElement,
          mine,
          (x) => x.key,
          (x) => {
            const card = h(
              "div",
              { class: "card tr-card", attrs: { tabindex: "0", role: "listitem" } },
              h("div", { class: "card__title tr-card__top" }, pageIcon("", "page"), h("span", { class: "tr-line__title" })),
              h("span", { class: "tr-line__lang" }),
              h("span", { class: "tr-line__changed" }),
              h("span", { class: "tr-line__bar" }, meter(), h("span", { class: "tr-line__pct" })),
              h("div", { class: "tr-card__foot" }, personCell(), h("span", { class: "tr-due" })),
            );
            card.dataset.item = x.key;
            return card;
          },
          (card, x) => {
            dress(card, x);
            card.dataset.move = x.target.can_edit ? "true" : "false";
          },
        );
      },
    );
  };

  const paint = () => {
    const shown = where || layout;
    for (const b of Array.from(tabs.children) as HTMLElement[]) {
      const on = b.dataset.tab === shown;
      setAttr(b, "aria-selected", on ? "true" : "false");
      b.tabIndex = on ? 0 : -1;
    }
    lists.hidden = !!where;
    shelf.hidden = !where;
    if (where) return;
    add.hidden = !engine.canWrite();
    const codes = [...new Set(jobs.flatMap((j) => j.targets.map((x) => x.lang)))].sort((a, b) => langName(a).localeCompare(langName(b)));
    const want = codes.join();
    if (lang.dataset.codes !== want) {
      lang.dataset.codes = want;
      const keep = lang.value;
      lang.replaceChildren(h("option", { attrs: { value: "" }, text: t("All languages") }), ...codes.map((c) => h("option", { attrs: { value: c }, text: langName(c) })));
      lang.value = codes.includes(keep) ? keep : "";
    }
    const list = items();
    const ready = loadedFor === engine.state.get("workspaceId");
    table.hidden = layout !== "table" || list.length === 0;
    board.hidden = layout !== "board" || (ready && list.length === 0);
    if (layout === "table") paintTable(list);
    else paintBoard(list);
    empty.hidden = !ready || list.length > 0;
    setText(empty, jobs.length ? t("No translation matches that.") : engine.canWrite() ? t("No translations yet. Open a page and choose Translate this page, or start one here.") : t("No translations yet."));
  };

  const load = async (): Promise<void> => {
    const ws = engine.state.get("workspaceId");
    if (!ws) return;
    const mine = ++seq;
    if (loadedFor && loadedFor !== ws) {
      jobs = [];
      loadedFor = "";
      paint();
    }
    void engine.collections.people(ws).then((r) => {
      if (mine !== seq) return;
      people = new Map(r.map((m) => [m.user_id, m]));
      paint();
    }, () => undefined);
    try {
      const r = await api.jobs({ workspace_id: ws });
      if (mine !== seq) return;
      jobs = r;
      loadedFor = ws;
      paint();
    } catch (e) {
      if (mine === seq) engine.reportError(e);
    }
  };

  const onItem = (e: Event) => {
    const target = e.target as HTMLElement;
    const host = target.closest<HTMLElement>("[data-item]");
    const x = byKey(host?.dataset.item);
    if (!host || !x) return;
    const pill = target.closest<HTMLElement>(".tr-pill");
    if (pill) openMenu(pill, stateEntries(x.target, (s) => move(x, s)), { label: t("State") });
    else if (target.closest(".icon-btn")) menuOf(target.closest(".icon-btn") as HTMLElement, x);
    else if (host.dataset.dragged) delete host.dataset.dragged;
    else goTo(engine, x.job, x.target.lang);
  };
  for (const box of [rows, cols]) {
    box.addEventListener("click", onItem);
    box.addEventListener("keydown", (e) => {
      const host = e.target as HTMLElement;
      if (!host.dataset.item) return;
      if (e.key === "Enter") onItem(e);
      else if (e.key === "ArrowDown" || e.key === "ArrowUp") {
        const all = [...box.querySelectorAll<HTMLElement>("[data-item]")];
        all[all.indexOf(host) + (e.key === "ArrowDown" ? 1 : -1)]?.focus();
        e.preventDefault();
      }
    });
    box.addEventListener("contextmenu", (e) => {
      const host = (e.target as HTMLElement).closest<HTMLElement>("[data-item]");
      const x = byKey(host?.dataset.item);
      if (!host || !x) return;
      e.preventDefault();
      menuOf(host, x);
    });
  }

  cols.addEventListener("pointerdown", (e) => {
    const card = (e.target as HTMLElement).closest<HTMLElement>(".tr-card");
    const x = byKey(card?.dataset.item);
    if (!card || !x || card.dataset.move !== "true" || e.button !== 0 || e.pointerType === "touch") return;
    const r = card.getBoundingClientRect();
    let ghost: HTMLElement | null = null;
    let over: HTMLElement | null = null;
    const onMove = (ev: PointerEvent) => {
      if (!ghost) {
        if (Math.hypot(ev.clientX - e.clientX, ev.clientY - e.clientY) < 5) return;
        ghost = card.cloneNode(true) as HTMLElement;
        ghost.classList.add("tr-ghost");
        ghost.style.inlineSize = `${r.width}px`;
        document.body.append(ghost);
        card.classList.add("is-dragging");
      }
      ghost.style.transform = `translate(${ev.clientX - e.clientX + r.left}px, ${ev.clientY - e.clientY + r.top}px)`;
      const next = document.elementFromPoint(ev.clientX, ev.clientY)?.closest<HTMLElement>(".tr-board .board__col") ?? null;
      const fits = next && (next.dataset.target !== "approved" || x.target.can_approve) ? next : null;
      if (fits !== over) {
        over?.removeAttribute("data-drop");
        fits?.setAttribute("data-drop", "true");
        over = fits;
      }
    };
    const end = (ev: Event) => {
      window.removeEventListener("pointermove", onMove);
      window.removeEventListener("pointerup", end);
      window.removeEventListener("pointercancel", end);
      window.removeEventListener("keydown", cancel, true);
      if (!ghost) return;
      ghost.remove();
      card.classList.remove("is-dragging");
      card.dataset.dragged = "true";
      setTimeout(() => delete card.dataset.dragged, 50);
      over?.removeAttribute("data-drop");
      if (ev.type === "pointerup" && over) move(x, over.dataset.target as TargetState);
    };
    const cancel = (ev: KeyboardEvent) => {
      if (ev.key !== "Escape") return;
      ev.preventDefault();
      ev.stopPropagation();
      end(ev);
    };
    window.addEventListener("pointermove", onMove);
    window.addEventListener("pointerup", end);
    window.addEventListener("pointercancel", end);
    window.addEventListener("keydown", cancel, true);
  });

  search.addEventListener("input", paint);
  whose.addEventListener("change", paint);
  lang.addEventListener("change", paint);
  let timer: ReturnType<typeof setTimeout> | undefined;
  engine.state.watch("translation", () => {
    if (el.hidden || where || engine.state.get("route").name !== "translations") return;
    clearTimeout(timer);
    timer = setTimeout(() => void load(), 800);
  });
  engine.state.watch("workspaceId", () => {
    if (!el.hidden && engine.state.get("route").name === "translations") show(where);
  });
  engine.state.watch("me", paint);

  const show = (at: string) => {
    const id = /^projects(?:-(\w+))?$/.exec(at);
    where = at === "memory" || at === "terms" ? at : id ? "projects" : "";
    paint();
    if (!where) {
      void load();
      return;
    }
    if (id) {
      const openProjects = (p: Projects) => {
        if (where !== "projects") return;
        if (shelf.firstElementChild !== p.el) shelf.replaceChildren(p.el);
        p.open(id[1] ?? "");
      };
      if (projects) openProjects(projects);
      else {
        shelf.replaceChildren();
        void import("./projects").then((m) => openProjects((projects ??= m.projectsPanel(engine))), engine.reportError);
      }
      return;
    }
    const open = (l: { memory: Panel; terms: Panel }) => {
      if (where !== "memory" && where !== "terms") return;
      const p = l[where];
      if (shelf.firstElementChild !== p.el) shelf.replaceChildren(p.el);
      p.show();
    };
    if (library) open(library);
    else
      void import("./library").then((m) => {
        library ??= { memory: m.memoryPanel(engine), terms: m.termsPanel(engine) };
        open(library);
      }, engine.reportError);
  };

  return { el, show };
}
