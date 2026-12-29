import type { Engine, Member } from "../../engine";
import { formatDate } from "../../engine/format";
import { plural, t } from "../../engine/i18n";
import { confirmDialog, simpleDialog } from "../../ui/dialog";
import { h, setAttr, setText } from "../../ui/dom";
import { actions, busy, button, iconButton, input, select, status, textarea } from "../../ui/form";
import { iconNode } from "../../ui/icons";
import { reconcile } from "../../ui/list";
import { type MenuEntry, menuButton, openMenu } from "../../ui/menu";
import { apiOf, type Job, type Project, type Target, type Team } from "./api";
import { langName, languageSelect, targetLabel } from "./labels";
import type { Panel } from "./library";
import { goTo, openNewJob } from "./newjob";
import { adder, chipsOf, nameOf, peopleOf } from "./people";
import { dayOf, endOfDay, labelled, numbers, stateEntries, targetEntries, whoText } from "./shared";

const share = (x: { words: number; done_words: number }): number => (x.words ? Math.floor((x.done_words / x.words) * 100) : 0);

function bar(): HTMLElement {
  return h("span", { class: "tr-bar", attrs: { "aria-hidden": "true" } }, h("i"));
}

function paintBar(el: HTMLElement, x: { words: number; done_words: number }): void {
  (el.firstElementChild as HTMLElement).style.transform = `scaleX(${x.words ? x.done_words / x.words : 0})`;
}

const amount = (x: { words: number; done_words: number }) => t("{done} of {total} words", { done: numbers(x.done_words), total: numbers(x.words) });

export function openProject(engine: Engine, ws: string, project: Project | null, done: (p: Project) => void): void {
  void peopleOf(engine, ws).then((people) => editProject(engine, ws, project, people, done), engine.reportError);
}

function editProject(engine: Engine, ws: string, project: Project | null, people: Map<string, Member>, done: (p: Project) => void): void {
  let teams: Team[] = (project?.teams ?? []).map((x) => ({ ...x, people: [...x.people] }));
  simpleDialog(
    project ? t("Edit project") : t("New project"),
    (body, close) => {
      const name = input({ value: project?.name ?? "", maxlength: 200, autocomplete: "off" });
      const src = languageSelect(project?.src || "en");
      const due = input({ type: "date", value: project?.due_at ? dayOf(project.due_at) : "" });
      const note = textarea(project?.note ?? "", 2);
      const list = h("div", { class: "rows tr-teams" });
      const lang = languageSelect("", t("Add a language"));
      const st = status();
      const go = button(project ? t("Save") : t("Create"), "primary", undefined, "submit");
      const cancel = button(t("Cancel"), "ghost");
      cancel.addEventListener("click", close);
      const paint = () => {
        for (const o of Array.from(lang.options)) o.disabled = !!o.value && (o.value === src.value || teams.some((x) => x.lang === o.value));
        reconcile(
          list,
          teams,
          (x) => x.lang,
          (x) => {
            const drop = iconButton("close", t("Remove {language}", { language: langName(x.lang) }));
            drop.addEventListener("click", () => {
              teams = teams.filter((y) => y.lang !== x.lang);
              paint();
            });
            const who = adder(people, (id) => {
              if (!x.people.includes(id)) x.people.push(id);
              paint();
            });
            const reviewer = select<string>([["", t("No reviewer")], ...[...people.values()].filter((m) => !m.disabled).map((m) => [m.user_id, nameOf(m)] as [string, string])], x.reviewer);
            reviewer.setAttribute("aria-label", t("Reviewer"));
            reviewer.addEventListener("change", () => (x.reviewer = reviewer.value));
            return h("div", { class: "tr-team" }, h("div", { class: "tr-team__head" }, h("span", { class: "row__title", text: langName(x.lang) }), drop), h("div", { class: "form-row" }, labelled(t("Translators"), who), labelled(t("Reviewer"), reviewer)), h("div", { class: "act__chips tr-team__people" }));
          },
          (row, x) =>
            chipsOf(row.querySelector(".tr-team__people") as HTMLElement, people, x.people, (id) => {
              x.people = x.people.filter((y) => y !== id);
              paint();
            }),
        );
        go.disabled = !name.value.trim();
      };
      name.addEventListener("input", () => (go.disabled = !name.value.trim()));
      src.addEventListener("change", () => {
        teams = teams.filter((x) => x.lang !== src.value);
        paint();
      });
      lang.addEventListener("change", () => {
        if (lang.value) teams.push({ lang: lang.value, people: [], reviewer: "" });
        lang.value = "";
        paint();
      });
      const form = h("form", { class: "form-grid", attrs: { novalidate: "" } }, labelled(t("Name"), name), h("div", { class: "form-row" }, labelled(t("From"), src), labelled(t("Due"), due)), labelled(t("Note"), note), labelled(t("Into"), lang), list, h("p", { class: "section__lead", text: t("What you add to the project gets these languages and people. With more than one translator, a language is split between them.") }), st.el, actions(cancel, go));
      form.addEventListener("submit", (e) => {
        e.preventDefault();
        st.clear();
        void busy(go, () => api.saveProject(project?.id ?? "", { workspace_id: ws, name: name.value, note: note.value, src: src.value, teams, due_at: due.value ? endOfDay(due.value) : 0 })).then((p) => {
          done(p);
          close();
        }, st.error);
      });
      const api = apiOf(engine);
      body.append(form);
      paint();
      return name;
    },
    undefined,
    "md",
  );
}

