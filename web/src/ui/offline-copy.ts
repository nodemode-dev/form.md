import type { Engine } from "../engine";
import { t } from "../engine/i18n";
import { copyText } from "./form";
import { docText, openHistory } from "./history-dialog";
import { toast } from "./toast";

export function tellOfflineCopy(engine: Engine, pageId: string, state: Uint8Array | null): void {
  if (!state) {
    toast({
      id: `offline-copy-${pageId}`,
      tone: "warning",
      message: t("This page was tidied up while you were away. What you had here, with anything written offline, is in Page history as Offline changes."),
      durationMs: 0,
      action: { label: t("Page history"), run: () => openHistory(engine, pageId) },
    });
    return;
  }
  const text = docText(state);
  toast({
    id: `offline-copy-${pageId}`,
    tone: "danger",
    message: t("You can no longer edit this page, so what you wrote offline could not be added to it. Copy it now to keep it."),
    durationMs: 0,
    action: { label: t("Copy"), run: () => void copyText(text).then((ok) => toast(ok ? { id: "offline-copied", tone: "success", message: t("Copied") } : { id: "offline-copied", tone: "danger", message: t("Could not copy") })) },
  });
}
