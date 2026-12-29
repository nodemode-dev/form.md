import type { Engine } from "../../engine";
import { formatRelative } from "../../engine/format";
import { currentLang, plural, t } from "../../engine/i18n";
import { confirmDialog, simpleDialog } from "../../ui/dialog";
import { h, setAttr, setText } from "../../ui/dom";
import { actions, button, field, iconButton, input, select, status, textarea, toggle } from "../../ui/form";
import { iconNode } from "../../ui/icons";
import { reconcile } from "../../ui/list";
import { type MenuEntry, menuButton, openMenu } from "../../ui/menu";
import { toast } from "../../ui/toast";
import { type Agents, type Line, type Meeting, meetingApi, type MeetingView, type SpeechStatus } from "./meeting-api";
import { pickFiles, servicesDialog } from "./meeting-files";
import { Recording, recordings } from "./meeting-record";
import "../../styles/meeting.css";

export interface PanelHost {
  engine: Engine;
  dom: HTMLElement;
  block(): string;
  page(): string;
  workspace(): string;
  writable(): boolean;
  notes(): string;
  insert(markdown: string): Promise<void>;
  set(attrs: { state: string; started: number; duration: number }): void;
  changed(): void;
}

export interface Panel {
  readonly controls: HTMLElement;
  on(): boolean;
  meta(): string;
  menu(anchor: HTMLElement, other: MenuEntry[]): void;
  destroy(): void;
}

export const recording = (): boolean => recordings.size > 0;

const pad = (n: number) => String(n).padStart(2, "0");

export function clock(ms: number): string {
  const s = Math.max(0, Math.floor(ms / 1000));
  const hours = Math.floor(s / 3600);
  return hours ? `${hours}:${pad(Math.floor(s / 60) % 60)}:${pad(s % 60)}` : `${pad(Math.floor(s / 60))}:${pad(s % 60)}`;
}

const megabytes = (n: number) => `${Math.max(1, Math.round(n / 1e6))} MB`;

export function speechDialog(engine: Engine, ready?: () => void): void {
  const api = meetingApi(engine);
  let timer: ReturnType<typeof setTimeout> | undefined;
  let closed = false;
  simpleDialog(
    t("Speech recognition"),
    (body, close) => {
      const lead = h("p", { class: "section__lead", text: t("form.md writes down what is said and who said it on the computer it runs on. No sound is sent to anyone else.") });
      const list = h("div", { class: "rows" });
      const st = status();
      const bar = h("progress", { class: "meeting-setup__bar", attrs: { max: "1", value: "0" } });
      bar.style.visibility = "hidden";
      const done = button(t("Close"), "default");
      done.addEventListener("click", close);
      let was: boolean | null = null;
      const paint = (s: SpeechStatus) => {
        const busy = s.task?.state === "running";
        bar.style.visibility = busy ? "visible" : "hidden";
        if (busy && s.task) {
          bar.max = Math.max(1, s.task.total);
          bar.value = s.task.done;
          st.say(t("Downloading: {done} of {total}", { done: megabytes(s.task.done), total: megabytes(s.task.total) }));
        } else if (s.task?.state === "failed") st.say(s.task.error ?? "", "error");
        else if (!s.supported) st.say(t("There is no speech program for this kind of computer."), "error");
        else if (!s.can_manage && !s.ready) st.say(t("Only an owner or admin of this server can install or remove models."));
        else st.clear();
        reconcile(
          list,
          s.models,
          (m) => m.id,
          (m) => {
            const act = button("");
            act.addEventListener("click", () => {
              act.disabled = true;
              api.install(m.id).then(paint, (e: unknown) => {
                act.disabled = false;
                engine.reportError(e);
              });
            });
            return h("div", { class: "row" }, iconNode("audio"), h("div", { class: "row__main" }, h("span", { class: "row__title", text: m.name }), h("span", { class: "row__meta" })), act);
          },
          (row, m) => {
            const why = m.id === "base" ? t("Quick. Follows a live meeting on most computers.") : t("More accurate and slower. For a strong computer.");
            setText(row.children[1]?.children[1] as HTMLElement, [megabytes(m.size), m.licence, why].join(" · "));
            const act = row.children[2] as HTMLButtonElement;
            setText(act.querySelector("span") as HTMLElement, m.chosen && s.ready ? t("In use") : m.installed && s.ready ? t("Use") : t("Install"));
            act.disabled = busy || !s.can_manage || !s.supported || (m.chosen && s.ready);
          },
        );
        if (was === false && s.ready && !busy) ready?.();
        was = s.ready;
        clearTimeout(timer);
        if (busy && !closed) timer = setTimeout(load, 700);
      };
      const load = () => void api.speech().then((s) => !closed && paint(s), engine.reportError);
      body.append(h("div", { class: "form-grid" }, lead, list, bar, st.el, actions(done)));
      load();
      return done;
    },
    () => {
      closed = true;
      clearTimeout(timer);
    },
    "md",
  );
}

