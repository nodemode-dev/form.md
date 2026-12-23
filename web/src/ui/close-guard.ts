import { t } from "../engine/i18n";
import { confirmDialog } from "./dialog";

interface Internals {
  invoke(cmd: string, args?: Record<string, unknown>): Promise<unknown>;
  transformCallback(callback: () => void): number;
}

export function guardClose(unsaved: () => boolean): void {
  const shell = (window as unknown as { __TAURI_INTERNALS__?: Internals }).__TAURI_INTERNALS__;
  if (!shell) return;
  const answer = (action: string) => void shell.invoke("close_guard", { action }).catch(() => undefined);
  const mayClose = async (): Promise<boolean> => {
    if (!unsaved()) return true;
    answer("ask");
    return confirmDialog({ title: t("Close form.md?"), body: t("A meeting recording is not in its page yet. If you close now, it is lost."), confirm: t("Close"), variant: "danger" });
  };
  let asking = false;
  const handler = shell.transformCallback(() => {
    if (asking) return;
    asking = true;
    void mayClose()
      .then((ok) => answer(ok ? "close" : "stay"), () => answer("stay"))
      .finally(() => (asking = false));
  });
  void shell.invoke("plugin:event|listen", { event: "fm-close-requested", target: { kind: "Any" }, handler }).then(() => answer("ready"), () => undefined);
}
