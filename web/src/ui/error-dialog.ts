import { ApiError } from "../engine/api";
import { t } from "../engine/i18n";
import { simpleDialog } from "./dialog";
import { h } from "./dom";
import { type DetailRow, errorMessage } from "./errors";
import { actions, button, copyText } from "./form";
import { toast } from "./toast";

function dataText(e: ApiError, key: string): string {
  const v = e.data[key];
  return typeof v === "string" ? v : "";
}

export function errorDetails(e: unknown, extra: { file?: string } = {}): DetailRow[] {
  const message = errorMessage(e);
  const rows: DetailRow[] = [{ label: t("Message"), value: message }];
  if (e instanceof ApiError) {
    if (e.message && e.message.toLowerCase() !== message.replace(/\.$/, "").toLowerCase()) rows.push({ label: t("Server message"), value: e.message });
    if (e.code) rows.push({ label: t("Code"), value: e.code });
    if (e.status > 0) rows.push({ label: t("HTTP status"), value: String(e.status) });
    const request = dataText(e, "request_id");
    if (request) rows.push({ label: t("Request id"), value: request });
    const cause = dataText(e, "detail");
    if (cause) rows.push({ label: t("Cause"), value: cause });
  } else if (e instanceof Error && e.message) {
    rows.push({ label: t("Cause"), value: e.message });
  }
  if (extra.file) rows.push({ label: t("File"), value: extra.file });
  if (e instanceof ApiError && e.status >= 500) {
    rows.push({ label: t("Log"), value: t("The server keeps warnings and errors in form-md.log in its data folder (~/form.md/form-md.log for the desktop app).") });
  }
  return rows;
}

export function detailsText(groups: DetailRow[][]): string {
  return groups.map((g) => g.map((r) => `${r.label}: ${r.value}`).join("\n")).join("\n\n");
}

export function openErrorDetails(groups: DetailRow[][]): void {
  simpleDialog(
    t("What went wrong"),
    (body) => {
      const list = h("div", { class: "errd" });
      for (const g of groups) {
        const box = h("div", { class: "errd__group" });
        for (const r of g) box.append(h("div", { class: "errd__row" }, h("span", { class: "errd__label", text: r.label }), h("span", { class: "errd__value", text: r.value })));
        list.append(box);
      }
      const copy = button(t("Copy"), "default", "copy");
      copy.addEventListener("click", () => {
        void copyText(detailsText(groups)).then((ok) => {
          if (ok) {
            toast({ id: "error-details-copy", tone: "success", message: t("Copied") });
            return;
          }
          const range = document.createRange();
          range.selectNodeContents(list);
          const sel = window.getSelection();
          sel?.removeAllRanges();
          sel?.addRange(range);
          toast({ id: "error-details-copy", message: t("Press Ctrl+C to copy the selected text") });
        });
      });
      body.append(list, actions(copy));
      return copy;
    },
    undefined,
    "md",
  );
}