export function mountPanel(host: PanelHost): Panel {
  const { engine } = host;
  const api = meetingApi(engine);
  let view: MeetingView | null = null;
  let lines = new Map<string, Line>();
  let dead = false;
  let frame = 0;
  let tick: ReturnType<typeof setInterval> | undefined;
  let loading: Promise<void> | null = null;
  let stale = false;
  let speech: SpeechStatus | null = null;

  const level = h("span", { class: "meeting__level", attrs: { "aria-hidden": "true" } }, h("i"));
  const stopBtn = h("button", { class: "meeting__go meeting__go--primary", attrs: { type: "button" }, text: t("Stop") });
  const sumBtn = h("button", { class: "meeting__go", attrs: { type: "button" }, text: t("Write a summary") });
  const more = iconButton("more", t("Meeting options"));
  more.setAttribute("aria-haspopup", "menu");
  const controls = h("span", { class: "meeting__controls" }, level, stopBtn, sumBtn, more);
  const note = h("p", { class: "meeting__note", attrs: { role: "status" } });
  const list = h("div", { class: "meeting__lines", attrs: { tabindex: "0", role: "log", "aria-label": t("Transcript") } });
  const el = h("div", { class: "meeting__panel", attrs: { contenteditable: "false" } }, h("div", { class: "meeting__bar" }, h("span", { class: "meeting__label", text: t("Transcript") }), note), list);
  el.hidden = true;
  host.dom.append(el);

  const now = (): Meeting | null => view?.meeting ?? null;
  const rec = () => recordings.get(host.block());
  const canEdit = () => !!now()?.can_edit && host.writable();

  const nameOf = (id: string): string => {
    const s = view?.speakers.find((x) => x.id === id);
    return s ? s.name || t("Speaker {n}", { n: s.n }) : t("Speaker");
  };

  const take = (v: MeetingView) => {
    if (dead) return;
    const was = now();
    if (v.meeting && was?.id === v.meeting.id && v.meeting.rev < was.rev) return;
    if (v.whole) lines = new Map();
    for (const l of v.lines) {
      if (l.gone) lines.delete(l.id);
      else lines.set(l.id, l);
    }
    view = v;
    paint();
    const m = v.meeting;
    if (was?.state === "finishing" && m?.state === "done" && was.id === m.id) toast({ message: t("The transcript is ready."), tone: "success" });
    host.changed();
  };

  const load = (): Promise<void> => {
    if (loading) {
      stale = true;
      return loading;
    }
    const m = now();
    loading = (m ? api.since(m.id, m.rev) : api.find(host.page(), host.block()))
      .then(take, (e: unknown) => {
        if (m && (e as { status?: number }).status === 404) take({ meeting: null, speakers: [], lines: [], whole: true });
      })
      .finally(() => {
        loading = null;
        if (stale && !dead) {
          stale = false;
          void load();
        }
      });
    return loading;
  };

  const act = (p: Promise<MeetingView>) => void p.then((v) => take({ ...v, whole: true }), engine.reportError);

  const paintNote = () => {
    const m = now();
    const r = rec();
    const behind = r ? r.waiting() : 0;
    let text = "";
    if (behind > 20) text = t("The connection is slow. {seconds} s of sound are waiting on this device.", { seconds: Math.round(behind) });
    else if (m?.state === "live") text = lines.size ? "" : t("The first words show after about fifteen seconds.");
    else if (m?.state === "finishing") text = t("Working out who spoke: {percent}%", { percent: m.progress ?? 0 });
    else if (m?.state === "failed") text = m.error ?? "";
    else if (m && !lines.size) text = t("Nothing was heard in the recording.");
    setText(note, text);
  };

  interface Group {
    key: string;
    speaker: string;
    lines: Line[];
  }

  const editText = (l: Line, el2: HTMLElement) => {
    const m = now();
    if (!m || !canEdit() || el2.querySelector("textarea")) return;
    const area = textarea(l.text, 1);
    area.classList.add("meeting__edit");
    area.setAttribute("aria-label", t("Correct this line"));
    const fit = () => {
      area.style.height = "auto";
      area.style.height = `${area.scrollHeight}px`;
    };
    let over = false;
    const end = (save: boolean) => {
      if (over) return;
      over = true;
      const text = area.value.trim();
      delete el2.dataset.editing;
      el2.replaceChildren(document.createTextNode(save ? text : l.text));
      if (save && text !== l.text) act(api.line(m.id, l.id, { text }));
    };
    area.addEventListener("input", fit);
    area.addEventListener("blur", () => end(true));
    area.addEventListener("keydown", (e) => {
      if (e.key === "Enter" && !e.shiftKey) {
        e.preventDefault();
        end(true);
      } else if (e.key === "Escape") {
        e.stopPropagation();
        end(false);
      }
    });
    el2.dataset.editing = "true";
    el2.replaceChildren(area);
    fit();
    area.focus();
  };

  const rename = (id: string) => {
    const m = now();
    const s = view?.speakers.find((x) => x.id === id);
    if (!m || !s) return;
    simpleDialog(t("Name this speaker"), (body, close) => {
      const name = input({ value: s.name, maxlength: 80, autocomplete: "off" });
      const save = button(t("Save"), "primary", undefined, "submit");
      const cancel = button(t("Cancel"), "ghost");
      cancel.addEventListener("click", close);
      const form = h("form", { class: "form-grid" }, field(t("Name"), name, t("The name changes on every line this person said.")), actions(cancel, save));
      form.addEventListener("submit", (e) => {
        e.preventDefault();
        act(api.speaker(m.id, id, { name: name.value }));
        close();
      });
      body.append(form);
      return name;
    });
  };

  const speakerMenu = (anchor: HTMLElement, g: Group) => {
    const m = now();
    if (!m || !canEdit()) return;
    const others = (view?.speakers ?? []).filter((s) => s.id !== g.speaker);
    const move = (to: string) => {
      void (async () => {
        let last: MeetingView | null = null;
        let into = to;
        for (const l of g.lines) {
          last = await api.line(m.id, l.id, { speaker: into });
          if (into === "new") into = last.lines.find((x) => x.id === l.id)?.speaker ?? to;
        }
        if (last) take({ ...last, whole: true });
      })().catch(engine.reportError);
    };
    const entries: MenuEntry[] = [];
    if (g.speaker) entries.push({ label: t("Name this speaker"), icon: "pencil", run: () => requestAnimationFrame(() => rename(g.speaker)) });
    entries.push({ kind: "heading", label: t("These lines were said by") }, ...others.map((s) => ({ label: s.name || t("Speaker {n}", { n: s.n }), icon: "user" as const, run: () => move(s.id) })), { label: t("Someone else"), icon: "plus", run: () => move("new") });
    if (g.speaker && others.length) entries.push({ kind: "heading", label: t("The same person as") }, ...others.map((s) => ({ label: s.name || t("Speaker {n}", { n: s.n }), icon: "users" as const, run: () => act(api.speaker(m.id, g.speaker, { into: s.id })) })));
    openMenu(anchor, entries, { side: "bottom", align: "start", label: t("Speaker") });
  };

  const shown = new WeakMap<HTMLElement, Group>();

  const paintLines = () => {
    const all = [...lines.values()].sort((a, b) => a.start - b.start || (a.id < b.id ? -1 : 1));
    const groups: Group[] = [];
    for (const l of all) {
      const last = groups[groups.length - 1];
      if (last && last.speaker === l.speaker && last.lines.length < 12) last.lines.push(l);
      else groups.push({ key: l.id, speaker: l.speaker, lines: [l] });
    }
    const low = list.scrollHeight - list.scrollTop - list.clientHeight < 40;
    reconcile(
      list,
      groups,
      (g) => g.key,
      () => {
        const who = h("button", { class: "meeting__who", attrs: { type: "button" } });
        const row = h("div", { class: "meeting__turn" }, who, h("div", { class: "meeting__said" }));
        who.addEventListener("click", () => {
          const g = shown.get(row);
          if (g) speakerMenu(who, g);
        });
        return row;
      },
      (row, g) => {
        shown.set(row, g);
        const [who, said] = Array.from(row.children) as [HTMLButtonElement, HTMLElement];
        setText(who, g.speaker ? nameOf(g.speaker) : t("Speaker"));
        const n = view?.speakers.findIndex((s) => s.id === g.speaker) ?? -1;
        setAttr(who, "data-tone", n < 0 ? null : String(n % 6));
        who.disabled = !canEdit();
        reconcile(
          said,
          g.lines,
          (l) => l.id,
          (l) => {
            const p = h("p", { class: "meeting__line" }, h("span", { class: "meeting__time" }), h("span", { class: "meeting__text" }));
            const text = p.children[1] as HTMLElement;
            text.addEventListener("click", () => {
              const cur = lines.get(l.id);
              if (cur && getSelection()?.isCollapsed !== false) editText(cur, text);
            });
            return p;
          },
          (p, l) => {
            const [time, text] = Array.from(p.children) as [HTMLElement, HTMLElement];
            setAttr(p, "data-at", String(l.start));
            setText(time, clock(l.start));
            if (!text.dataset.editing && text.textContent !== l.text) text.textContent = l.text;
            setAttr(text, "data-edited", l.edited ? "true" : null);
            setAttr(text, "title", canEdit() ? t("Click to correct") : null);
          },
        );
      },
    );
    if (low) list.scrollTop = list.scrollHeight;
  };

  const paint = () => {
    const m = now();
    el.hidden = !m;
    if (!m) return;
    setAttr(el, "data-state", m.state);
    const r = rec();
    const mine = !!r && r.id === m.id;
    level.hidden = !mine || !!r?.stopping;
    stopBtn.hidden = m.state !== "live" || !canEdit();
    stopBtn.disabled = !!r?.stopping;
    sumBtn.hidden = m.state === "live" || m.state === "finishing" || !canEdit() || !lines.size;
    paintLines();
    paintNote();
    if (mine && !tick) {
      tick = setInterval(() => {
        paintNote();
        host.changed();
        if (!rec()) {
          clearInterval(tick);
          tick = undefined;
          cancelAnimationFrame(frame);
          paint();
        }
      }, 1000);
      const loop = () => {
        const x = rec();
        if (!x || dead) return;
        (level.firstElementChild as HTMLElement).style.transform = `scaleX(${Math.min(1, Math.sqrt(x.peak)).toFixed(3)})`;
        frame = requestAnimationFrame(loop);
      };
      frame = requestAnimationFrame(loop);
    }
  };

  const start = async (withCall: boolean) => {
    if (!speech?.sound?.mic && (!navigator.mediaDevices?.getUserMedia || typeof AudioWorkletNode === "undefined")) {
      toast({ message: t("This browser cannot record audio."), tone: "warning" });
      return;
    }
    try {
      const got = await Recording.start(engine, host.page(), host.block(), withCall, engine.state.get("me")?.user.name ?? "", speech?.sound);
      got.rec.onChange = () => {
        if (dead) return;
        paint();
        host.changed();
      };
      const began = got.rec.started;
      host.set({ state: "done", started: began, duration: 0 });
      take(got.view);
    } catch (e) {
      if (e instanceof DOMException) toast({ message: e.name === "NotAllowedError" || e.name === "SecurityError" ? t("Recording needs permission to use the microphone.") : t("Recording could not start."), tone: "warning" });
      else engine.reportError(e);
    }
  };

  const brought = (v: MeetingView) => {
    const last = v.lines.reduce((n, l) => Math.max(n, l.end), 0);
    if (v.meeting) host.set({ state: "done", started: v.meeting.started_at, duration: Math.round(last / 1000) });
    take({ ...v, whole: true });
  };

  const finish = () => {
    const m = now();
    if (!m) return;
    host.set({ state: "done", started: m.started_at, duration: Math.round((Date.now() - m.started_at) / 1000) });
    const r = rec();
    if (r && r.id === m.id) void r.stop().then(load);
    else act(api.stop(m.id));
  };
  stopBtn.addEventListener("click", finish);

  const summarise = () => {
    const m = now();
    if (!m) return;
    simpleDialog(
      t("Write a summary"),
      (body, close) => {
        const model = select<string>([["", ""]], "");
        model.disabled = true;
        const ask = textarea(speech?.prompt ?? "", 6);
        const words = [...lines.values()].reduce((n, l) => n + l.text.split(/\s+/).length, 0);
        const st = status();
        const go = button(t("Write"), "primary", undefined, "submit");
        const cancel = button(t("Cancel"), "ghost");
        go.disabled = true;
        cancel.addEventListener("click", close);
        const where = h("p", { class: "meeting__fine", text: plural(words, "The transcript ({count} word) and your notes in this block go to the model you choose. Who saw this keeps a record.", "The transcript ({count} words) and your notes in this block go to the model you choose. Who saw this keeps a record.") });
        const form = h("form", { class: "form-grid" }, field(t("Written by"), model), field(t("Instructions"), ask), where, st.el, actions(cancel, go));
        void engine.api.ai.models(host.workspace()).then((c) => {
          if (!c.enabled || !c.models.length) {
            st.say(t("No AI provider is set up. An agent you connect can write the summary instead: let agents read this meeting in its options."), "error");
            return;
          }
          model.replaceChildren(...c.models.filter((x) => !x.audio).map((x) => h("option", { attrs: { value: x.ref }, text: `${x.label} · ${x.provider}` })));
          if (c.default) model.value = c.default;
          model.disabled = go.disabled = false;
        }, (e: unknown) => st.error(e));
        if (!ask.value) void api.speech().then((s) => {
          speech = s;
          if (!ask.value) ask.value = s.prompt;
        }, () => undefined);
        form.addEventListener("submit", (e) => {
          e.preventDefault();
          if (go.disabled) return;
          go.disabled = true;
          st.say(t("Writing"));
          api.summary(m.id, { model: model.value, prompt: ask.value, notes: host.notes() }).then(
            async (r) => {
              await host.insert(r.text);
              close();
              toast({ message: r.loose ? plural(r.loose, "{count} point names no line of the transcript and is marked.", "{count} points name no line of the transcript and are marked.") : t("Every point names the line it comes from."), tone: r.loose ? "warning" : "success" });
            },
            (err: unknown) => {
              go.disabled = false;
              st.error(err);
            },
          );
        });
        body.append(form);
        return ask;
      },
      undefined,
      "md",
    );
  };
  sumBtn.addEventListener("click", summarise);

  const seen = () => {
    const m = now();
    if (!m) return;
    simpleDialog(
      t("Who saw this"),
      (body, close) => {
        const rows = h("div", { class: "rows" });
        const none = h("p", { class: "section__lead", text: t("No agent, provider or service has been given anything from this meeting.") });
        none.hidden = true;
        const done = button(t("Close"));
        done.addEventListener("click", close);
        const number = new Intl.NumberFormat(currentLang());
        void api.access(m.id).then((all) => {
          none.hidden = all.length > 0;
          rows.replaceChildren(
            ...all.map((x) =>
              h(
                "div",
                { class: "row" },
                iconNode(x.kind === "agent" ? "agent" : x.kind === "provider" ? "sigma" : "cloud"),
                h(
                  "div",
                  { class: "row__main" },
                  h("span", { class: "row__title", text: x.name }),
                  h("span", { class: "row__meta", text: [x.what === "summary" ? t("Was sent the transcript to write a summary") : x.what === "fetch" ? t("Gave form.md a transcript") : t("Read the transcript"), plural(x.amount, "{count} character", "{count} characters", { count: number.format(x.amount) }), plural(x.times, "{count} time", "{count} times"), formatRelative(x.at)].join(" · ") }),
                ),
              ),
            ),
          );
        }, engine.reportError);
        const people = h("p", { class: "meeting__fine", text: t("People who can open this page can read the transcript. The sound stays on the computer form.md runs on.") });
        body.append(h("div", { class: "form-grid" }, none, rows, people, actions(done)));
        return done;
      },
      undefined,
      "md",
    );
  };

  const again = () => {
    const m = now();
    if (!m) return;
    simpleDialog(t("Listen again"), (body, close) => {
      const people = input({ type: "number", value: m.people ? String(m.people) : "", autocomplete: "off" });
      people.min = "1";
      people.max = "30";
      const names = new Intl.DisplayNames([currentLang()], { type: "language" });
      const codes = "ar bg ca cs da de el en es et fa fi fr he hi hr hu id it ja ko lt lv ms nl no pl pt ro ru sk sl sr sv ta th tr uk ur vi zh".split(" ");
      const lang = select<string>([["", t("Find it out")], ...codes.map((c) => [c, names.of(c) ?? c] as [string, string]).sort((a, b) => a[1].localeCompare(b[1], currentLang()))], m.lang);
      const go = button(t("Listen again"), "primary", undefined, "submit");
      const cancel = button(t("Cancel"), "ghost");
      cancel.addEventListener("click", close);
      const form = h("form", { class: "form-grid" }, field(t("People who spoke"), people, t("Leave it empty when you are not sure.")), field(t("Spoken language"), lang), actions(cancel, go));
      form.addEventListener("submit", (e) => {
        e.preventDefault();
        close();
        act(api.update(m.id, { lang: lang.value }).then(() => api.again(m.id, Number(people.value) || 0)));
      });
      body.append(form);
      return people;
    });
  };

  menuButton(
    more,
    () => {
      const m = now();
      if (!m) return [];
      const entries: MenuEntry[] = [
        { label: t("Who saw this"), icon: "eye", run: seen },
        { label: t("Save the transcript"), icon: "download", run: () => void download(api.vtt(m.id)) },
      ];
      if (!canEdit()) return entries;
      const agents: [Agents, string][] = [["off", t("Nothing")], ["after", t("The transcript, after the meeting")], ["live", t("The transcript, while people speak")]];
      entries.push({ kind: "heading", label: t("Agents may read") }, ...agents.map(([id, label]) => ({ label, checked: m.agents === id, run: () => act(api.update(m.id, { agents: id })) })), { kind: "separator" });
      entries.push({ label: t("Keep the sound afterwards"), icon: "audio", checked: m.keep_audio, run: () => act(api.update(m.id, { keep_audio: !m.keep_audio })) });
      if (m.state === "done" || m.state === "failed") entries.push({ label: t("Names from the call"), icon: "users", run: () => servicesDialog(engine, { page: host.page(), block: host.block(), id: m.id }, (v) => take({ ...v, whole: true })) });
      if (m.has_audio && (m.state === "done" || m.state === "failed")) entries.push({ label: t("Listen again"), icon: "refresh", run: again });
      if (m.state !== "live" && m.state !== "finishing") {
        entries.push(
          { kind: "separator" },
          {
            label: t("Delete the transcript"),
            icon: "trash",
            danger: true,
            run: () =>
              void confirmDialog({ title: t("Delete the transcript?"), body: t("The transcript, the speakers and any sound that was kept are deleted for everyone. Your notes stay."), confirm: t("Delete"), variant: "danger" }).then((ok) => {
                if (ok) api.remove(m.id).then(() => {
                  take({ meeting: null, speakers: [], lines: [], whole: true });
                  host.set({ state: "", started: 0, duration: 0 });
                }, engine.reportError);
              }),
          },
        );
      }
      return entries;
    },
    { align: "end", label: t("Meeting options") },
  );

  const download = async (url: string) => {
    const a = h("a", { attrs: { href: url, download: "transcript.vtt" } });
    a.hidden = true;
    document.body.append(a);
    a.click();
    a.remove();
  };

  const jump = (e: MouseEvent) => {
    if (!now() || (e.target as Element).closest(".meeting__panel, .meeting__head")) return;
    const spot = document.caretRangeFromPoint?.(e.clientX, e.clientY);
    const text = spot?.startContainer.nodeType === Node.TEXT_NODE ? (spot.startContainer.textContent ?? "") : "";
    for (const m of text.matchAll(/\[(?:(\d+):)?(\d{1,2}):(\d{2})\]/g)) {
      if (!spot || spot.startOffset < m.index || spot.startOffset > m.index + m[0].length) continue;
      const at = ((Number(m[1] ?? 0) * 60 + Number(m[2])) * 60 + Number(m[3])) * 1000;
      const rows = Array.from(list.querySelectorAll<HTMLElement>(".meeting__line"));
      const row = rows.filter((x) => Number(x.dataset.at) < at + 1000).pop() ?? rows[0];
      if (!row) return;
      list.scrollTop += row.getBoundingClientRect().top - list.getBoundingClientRect().top - list.clientHeight / 3;
      for (const x of rows) setAttr(x, "data-found", x === row ? "true" : null);
      return;
    }
  };
  host.dom.addEventListener("click", jump);

  const unwatch = engine.state.watch("meeting", (e) => {
    if (e && "page_id" in e && e.page_id === host.page()) void load();
  });
  void load();
  const open = rec();
  if (open) open.onChange = () => {
    if (dead) return;
    paint();
    host.changed();
  };

  return {
    controls,
    on: () => !!now(),
    meta: () => {
      const m = now();
      const r = rec();
      if (r && r.id === m?.id) return r.stopping ? t("Sending the last words") : `${t("Recording")} ${clock(Date.now() - r.started)}`;
      return m?.state === "live" ? t("Recording") : m?.state === "finishing" ? t("Transcribing") : "";
    },
    menu(anchor, other) {
      void api.speech().then((s) => {
        speech = s;
        const mic: MenuEntry[] = [
          { label: t("Microphone"), icon: "audio", run: () => void start(false) },
          { label: t("Microphone and the sound of a call"), icon: "monitor", run: () => void start(true) },
        ];
        const setup: MenuEntry = { label: s.ready ? t("Speech recognition") : t("Set up speech recognition on this computer"), icon: "settings", run: () => requestAnimationFrame(() => speechDialog(engine, () => toast({ message: t("Ready. Press Start to record."), tone: "success" }))) };
        const place = { page: host.page(), block: host.block(), id: "" };
        const past: MenuEntry[] = [
          { kind: "heading", label: t("A finished meeting") },
          { label: t("From Zoom, Google Meet or Teams"), icon: "cloud", run: () => requestAnimationFrame(() => servicesDialog(engine, place, brought)) },
          { label: s.ready ? t("A recording or a transcript file") : t("Choose a transcript file"), icon: "upload", run: () => pickFiles(engine, place, brought) },
        ];
        openMenu(anchor, s.ready ? [{ kind: "heading", label: t("Written down on this computer") }, ...mic, ...past, { kind: "separator" }, setup] : [setup, ...past, { kind: "heading", label: t("Sent to your AI provider afterwards") }, ...other], { side: "bottom", align: "end", label: t("Record from") });
      }, engine.reportError);
    },
    destroy() {
      dead = true;
      clearInterval(tick);
      cancelAnimationFrame(frame);
      host.dom.removeEventListener("click", jump);
      unwatch();
    },
  };
}
