import type { Engine } from "../../engine";
import { ApiError } from "../../engine/api";
import { formatRelative } from "../../engine/format";
import { t } from "../../engine/i18n";
import { simpleDialog } from "../../ui/dialog";
import { h, setText } from "../../ui/dom";
import { actions, button, chooseFiles, field, input, status } from "../../ui/form";
import { iconNode } from "../../ui/icons";
import { toast } from "../../ui/toast";
import { type ChannelInput, meetingApi, type MeetingView } from "./meeting-api";
import { RATE } from "./meeting-record";

export interface ServiceInfo {
  id: "zoom" | "meet" | "teams";
  name: string;
  ready: boolean;
  linked: boolean;
  account: string;
}

interface Services {
  services: ServiceInfo[];
  can_manage: boolean;
  return_address: string;
}

interface Past {
  ref: string;
  title: string;
  started: number;
  minutes: number;
}

export interface Place {
  page: string;
  block: string;
  id: string;
}

const enc = encodeURIComponent;
const SOUND = ".m4a,.mp3,.wav,.ogg,.oga,.opus,.webm,.mp4,.flac,.aac";
const TEXT = ".vtt,.srt,.txt,.docx,.sbv";
const MAX_SOUND = 1.5e9;

function person(file: string): string {
  const bare = file.replace(/\.[^.]+$/, "").replace(/^[Aa]udio(?=[^a-z])/, "").replace(/\d{5,}$/, "").replace(/[_-]+/g, " ");
  return bare.replace(/(\p{Ll})(\p{Lu})/gu, "$1 $2").trim();
}

async function decode(file: File): Promise<Int16Array> {
  const probe = new OfflineAudioContext(1, 1, RATE);
  const sound = await probe.decodeAudioData(await file.arrayBuffer());
  const out = new Int16Array(sound.length);
  const channels = Array.from({ length: sound.numberOfChannels }, (_, i) => sound.getChannelData(i));
  for (let i = 0; i < out.length; i++) {
    let v = 0;
    for (const c of channels) v += c[i] as number;
    out[i] = Math.max(-1, Math.min(1, v / channels.length)) * 32767;
  }
  return out;
}

export async function addSound(engine: Engine, at: Place, files: File[], done: (v: MeetingView) => void): Promise<void> {
  const api = meetingApi(engine);
  let list = files;
  if (list.length > 1) list = list.filter((f) => !/^audio_only/i.test(f.name) && !/^zoom_\d/i.test(f.name));
  if (list.some((f) => f.size > MAX_SOUND)) throw new Error(t("That recording is too large to open here."));
  const note = toast({ id: "meeting-sound", message: t("Opening the recording"), durationMs: 0 });
  try {
    const many = list.length > 1;
    const channels: ChannelInput[] = list.map((f, i) => (many ? { channel: `p${i}`, kind: "one", name: person(f.name) } : { channel: "room", kind: "split" }));
    let id = "";
    const lengths: number[] = [];
    for (const [i, f] of list.entries()) {
      let pcm: Int16Array;
      try {
        pcm = await decode(f);
      } catch {
        throw new Error(t("{name} is not a recording this browser can open.", { name: f.name }));
      }
      lengths.push(pcm.length);
      if (!id) {
        const v = await api.create({ page_id: at.page, block_id: at.block, source: many ? "zoom" : "file", started_at: f.lastModified ? f.lastModified - Math.round((pcm.length / RATE) * 1000) : 0, channels });
        id = v.meeting?.id ?? "";
        done(v);
      }
      const step = 60 * RATE;
      for (let from = 0; from < pcm.length; from += step) await api.audio(id, (channels[i] as ChannelInput).channel, from, pcm.subarray(from, from + step));
    }
    done(await api.stop(id));
    if (many && Math.max(...lengths) - Math.min(...lengths) > 5 * RATE) toast({ message: t("The recordings have different lengths. Check that the lines are in the right order."), tone: "warning" });
  } finally {
    note.dismiss();
  }
}

const base64 = (file: File) =>
  new Promise<string>((ok, no) => {
    const r = new FileReader();
    r.onload = () => ok(String(r.result).split(",")[1] ?? "");
    r.onerror = () => no(r.error);
    r.readAsDataURL(file);
  });

export function pickFiles(engine: Engine, at: Place, done: (v: MeetingView) => void): void {
  void chooseFiles(at.id ? TEXT : `${SOUND},${TEXT}`, !at.id)
    .then(async (files) => {
      if (!files.length) return;
      const isText = (f: File) => TEXT.split(",").some((x) => f.name.toLowerCase().endsWith(x));
      const text = files.find(isText);
      const sound = files.filter((f) => !isText(f));
      if (sound.length && !at.id) await addSound(engine, at, sound, done);
      else if (text) await official(engine, at, { name: text.name, file: await base64(text), started: text.lastModified }, done);
    })
    .catch((e: unknown) => (e instanceof ApiError ? engine.reportError(e) : toast({ message: e instanceof Error ? e.message : t("The file could not be read."), tone: "warning" })));
}

async function official(engine: Engine, at: Place, body: { service?: string; ref?: string; name?: string; file?: string; started?: number }, done: (v: MeetingView) => void): Promise<void> {
  const v = await engine.api.http.post<MeetingView>("/api/meetings/official", { ...(at.id ? { id: at.id } : { page_id: at.page, block_id: at.block }), ...body });
  done(v);
  toast({ message: at.id ? t("The names from the transcript are on the lines.") : t("The transcript is ready."), tone: "success" });
}

