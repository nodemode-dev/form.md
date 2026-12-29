import type { Engine } from "../../engine";
import { plural, t } from "../../engine/i18n";
import { currentLang } from "../../engine/i18n";
import { simpleDialog } from "../../ui/dialog";
import { h, setText } from "../../ui/dom";
import { actions, busy, button, chooseFiles, input, select, status, toggle } from "../../ui/form";
import { reconcile } from "../../ui/list";
import { toast } from "../../ui/toast";
import { apiOf, type Job } from "./api";
import { langName, languageSelect } from "./labels";
import { programRow } from "./programs";
import { dayOf, endOfDay, labelled } from "./shared";

const LAST = "formmd.translate.last";

function lastUsed(): { src: string; targets: string[] } {
  try {
    const v = JSON.parse(localStorage.getItem(LAST) ?? "null") as { src?: unknown; targets?: unknown } | null;
    if (v && typeof v.src === "string") return { src: v.src, targets: Array.isArray(v.targets) ? v.targets.filter((x): x is string => typeof x === "string").slice(0, 8) : [] };
  } catch {
    return { src: currentLang(), targets: [] };
  }
  return { src: currentLang(), targets: [] };
}

export function goTo(engine: Engine, job: Job, lang?: string): void {
  const only = lang ?? (job.targets.length === 1 ? job.targets[0]?.lang : undefined);
  engine.navigate({ name: "translations", at: only ? `${job.id}/${only}` : "" });
}

