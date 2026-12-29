import { ApiError } from "../../engine/api";

const QUIET = 45;
const RATE = 16000;

export type SoundKind = "mic" | "call";

export class NativeSound {
  onEnd: (() => void) | null = null;
  onSilence: (() => void) | null = null;
  private take: ((pcm: Int16Array, peak: number) => void) | null = null;
  private heard = false;
  private count = 0;
  private closed = false;

  private constructor(
    private readonly cancel: AbortController,
    private readonly reader: ReadableStreamDefaultReader<Uint8Array>,
  ) {
    void this.read();
  }

  static async open(kind: SoundKind): Promise<NativeSound> {
    const cancel = new AbortController();
    const res = await fetch(`/api/speech/sound/${kind}`, { method: "POST", credentials: "same-origin", signal: cancel.signal });
    if (!res.ok || !res.body) {
      const body = (await res.json().catch(() => null)) as { error?: { code: string; message: string } } | null;
      throw new ApiError(res.status, body?.error?.code ?? "http_error", body?.error?.message ?? `HTTP ${res.status}`);
    }
    return new NativeSound(cancel, res.body.getReader());
  }

  start(take: (pcm: Int16Array, peak: number) => void): void {
    this.take = take;
  }

  stop(): void {
    this.closed = true;
    this.take = null;
    this.cancel.abort();
  }

  private async read(): Promise<void> {
    let odd: number | null = null;
    try {
      for (;;) {
        const { done, value } = await this.reader.read();
        if (done) break;
        if (!value.length) continue;
        const bytes: Uint8Array = new Uint8Array(value.length + (odd === null ? 0 : 1));
        if (odd !== null) bytes[0] = odd;
        bytes.set(value, bytes.length - value.length);
        odd = bytes.length % 2 ? (bytes[bytes.length - 1] as number) : null;
        if (this.take) this.give(new Int16Array(bytes.buffer, 0, bytes.length >> 1));
      }
    } catch {
      if (this.closed) return;
    }
    if (!this.closed) this.onEnd?.();
  }

  private give(pcm: Int16Array): void {
    let peak = 0;
    for (const v of pcm) if (Math.abs(v) > peak) peak = Math.abs(v);
    this.take?.(pcm, peak / 32768);
    if (this.heard) return;
    this.heard = peak > 0;
    this.count += pcm.length;
    if (!this.heard && this.count > QUIET * RATE) {
      this.heard = true;
      this.onSilence?.();
    }
  }
}
