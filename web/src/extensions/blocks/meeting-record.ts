import type { Engine } from "../../engine";
import { ApiError } from "../../engine/api";
import { t } from "../../engine/i18n";
import { toast } from "../../ui/toast";
import { type ChannelInput, meetingApi, type MeetingView, type SpeechStatus } from "./meeting-api";
import { NativeSound, type SoundKind } from "./meeting-native";
import tapUrl from "./meeting-tap?worker&url";

export const RATE = 16000;
const PIECE = 4 * RATE;
const MOST = 60 * RATE;
const MAX_MS = 4 * 60 * 60 * 1000 - 60000;

export const recordings = new Map<string, Recording>();

const lost = () => toast({ message: t("The call's sound is no longer shared. Your microphone is still recorded."), tone: "warning" });

class Outbox {
  private parts: Int16Array[] = [];
  private held = 0;
  private sent = 0;
  private flying: Promise<void> | null = null;
  private closing = false;

  constructor(
    private readonly put: (from: number, pcm: Int16Array) => Promise<number>,
    private readonly gone: (e: unknown) => void,
  ) {}

  push(pcm: Int16Array): void {
    this.parts.push(pcm);
    this.held += pcm.length;
    if (this.held >= PIECE) void this.flush();
  }

  waiting(): number {
    return this.held / RATE;
  }

  private take(): Int16Array {
    const out = new Int16Array(Math.min(this.held, MOST));
    let n = 0;
    for (const p of this.parts) {
      if (n >= out.length) break;
      out.set(p.subarray(0, out.length - n), n);
      n += Math.min(p.length, out.length - n);
    }
    return out;
  }

  private drop(n: number): void {
    this.held -= n;
    this.sent += n;
    while (n > 0) {
      const p = this.parts[0] as Int16Array;
      if (p.length > n) {
        this.parts[0] = p.subarray(n);
        return;
      }
      n -= p.length;
      this.parts.shift();
    }
  }

  flush(): Promise<void> {
    this.flying ??= this.run().finally(() => (this.flying = null));
    return this.flying;
  }

  private async run(): Promise<void> {
    while (this.held >= (this.closing ? 1 : PIECE)) {
      const pcm = this.take();
      try {
        await this.put(this.sent, pcm);
        this.drop(pcm.length);
      } catch (e) {
        if (e instanceof ApiError && e.status >= 400 && e.status < 500 && e.status !== 408 && e.status !== 429 && e.status !== 401) {
          this.gone(e);
          this.drop(this.held);
          return;
        }
        await new Promise((r) => setTimeout(r, 3000));
      }
    }
  }

  async close(): Promise<void> {
    this.closing = true;
    while (this.held > 0) await this.flush();
  }
}

export class Recording {
  readonly started = Date.now();
  id = "";
  stopping = false;
  peak = 0;
  onChange: (() => void) | null = null;
  private streams: MediaStream[] = [];
  private natives: NativeSound[] = [];
  private taps: { box: Outbox; end(): Promise<void> }[] = [];
  private audio: AudioContext | null = null;
  private limit = 0;
  private lost = false;

  private constructor(
    private readonly engine: Engine,
    readonly block: string,
  ) {}

  private async native(kind: SoundKind): Promise<NativeSound> {
    const x = await NativeSound.open(kind);
    this.natives.push(x);
    return x;
  }

  private async listen(stream: MediaStream, take: (pcm: Int16Array, peak: number) => void): Promise<() => Promise<void>> {
    if (!this.audio) {
      this.audio = new AudioContext();
      await this.audio.audioWorklet.addModule(tapUrl);
    }
    const quiet = this.audio.createGain();
    quiet.gain.value = 0;
    quiet.connect(this.audio.destination);
    const node = new AudioWorkletNode(this.audio, "formmd-tap", { numberOfInputs: 1, numberOfOutputs: 1 });
    let ended: (() => void) | null = null;
    node.port.onmessage = (e: MessageEvent<{ pcm?: Int16Array; peak?: number; done?: boolean }>) => {
      if (e.data.pcm) take(e.data.pcm, e.data.peak ?? 0);
      if (e.data.done) ended?.();
    };
    this.audio.createMediaStreamSource(stream).connect(node);
    node.connect(quiet);
    return () =>
      new Promise<void>((done) => {
        const timer = setTimeout(done, 1000);
        ended = () => {
          clearTimeout(timer);
          done();
        };
        node.port.postMessage("end");
      });
  }