export async function openNewJob(engine: Engine, pageId = "", projectId = "", made?: () => void): Promise<void> {
  const api = apiOf(engine);
  const ws = engine.pages.get(pageId)?.workspace_id ?? engine.state.get("detail")?.workspace_id ?? engine.state.get("workspaceId");
  const known = pageId ? await api.jobs({ page_id: pageId }).catch(() => [] as Job[]) : [];
  const asTarget = known.flatMap((j) => j.targets.filter((x) => x.pages.some((p) => p.target_page === pageId)).map((x) => ({ job: j, target: x })))[0];
  if (asTarget) {
    goTo(engine, asTarget.job, asTarget.target.lang);
    return;
  }
  const mine = known.filter((j) => j.targets.some((x) => x.pages.some((p) => p.source_page === pageId)));
  const joined = mine.find((j) => j.can_manage);
  const last = lastUsed();
  const projects = joined ? [] : (await api.projects(ws).catch(() => [])).filter((x) => x.can_manage && (!x.closed_at || x.id === projectId));
  const chosen = new Set<string>();
  let file: File | null = null;

  simpleDialog(
    pageId ? t("Translate this page") : t("New translation"),
    (body, close) => {
      const src = languageSelect(joined?.src ?? last.src);
      src.disabled = !!joined;
      const pick = languageSelect("", t("Add a language"));
      const chips = h("div", { class: "act__chips" });
      const st = status();
      const go = button(t("Translate"), "primary", undefined, "submit");
      const cancel = button(t("Cancel"), "ghost");
      cancel.addEventListener("click", close);
      const taken = new Set(joined?.targets.map((x) => x.lang) ?? []);
      const program = programRow(engine, "convert", () => paint());
      const offer = h("div", { class: "rows tr-offer" }, program.el);
      const converted = (f: File) => /\.(pdf|doc|dot)$/i.test(f.name);

      const existing = h("div", { class: "rows" });
      reconcile(
        existing,
        mine.flatMap((job) => job.targets.map((target) => ({ job, target }))),
        (x) => `${x.job.id}/${x.target.lang}`,
        (x) => {
          const open = button(t("Open"), "ghost");
          open.addEventListener("click", () => {
            close();
            goTo(engine, x.job, x.target.lang);
          });
          return h("div", { class: "row" }, h("span"), h("div", { class: "row__main" }, h("span", { class: "row__title", text: langName(x.target.lang) }), h("span", { class: "row__meta", text: x.job.title })), open);
        },
        () => undefined,
      );

      const paint = () => {
        for (const o of Array.from(pick.options)) o.disabled = !!o.value && (o.value === src.value || taken.has(o.value));
        reconcile(
          chips,
          [...chosen],
          (x) => x,
          (x) => {
            const b = h("button", { class: "act__chip", attrs: { type: "button", "aria-label": t("Remove {name}", { name: langName(x) }) } }, h("span", { text: langName(x) }));
            b.addEventListener("click", () => {
              chosen.delete(x);
              paint();
              pick.focus();
            });
            return b;
          },
          () => undefined,
        );
        chips.hidden = chosen.size === 0;
        const waits = !!file && converted(file) && !program.part()?.installed;
        offer.hidden = !waits || !program.part();
        go.disabled = chosen.size === 0 || (!pageId && !file && !page?.value) || waits;
      };
      for (const x of last.targets) if (x !== src.value && !taken.has(x) && !joined) chosen.add(x);
      pick.addEventListener("change", () => {
        if (pick.value) chosen.add(pick.value);
        pick.value = "";
        paint();
      });
      src.addEventListener("change", () => {
        chosen.delete(src.value);
        paint();
      });

      const docs = pageId ? [] : engine.pages.all(ws).filter((p) => p.kind === "doc" && engine.can(p.id, "edit"));
      const page = pageId ? null : select<string>([["", t("Choose a page")], ...docs.sort((a, b) => a.title.localeCompare(b.title)).map((p) => [p.id, p.title || t("Untitled")] as [string, string])], "");
      const fileBtn = button(t("Use a file"), "default", "upload");
      fileBtn.setAttribute("title", "FormTxt, PDF, DOC, DOCX, DOTX, ODT, RTF, HTML, EPUB, Markdown, TXT, XLIFF");
      fileBtn.addEventListener("click", () => {
        void chooseFiles(".ftxt,.pdf,.doc,.dot,.docx,.dotx,.docm,.odt,.ott,.rtf,.html,.htm,.xhtml,.epub,.md,.markdown,.txt,.xlf,.xliff", false).then(([f]) => {
          if (!f) return;
          file = f;
          setText(fileBtn.querySelector("span") as HTMLElement, f.name);
          if (page) page.value = "";
          paint();
        });
      });
      page?.addEventListener("change", () => {
        file = null;
        setText(fileBtn.querySelector("span") as HTMLElement, t("Use a file"));
        paint();
      });

      const inside: string[] = [];
      const walk = (id: string) => {
        for (const p of engine.pages.children(ws, id)) {
          if (p.kind === "doc" && inside.length < 99 && !known.some((j) => j.targets.some((x) => x.pages.some((y) => y.target_page === p.id)))) inside.push(p.id);
          walk(p.id);
        }
      };
      if (pageId && !joined) walk(pageId);
      const deep = toggle(plural(inside.length, "With {count} page inside", "With {count} pages inside"), false);
      deep.el.hidden = inside.length === 0;

      const nobody: [string, string] = ["", t("Nobody")];
      const who = select<string>([nobody], "");
      const reviewer = select<string>([nobody], "");
      void engine.collections.people(ws).then((people) => {
        for (const s of [who, reviewer]) for (const m of people) if (!m.disabled) s.append(h("option", { attrs: { value: m.user_id }, text: m.name || m.email }));
      }, () => undefined);
      const due = input({ type: "date" });
      const project = select<string>([["", t("No project")], ...projects.map((x) => [x.id, x.name] as [string, string])], projectId);
      const follow = () => {
        const p = projects.find((x) => x.id === project.value);
        for (const s of [who, reviewer]) if (s.options[0]) s.options[0].text = p?.teams.length ? t("As in the project") : t("Nobody");
        if (!p) return;
        if (p.src) src.value = p.src;
        if (p.teams.length) {
          chosen.clear();
          for (const x of p.teams) if (x.lang !== src.value) chosen.add(x.lang);
        }
        due.value = p.due_at ? dayOf(p.due_at) : due.value;
        paint();
      };
      project.addEventListener("change", follow);

      const form = h("form", { class: "form-grid", attrs: { novalidate: "" } });
      if (mine.length) form.append(existing);
      if (page) form.append(h("div", { class: "field" }, h("span", { class: "field__label", text: t("What to translate") }), h("div", { class: "form-row form-row--inline" }, page, fileBtn)), offer);
      form.append(h("div", { class: "form-row" }, labelled(t("From"), src), labelled(t("Into"), pick)), chips, deep.el);
      if (!joined) form.append(h("div", { class: "form-row" }, labelled(t("Translator"), who), labelled(t("Reviewer"), reviewer), labelled(t("Due"), due), labelled(t("Project"), project)));
      form.append(h("p", { class: "section__lead", text: t("Each language gets a page of its own inside the source page. When the source changes, the changed parts are marked to translate again.") }), st.el, actions(cancel, go));
      form.addEventListener("submit", (e) => {
        e.preventDefault();
        st.clear();
        const targets = [...chosen];
        if (!targets.length) return;
        const work = async (): Promise<Job> => {
          if (joined) {
            let j = joined;
            for (const lang of targets) j = await api.addTarget(joined.id, lang);
            return j;
          }
          const common = { src: src.value, targets, ...(who.value ? { assignee: who.value } : {}), ...(reviewer.value ? { reviewer: reviewer.value } : {}), ...(due.value ? { due_at: endOfDay(due.value) } : {}), ...(project.value ? { project_id: project.value } : {}) };
          if (file) {
            const r = await api.createFrom(ws, file, common);
            if (r.warnings?.length) toast({ id: "tr-import", tone: "warning", message: r.warnings[0] as string });
            return r.job;
          }
          return api.create({ ...common, pages: [pageId || (page?.value ?? ""), ...(deep.input.checked ? inside : [])] });
        };
        void busy(go, work).then((job) => {
          try {
            if (!project.value) localStorage.setItem(LAST, JSON.stringify({ src: src.value, targets }));
          } catch {
            st.clear();
          }
          close();
          if (made) made();
          else goTo(engine, job, targets.length === 1 ? targets[0] : undefined);
        }, st.error);
      });
      body.append(form);
      if (projectId) follow();
      paint();
      if (!pageId) program.load();
      return page ?? pick;
    },
    undefined,
    "md",
  );
}