export function servicesDialog(engine: Engine, at: Place, done: (v: MeetingView) => void): void {
  const { get, post, put, del } = engine.api.http;
  let closed = false;
  let timer: ReturnType<typeof setTimeout> | undefined;
  simpleDialog(
    at.id ? t("Names from the call") : t("From Zoom, Google Meet or Teams"),
    (body, close) => {
      const lead = h("p", { class: "section__lead", text: at.id ? t("The call's own transcript knows who spoke. form.md puts its names on the lines you recorded and keeps your words and corrections.") : t("Bring in a finished meeting. Transcription has to be on in the call.") });
      const list = h("div", { class: "rows" });
      const pastTitle = h("h3", { class: "section__title" });
      const past = h("div", { class: "rows meeting-past" });
      const st = status();
      const file = button(t("Choose a transcript file"), "default", "upload");
      file.addEventListener("click", () => {
        close();
        pickFiles(engine, at, done);
      });
      const end = button(t("Close"));
      end.addEventListener("click", close);
      pastTitle.hidden = past.hidden = true;

      const recent = (s: ServiceInfo) => {
        st.say(t("Looking for meetings"));
        get<{ meetings: Past[] }>(`/api/meeting-services/${s.id}/recent`).then(
          ({ meetings }) => {
            st.clear();
            pastTitle.hidden = past.hidden = false;
            setText(pastTitle, s.name);
            past.replaceChildren(
              ...(meetings.length
                ? meetings.map((m) => {
                    const use = button(t("Use"));
                    use.addEventListener("click", () => {
                      use.disabled = true;
                      st.say(t("Fetching the transcript"));
                      official(engine, at, { service: s.id, ref: m.ref, started: m.started }, done).then(close, (e: unknown) => {
                        use.disabled = false;
                        st.error(e);
                      });
                    });
                    return h("div", { class: "row" }, iconNode("calendar"), h("div", { class: "row__main" }, h("span", { class: "row__title", text: m.title || new Date(m.started).toLocaleString() }), h("span", { class: "row__meta", text: [formatRelative(m.started), m.minutes ? t("{n} min", { n: m.minutes }) : ""].filter(Boolean).join(" · ") })), use);
                  })
                : [h("p", { class: "section__lead", text: t("No finished meetings with a transcript were found.") })]),
            );
          },
          (e: unknown) => st.error(e),
        );
      };

      const setup = (s: ServiceInfo, address: string) =>
        simpleDialog(t("Set up {name}", { name: s.name }), (box, shut) => {
          const id = input({ autocomplete: "off" });
          const key = input({ type: "password", autocomplete: "new-password" });
          const back = input({ value: address });
          back.readOnly = true;
          const save = button(t("Save"), "primary", undefined, "submit");
          const cancel = button(t("Cancel"), "ghost");
          cancel.addEventListener("click", shut);
          const how = {
            zoom: t("Make a General app that is user-managed at marketplace.zoom.us. It is free. Give it the scopes for listing your own cloud recordings and reading their files, and add the return address."),
            meet: t("Make an OAuth client for a web application in Google Cloud, turn on the Google Meet REST API, and add the return address."),
            teams: t("Register an app in Microsoft Entra with the return address. A Teams admin has to allow transcripts and speaker names for apps."),
          }[s.id];
          const form = h("form", { class: "form-grid" }, h("p", { class: "section__lead", text: how }), field(t("Return address"), back), field(t("Client ID"), id), field(t("Client secret"), key), actions(cancel, save));
          form.addEventListener("submit", (e) => {
            e.preventDefault();
            put<Services>(`/api/meeting-services/${s.id}`, { client_id: id.value, client_secret: key.value }).then((x) => {
              shut();
              paint(x);
            }, engine.reportError);
          });
          box.append(form);
          return id;
        });

      const paint = (all: Services) => {
        list.replaceChildren(
          ...all.services.map((s) => {
            const go = button(!s.ready ? t("Set up") : s.linked ? t("Choose a meeting") : t("Connect"), s.linked ? "primary" : "default");
            go.disabled = !s.ready && !all.can_manage;
            go.addEventListener("click", () => {
              if (!s.ready) setup(s, all.return_address);
              else if (s.linked) recent(s);
              else {
                const tab = window.open("", "_blank");
                post<{ url: string }>(`/api/meeting-services/${s.id}/connect`).then(({ url }) => {
                  if (tab) tab.location.href = url;
                  else window.open(url, "_blank");
                  st.say(t("Allow form.md in the window that opened. This one goes on by itself."));
                  wait(s.id, 0);
                }, (e: unknown) => {
                  tab?.close();
                  st.error(e);
                });
              }
            });
            const off = button(t("Disconnect"), "ghost");
            off.hidden = !s.linked;
            off.addEventListener("click", () => void del(`/api/meeting-services/${s.id}/link`).then(load, engine.reportError));
            return h("div", { class: "row" }, iconNode("cloud"), h("div", { class: "row__main" }, h("span", { class: "row__title", text: s.name }), h("span", { class: "row__meta", text: s.linked ? s.account || t("Connected") : s.ready ? t("Not connected") : all.can_manage ? t("Not set up on this server") : t("An admin of this server has to set this up") })), off, go);
          }),
        );
      };
      const wait = (id: string, n: number) => {
        clearTimeout(timer);
        if (closed || n > 150) return;
        timer = setTimeout(() => {
          void get<Services>("/api/meeting-services").then((x) => {
            if (closed) return;
            if (x.services.find((s) => s.id === id)?.linked) {
              st.clear();
              paint(x);
            } else wait(id, n + 1);
          }, () => wait(id, n + 1));
        }, 2000);
      };
      const load = () => get<Services>("/api/meeting-services").then((x) => !closed && paint(x), engine.reportError);
      body.append(h("div", { class: "form-grid" }, lead, list, pastTitle, past, st.el, actions(file, end)));
      void load();
      return end;
    },
    () => {
      closed = true;
      clearTimeout(timer);
    },
    "md",
  );
}