  static async start(engine: Engine, page: string, block: string, withCall: boolean, me: string, own: SpeechStatus["sound"] = {}): Promise<{ rec: Recording; view: MeetingView }> {
    const r = new Recording(engine, block);
    try {
      const mic = own.mic ? await r.native("mic") : await navigator.mediaDevices.getUserMedia({ audio: { echoCancellation: withCall, noiseSuppression: withCall, autoGainControl: true } });
      if (mic instanceof MediaStream) r.streams.push(mic);
      let call: MediaStream | NativeSound | null = null;
      if (withCall && own.call) {
        call = await r.native("call");
        call.onSilence = () => toast({ message: t("Nothing has been heard from the call yet. If someone has spoken, check that this computer plays the call. On a Mac, also allow form.md under Privacy and Security, System Audio Recording."), tone: "warning" });
      } else if (withCall) {
        const shared = await navigator.mediaDevices.getDisplayMedia({ video: true, audio: true });
        r.streams.push(shared);
        for (const v of shared.getVideoTracks()) v.enabled = false;
        if (shared.getAudioTracks().length) call = new MediaStream(shared.getAudioTracks());
        else toast({ message: t("No tab or system audio was shared, so only the microphone is recorded."), tone: "warning" });
      }
      const channels: ChannelInput[] = call ? [{ channel: "me", kind: "one", name: me }, { channel: "call", kind: "split" }] : [{ channel: "room", kind: "split" }];
      const api = meetingApi(engine);
      const view = await api.create({ page_id: page, block_id: block, source: call ? "call" : "room", started_at: r.started, channels });
      r.id = view.meeting?.id ?? "";
      for (const [i, from] of [mic, ...(call ? [call] : [])].entries()) {
        const name = (channels[i] as ChannelInput).channel;
        const box = new Outbox((at, pcm) => api.audio(r.id, name, at, pcm), (e) => r.end(e));
        const take = (pcm: Int16Array, peak: number) => {
          r.peak = Math.max(r.peak * 0.6, peak);
          box.push(pcm);
        };
        if (from instanceof NativeSound) {
          from.start(take);
          from.onEnd = () => !r.stopping && (from === mic ? void r.stop() : lost());
          r.taps.push({ box, end: () => Promise.resolve(from.stop()) });
        } else r.taps.push({ box, end: await r.listen(from, take) });
      }
      if (call instanceof MediaStream) call.getAudioTracks()[0]?.addEventListener("ended", () => !r.stopping && lost());
      r.limit = window.setTimeout(() => void r.stop(), MAX_MS);
      recordings.set(block, r);
      return { rec: r, view };
    } catch (e) {
      r.release();
      throw e;
    }
  }

  waiting(): number {
    return Math.max(0, ...this.taps.map((x) => x.box.waiting()));
  }

  private end(e: unknown): void {
    if (this.lost) return;
    this.lost = true;
    this.engine.reportError(e);
    void this.stop();
  }

  private release(): void {
    clearTimeout(this.limit);
    for (const s of this.streams) for (const x of s.getTracks()) x.stop();
    for (const x of this.natives) x.stop();
    void this.audio?.close().catch(() => undefined);
  }

  async stop(): Promise<void> {
    if (this.stopping) return;
    this.stopping = true;
    this.onChange?.();
    await Promise.all(this.taps.map((x) => x.end()));
    this.release();
    await Promise.all(this.taps.map((x) => x.box.close()));
    for (;;) {
      try {
        await meetingApi(this.engine).stop(this.id);
        break;
      } catch (e) {
        if (e instanceof ApiError && e.status >= 400 && e.status < 500 && e.status !== 401) break;
        await new Promise((r) => setTimeout(r, 3000));
      }
    }
    recordings.delete(this.block);
    this.onChange?.();
  }
}
