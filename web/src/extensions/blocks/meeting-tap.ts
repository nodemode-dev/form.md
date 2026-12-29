declare class AudioWorkletProcessor {
  readonly port: MessagePort;
}
declare function registerProcessor(name: string, ctor: new () => AudioWorkletProcessor): void;
declare const sampleRate: number;

const OUT = 16000;
const SEND = 8000;

class Tap extends AudioWorkletProcessor {
  private out = new Int16Array(SEND);
  private filled = 0;
  private sum = 0;
  private count = 0;
  private phase = 0;
  private peak = 0;

  constructor() {
    super();
    this.port.onmessage = () => {
      this.send();
      this.port.postMessage({ done: true });
    };
  }

  private send(): void {
    if (!this.filled) return;
    const pcm = this.out.slice(0, this.filled);
    this.port.postMessage({ pcm, peak: this.peak }, [pcm.buffer]);
    this.filled = 0;
    this.peak = 0;
  }

  process(inputs: Float32Array[][], outputs: Float32Array[][]): boolean {
    const input = inputs[0] ?? [];
    const frames = input[0]?.length ?? outputs[0]?.[0]?.length ?? 128;
    const step = OUT / sampleRate;
    for (let i = 0; i < frames; i++) {
      let v = 0;
      for (const c of input) v += c[i] ?? 0;
      this.sum += input.length ? v / input.length : 0;
      this.count++;
      this.phase += step;
      if (this.phase < 1) continue;
      this.phase -= 1;
      const x = Math.max(-1, Math.min(1, this.sum / this.count));
      this.sum = this.count = 0;
      if (Math.abs(x) > this.peak) this.peak = Math.abs(x);
      this.out[this.filled++] = Math.round(x * 32767);
      if (this.filled === SEND) this.send();
    }
    return true;
  }
}

registerProcessor("formmd-tap", Tap);
