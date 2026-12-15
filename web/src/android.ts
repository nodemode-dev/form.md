export interface FormPlatform { os: string; form: "desktop" | "tablet" | "phone" }

interface Bridge {
  termuxState(): string;
  termuxAllow(token: string): void;
  termuxCheck(token: string, names: string): void;
  termuxRun(token: string, program: string): void;
}

const pending = new Map<string, (label: string) => void>();
let seq = 0;

export function platform(): FormPlatform | null {
  const p = (window as unknown as { __FORM_PLATFORM__?: FormPlatform }).__FORM_PLATFORM__;
  return p && p.os === "android" ? p : null;
}

export const onAndroid = (): boolean => platform() !== null;

function bridge(): Bridge | null {
  return (window as unknown as { FormmdAndroid?: Bridge }).FormmdAndroid ?? null;
}

(window as unknown as { __formmdAndroidDone?: (token: string, label: string) => void }).__formmdAndroidDone = (token, label) => {
  const done = pending.get(token);
  pending.delete(token);
  done?.(label);
};

function call(start: (b: Bridge, token: string) => void): Promise<string> {
  const b = bridge();
  if (!b) return Promise.resolve("");
  const token = `t${++seq}`;
  return new Promise((resolve) => {
    pending.set(token, resolve);
    start(b, token);
  });
}

export function termuxState(): { installed: boolean; permission: boolean } {
  try {
    const raw = JSON.parse(bridge()?.termuxState() ?? "{}") as { installed?: boolean; permission?: boolean };
    return { installed: raw.installed === true, permission: raw.permission === true };
  } catch {
    return { installed: false, permission: false };
  }
}

export const termuxAllow = (): Promise<boolean> => call((b, token) => b.termuxAllow(token)).then((said) => said === "yes");

export async function termuxCheck(names: string[]): Promise<{ ok: boolean; found: string[]; error: string }> {
  const said = await call((b, token) => b.termuxCheck(token, names.join(",")));
  try {
    const raw = JSON.parse(said) as { ok?: boolean; found?: string[]; error?: string };
    return { ok: raw.ok === true, found: Array.isArray(raw.found) ? raw.found : [], error: raw.error ?? "" };
  } catch {
    return { ok: false, found: [], error: "" };
  }
}

interface Incoming { name: string; mime: string; data: string }

export function acceptIncoming(open: (files: File[]) => void): void {
  (window as unknown as { __formmdIncoming?: (list: Incoming[]) => void }).__formmdIncoming = (list) => {
    const files = list.map((f) => {
      const raw = atob(f.data);
      const bytes = new Uint8Array(raw.length);
      for (let i = 0; i < raw.length; i++) bytes[i] = raw.charCodeAt(i);
      return new File([bytes], f.name, { type: f.mime || "application/octet-stream" });
    });
    if (files.length) open(files);
  };
}

export const termuxRun =(program: string): Promise<boolean> => call((b, token) => b.termuxRun(token, program)).then((said) => said === "ok");
