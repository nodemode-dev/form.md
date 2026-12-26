import type { Node as PMNode } from "prosemirror-model";
import { readList } from "../../engine/doc/schema";
import { t } from "../../engine/i18n";
import { h, setAttr } from "../../ui/dom";

export interface CiteSource {
  id: string;
  csl?: Record<string, unknown>;
  locator?: string;
  label?: string;
}

export function sourceTitle(s: CiteSource): string {
  const title = typeof s.csl?.title === "string" ? s.csl.title : "";
  const parts = (s.csl?.issued as { "date-parts"?: unknown[][] } | undefined)?.["date-parts"];
  const year = parts?.[0]?.[0];
  return [title || t("Untitled"), year ? String(year) : ""].filter(Boolean).join(", ");
}

export function dress(dom: HTMLElement, node: PMNode): void {
  if (node.type.name === "bibliography") {
    if (!dom.childElementCount) dom.append(h("p", { class: "bibliography__empty", text: t("Sources cited on this page are listed here.") }));
    return;
  }
  const { items, stale } = node.attrs;
  if (!dom.textContent) dom.textContent = t("Citation");
  setAttr(dom, "title", [...readList<CiteSource>(items).map(sourceTitle), stale ? t("Update citations formats this again.") : ""].filter(Boolean).join("\n") || null);
}
