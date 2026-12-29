import type { Engine } from "../../engine";
import { ApiError, request } from "../../engine/api";

export interface SpeechModel {
  id: string;
  name: string;
  size: number;
  licence: string;
  installed: boolean;
  chosen: boolean;
}

export interface SpeechStatus {
  supported: boolean;
  ready: boolean;
  can_manage: boolean;
  models: SpeechModel[];
  prompt: string;
  sound?: { mic?: boolean; call?: boolean };
  task?: { state: string; model: string; done: number; total: number; error?: string };
}

export type Agents = "off" | "after" | "live";

export interface Meeting {
  id: string;
  page_id: string;
  block_id: string;
  source: string;
  state: "live" | "finishing" | "done" | "failed";
  started_at: number;
  lang: string;
  people: number;
  keep_audio: boolean;
  has_audio: boolean;
  agents: Agents;
  error?: string;
  rev: number;
  created_by: string;
  can_edit: boolean;
  progress?: number;
}

export interface Speaker {
  id: string;
  n: number;
  name: string;
  origin?: string;
}

export interface Line {
  id: string;
  speaker: string;
  start: number;
  end: number;
  text: string;
  edited?: boolean;
  gone?: boolean;
}

export interface MeetingView {
  meeting: Meeting | null;
  speakers: Speaker[];
  lines: Line[];
  whole: boolean;
}

export interface Seen {
  at: number;
  kind: "agent" | "provider" | "service";
  name: string;
  what: string;
  place: string;
  amount: number;
  times: number;
}

export interface ChannelInput {
  channel: string;
  kind: "one" | "split";
  name?: string;
}

const enc = encodeURIComponent;

export type MeetingApi = ReturnType<typeof meetingApi>;

export function meetingApi(engine: Engine) {
  const { get, post, patch, del } = engine.api.http;
  const at = (id: string) => `/api/meetings/${enc(id)}`;
  return {
    speech: () => get<SpeechStatus>("/api/speech"),
    install: (id: string) => post<SpeechStatus>(`/api/speech/models/${enc(id)}`),
    uninstall: (id: string) => del(`/api/speech/models/${enc(id)}`),
    find: (page: string, block: string) => get<MeetingView>(`/api/meetings?page_id=${enc(page)}&block_id=${enc(block)}`),
    create: (body: { page_id: string; block_id: string; source: string; started_at?: number; keep_audio?: boolean; lang?: string; channels: ChannelInput[] }) => post<MeetingView>("/api/meetings", body),
    since: (id: string, rev: number) => get<MeetingView>(`${at(id)}?since=${rev}`),
    update: (id: string, body: Partial<Pick<Meeting, "lang" | "keep_audio" | "agents">>) => patch<MeetingView>(at(id), body),
    remove: (id: string) => del(at(id)),
    stop: (id: string) => post<MeetingView>(`${at(id)}/stop`),
    again: (id: string, people: number) => post<MeetingView>(`${at(id)}/again`, { people }),
    speaker: (id: string, speaker: string, body: { name?: string; into?: string }) => patch<MeetingView>(`${at(id)}/speakers/${enc(speaker)}`, body),
    line: (id: string, line: string, body: { text?: string; speaker?: string; delete?: boolean }) => patch<MeetingView>(`${at(id)}/lines/${enc(line)}`, body),
    access: (id: string) => get<{ access: Seen[] }>(`${at(id)}/access`).then((r) => r.access),
    summary: (id: string, body: { model: string; prompt: string; notes: string }) => request<{ text: string; loose: number; by: string }>(fetch, "POST", `${at(id)}/summary`, body, 300000),
    vtt: (id: string) => `${at(id)}/transcript.vtt`,
    audio: async (id: string, channel: string, from: number, pcm: Int16Array): Promise<number> => {
      const res = await fetch(`${at(id)}/audio?channel=${enc(channel)}&at=${from}`, { method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/octet-stream" }, body: pcm as unknown as BodyInit });
      const body = (await res.json().catch(() => null)) as { end?: number; error?: { code: string; message: string } } | null;
      if (!res.ok) throw new ApiError(res.status, body?.error?.code ?? "http_error", body?.error?.message ?? `HTTP ${res.status}`);
      return body?.end ?? from + pcm.length;
    },
  };
}
