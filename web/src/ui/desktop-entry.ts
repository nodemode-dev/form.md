import { t } from "../engine/i18n";
import { toast } from "./toast";

export interface EntryStatus { outcome: string; appimage: boolean; enabled: boolean; path: string }

type Invoke = (cmd: string, args?: Record<string, unknown>) => Promise<unknown>;

function shell(): Invoke | null {
  const internals = (window as unknown as { __TAURI_INTERNALS__?: { invoke?: Invoke } }).__TAURI_INTERNALS__;
  return typeof internals?.invoke === "function" ? internals.invoke : null;
}

let asked: Promise<EntryStatus | null> | null = null;
let known: EntryStatus | null = null;

export function entryStatus(): Promise<EntryStatus | null> {
  asked ??= (async () => {
    const invoke = shell();
    if (!invoke) return null;
    try {
      known = (await invoke("desktop_entry_status")) as EntryStatus;
    } catch {
      known = null;
    }
    return known;
  })();
  return asked;
}

export const entryKnown = (): EntryStatus | null => known;

export async function setEntry(on: boolean): Promise<boolean> {
  const invoke = shell();
  if (!invoke) return false;
  try {
    await invoke("desktop_entry_set", { on });
    if (known) known = { ...known, enabled: on };
    return true;
  } catch {
    return false;
  }
}

export function noticeEntry(): void {
  void entryStatus().then((s) => {
    if (s?.outcome !== "added") return;
    toast({
      id: "desktop-entry",
      message: t("form.md was added to your applications menu. You can remove it now or turn this off at any time in Settings."),
      durationMs: 15000,
      action: {
        label: t("Remove"),
        run: () =>
          void setEntry(false).then((ok) =>
            toast({
              id: "desktop-entry",
              tone: ok ? "info" : "danger",
              message: ok ? t("form.md was removed from your applications menu. You can add it again in Settings.") : t("form.md could not change its applications menu entry. Try again in Settings."),
            }),
          ),
      },
    });
  });
}