export function projectsPanel(engine: Engine): Panel & { open(id: string): void } {
  const api = apiOf(engine);
  const ws = () => engine.state.get("workspaceId");
  let projects: Project[] = [];
  let jobs: Job[] = [];
  let people = new Map<string, Member>();
  let current = "";
  let ready = "";
  let seq = 0;

  const add = button(t("New project"), "primary", "plus");
  const list = h("div", { class: "tr-projects", attrs: { role: "list" } });
  const none = h("p", { class: "lib-empty" });
  const lead = h("p", { class: "section__lead", text: t("A project keeps the files and pages of one piece of work together: who has what, how many words are left, and what is late.") });
  const overview = h("div", { class: "tr-panel" }, h("div", { class: "tr-projects__top" }, lead, add), list, none);

  const back = button(t("All projects"), "ghost", "chevron-left");
  const title = h("h2", { class: "tr-project__name" });
  const facts = h("p", { class: "section__lead tr-project__facts" });
  const note = h("p", { class: "section__lead" });
  const put = button(t("Add a file or page"), "primary", "plus");
  const more = iconButton("more", t("Project options"));
  more.setAttribute("aria-haspopup", "menu");
  const grid = h("div", { class: "tr-grid", attrs: { role: "table", "aria-label": t("Project board") } });
  const nothing = h("p", { class: "lib-empty" });
  const crew = h("div", { class: "rows tr-crew" });
  const crewNone = h("p", { class: "section__lead", text: t("Nobody has been given work in this project yet.") });
  const detail = h("div", { class: "tr-panel" }, h("div", { class: "tr-project__head" }, h("div", { class: "tr-project__title" }, back, title, facts, note), h("div", { class: "tr-ed__acts" }, put, more)), h("div", { class: "tr-grid__wrap" }, grid), nothing, h("h3", { class: "section__title", text: t("Who has what") }), crew, crewNone);
  detail.hidden = true;
  const el = h("div", {}, overview, detail);

  const project = () => projects.find((x) => x.id === current);
  const late = (n: number) => plural(n, "{count} late", "{count} late");

  const paintOverview = () => {
    add.hidden = !engine.canWrite();
    none.hidden = ready !== ws() || projects.length > 0;
    setText(none, t("There are no projects yet."));
    reconcile(
      list,
      projects,
      (x) => x.id,
      (x) => {
        const card = h("button", { class: "tr-project", attrs: { type: "button", role: "listitem" } }, h("span", { class: "tr-project__row" }, h("span", { class: "tr-line__title" }), h("span", { class: "badge badge--danger" })), h("span", { class: "tr-project__langs" }), h("span", { class: "tr-line__bar" }, bar(), h("span", { class: "tr-line__pct" })), h("span", { class: "tr-project__row" }, h("span", { class: "tr-project__words" }), h("span", { class: "tr-due" })));
        card.addEventListener("click", () => engine.navigate({ name: "translations", at: `projects-${x.id}` }));
        return card;
      },
      (card, x) => {
        const part = (cls: string) => card.querySelector<HTMLElement>(`.${cls}`) as HTMLElement;
        setText(part("tr-line__title"), x.name);
        part("badge").hidden = !x.late;
        setText(part("badge"), late(x.late));
        const names = (x.languages.length ? x.languages : x.teams).map((l) => langName(l.lang)).join(", ");
        setText(part("tr-project__langs"), [plural(x.jobs, "{count} file or page", "{count} files or pages"), names].filter(Boolean).join(" · "));
        paintBar(part("tr-bar"), x);
        setText(part("tr-line__pct"), `${share(x)}%`);
        setText(part("tr-project__words"), amount(x));
        setText(part("tr-due"), x.closed_at ? t("Finished") : x.due_at ? formatDate(x.due_at) : "");
        setAttr(part("tr-due"), "data-late", !x.closed_at && x.due_at && x.due_at < Date.now() ? "true" : null);
        setAttr(card, "data-closed", x.closed_at ? "true" : null);
      },
    );
  };

  const take = (j: Job) => {
    jobs = jobs.map((x) => (x.id === j.id ? j : x));
    paint();
    void load();
  };
  const cellMenu = (anchor: HTMLElement, job: Job, target: Target) =>
    openMenu(
      anchor,
      [
        { label: t("Open"), icon: "translate", run: () => goTo(engine, job, target.lang) },
        ...(target.can_edit ? [{ kind: "heading" as const, label: t("State") }, ...stateEntries(target, (state) => void api.updateTarget(job.id, target.lang, { state }).then(take, engine.reportError))] : []),
        ...targetEntries(engine, anchor, job, target, take, () => void load()),
      ],
      { align: "end", label: t("Translation options") },
    );

  const paintGrid = (x: Project) => {
    const mine = jobs.filter((j) => j.project_id === x.id);
    const langs = [...new Set([...x.languages.map((l) => l.lang), ...x.teams.map((l) => l.lang)])].sort((a, b) => langName(a).localeCompare(langName(b)));
    grid.style.setProperty("--langs", String(Math.max(1, langs.length)));
    nothing.hidden = mine.length > 0;
    grid.hidden = mine.length === 0;
    setText(nothing, t("Nothing is in this project yet. Add a file or a page."));
    type Line = { id: string; job: Job | null };
    reconcile(
      grid,
      [{ id: "head", job: null }, ...mine.map((job) => ({ id: job.id, job }))] as Line[],
      (r) => r.id,
      (r) => h("div", { class: r.job ? "tr-grid__row" : "tr-grid__row tr-grid__row--head", attrs: { role: "row" } }),
      (row, r) => {
        const cells = ["", ...langs];
        reconcile(
          row,
          cells,
          (c) => c || "name",
          (c) => {
            if (!c || !r.job) return h("div", { class: c ? "tr-grid__lang" : "tr-grid__name", attrs: { role: r.job ? "rowheader" : "columnheader" } }, h("span", { class: "tr-line__title" }), h("span", { class: "tr-grid__sub" }), ...(c ? [bar()] : []));
            const cell = h("div", { class: "tr-cell", attrs: { role: "cell", tabindex: "0" } }, h("span", { class: "tr-cell__top" }, h("span", { class: "tr-pill" }), h("span", { class: "tr-due" })), h("span", { class: "tr-line__bar" }, bar(), h("span", { class: "tr-line__pct" })), h("span", { class: "tr-cell__who" }));
            const now = () => {
              const job = jobs.find((j) => j.id === r.id);
              const target = job?.targets.find((y) => y.lang === c);
              return job && target ? { job, target } : null;
            };
            const go = () => {
              const n = now();
              if (n) goTo(engine, n.job, c);
              else if (engine.canWrite()) void api.addTarget(r.id, c).then(take, engine.reportError);
            };
            cell.addEventListener("click", go);
            cell.addEventListener("keydown", (e) => e.key === "Enter" && go());
            cell.addEventListener("contextmenu", (e) => {
              const n = now();
              if (!n) return;
              e.preventDefault();
              cellMenu(cell, n.job, n.target);
            });
            return cell;
          },
          (cell, c) => {
            if (!r.job) {
              const l = x.languages.find((y) => y.lang === c);
              setText(cell.children[0] as HTMLElement, c ? langName(c) : t("File or page"));
              setText(cell.children[1] as HTMLElement, l ? amount(l) : "");
              if (c) paintBar(cell.children[2] as HTMLElement, l ?? { words: 0, done_words: 0 });
              return;
            }
            if (!c) {
              setText(cell.children[0] as HTMLElement, r.job.title || t("Untitled"));
              setText(cell.children[1] as HTMLElement, t("{count} words", { count: numbers(r.job.targets[0]?.progress.words ?? 0) }));
              return;
            }
            const target = r.job.targets.find((y) => y.lang === c);
            setAttr(cell, "data-none", target ? null : "true");
            const pill = cell.querySelector(".tr-pill") as HTMLElement;
            setText(pill, target ? targetLabel(target.state) : t("Add"));
            setAttr(pill, "data-target", target?.state ?? null);
            const due = cell.querySelector(".tr-due") as HTMLElement;
            setText(due, target?.due_at ? formatDate(target.due_at) : "");
            setAttr(due, "data-late", target?.due_at && target.due_at < Date.now() && target.state !== "approved" ? "true" : null);
            const p = target?.progress ?? { words: 0, done_words: 0 };
            paintBar(cell.querySelector(".tr-bar") as HTMLElement, p);
            setText(cell.querySelector(".tr-line__pct") as HTMLElement, target ? `${share(p)}%` : "");
            setText(cell.querySelector(".tr-cell__who") as HTMLElement, target ? whoText(target, people) : "");
          },
        );
      },
    );
  };

  const paintCrew = (x: Project) => {
    crewNone.hidden = x.people.length > 0;
    crew.hidden = x.people.length === 0;
    reconcile(
      crew,
      x.people,
      (w) => w.user_id,
      () => h("div", { class: "row" }, iconNode("user"), h("div", { class: "row__main" }, h("span", { class: "row__title" }), h("span", { class: "row__meta" })), h("span", { class: "tr-crew__end" }, h("span", { class: "badge badge--danger" }), h("span", { class: "tr-due" }))),
      (row, w) => {
        const main = row.children[1] as HTMLElement;
        setText(main.children[0] as HTMLElement, nameOf(people.get(w.user_id)));
        setText(main.children[1] as HTMLElement, [w.parts ? t("{left} of {total} words left", { left: numbers(w.left_words), total: numbers(w.words) }) : "", w.review_words ? t("{count} words to review", { count: numbers(w.review_words) }) : ""].filter(Boolean).join(" · "));
        const end = row.children[2] as HTMLElement;
        (end.children[0] as HTMLElement).hidden = !w.late;
        setText(end.children[0] as HTMLElement, late(w.late));
        setText(end.children[1] as HTMLElement, w.next_due ? formatDate(w.next_due) : "");
      },
    );
  };

  const paint = () => {
    overview.hidden = !!current;
    detail.hidden = !current;
    if (!current) {
      paintOverview();
      return;
    }
    const x = project();
    for (const part of [put, more, grid, crew, crewNone]) part.hidden = !x;
    if (!x) {
      nothing.hidden = ready !== ws();
      setText(title, "");
      setText(facts, "");
      setText(nothing, t("This project is gone."));
      return;
    }
    put.hidden = more.hidden = !x.can_manage;
    setText(title, x.name);
    setText(facts, [amount(x), x.closed_at ? t("Finished") : x.due_at ? t("Due {date}", { date: formatDate(x.due_at) }) : "", x.late ? late(x.late) : ""].filter(Boolean).join(" · "));
    note.hidden = !x.note;
    setText(note, x.note);
    paintGrid(x);
    paintCrew(x);
  };

  const load = async (): Promise<void> => {
    const at = ws();
    const mine = ++seq;
    try {
      const [p, j, m] = await Promise.all([api.projects(at), api.jobs({ workspace_id: at }), peopleOf(engine, at)]);
      if (mine !== seq) return;
      projects = p;
      jobs = j;
      people = m;
      ready = at;
      paint();
    } catch (e) {
      if (mine === seq) engine.reportError(e);
    }
  };

  const save = (body: Partial<Project> & { closed?: boolean }) => void api.saveProject(current, body).then(() => load(), engine.reportError);
  add.addEventListener("click", () => openProject(engine, ws(), null, (p) => engine.navigate({ name: "translations", at: `projects-${p.id}` })));
  back.addEventListener("click", () => engine.navigate({ name: "translations", at: "projects" }));
  put.addEventListener("click", () => void openNewJob(engine, "", current, () => void load()).catch(engine.reportError));
  menuButton(
    more,
    () => {
      const x = project();
      if (!x) return [];
      const entries: MenuEntry[] = [
        { label: t("Edit project"), icon: "pencil", run: () => openProject(engine, ws(), x, () => void load()) },
        { label: x.closed_at ? t("Open the project again") : t("Mark as finished"), icon: "check", run: () => save({ closed: !x.closed_at }) },
        { kind: "separator" },
        {
          label: t("Delete project"),
          icon: "trash",
          danger: true,
          run: () =>
            void confirmDialog({ title: t("Delete this project?"), body: t("The translations in it stay. Only the project goes."), confirm: t("Delete"), variant: "danger" }).then((yes) => {
              if (yes) api.removeProject(x.id).then(() => engine.navigate({ name: "translations", at: "projects" }), engine.reportError);
            }),
        },
      ];
      return entries;
    },
    { align: "end", label: t("Project options") },
  );
  let timer: ReturnType<typeof setTimeout> | undefined;
  engine.state.watch("translation", () => {
    if (!el.isConnected || !el.offsetParent) return;
    clearTimeout(timer);
    timer = setTimeout(() => void load(), 800);
  });

  return {
    el,
    show: () => undefined,
    open(id) {
      current = id;
      if (ready !== ws()) {
        projects = [];
        jobs = [];
      }
      paint();
      void load();
    },
  };
}
