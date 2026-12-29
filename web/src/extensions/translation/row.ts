import { t } from "../../engine/i18n";
import { h, setAttr, setText } from "../../ui/dom";
import { iconNode } from "../../ui/icons";
import type { Segment, TermHit } from "./api";
import { direction, originLabel, segLabel } from "./labels";

const TAG = /\{\d{1,6}\}/g;

export interface RowEl extends HTMLElement {
  parts: { num: HTMLElement; source: HTMLElement; target: HTMLElement; state: HTMLElement; stateText: HTMLElement; origin: HTMLElement; marks: Record<"changed" | "repeat" | "note" | "lock" | "alert" | "failed", HTMLElement>; shown: string };
}

export interface RowView {
  segment: Segment;
  number: number;
  place: number;
  size: number;
  active: boolean;
  problems: number;
  failed: boolean;
  terms: TermHit[];
  shut: boolean;
  starts: boolean;
}

export function tagsOf(text: string): string[] {
  return text.match(TAG) ?? [];
}

export function missingTags(source: string, target: string): string[] {
  const have = tagsOf(target);
  return tagsOf(source).filter((x) => {
    const i = have.indexOf(x);
    if (i >= 0) have.splice(i, 1);
    return i < 0;
  });
}

function tagTitle(s: Segment, tag: string): string {
  const n = Number(tag.slice(1, -1));
  const x = s.tags?.find((v) => v.n === n);
  return x?.name ? x.name.replace(/_/g, " ") : tag;
}

function paintSource(el: HTMLElement, s: Segment, terms: TermHit[], interactive: boolean): void {
  const cuts = [...terms].sort((a, b) => a.start - b.start || b.end - a.end);
  const out = document.createDocumentFragment();
  const plain = (text: string, into: Node) => {
    let last = 0;
    for (const m of text.matchAll(TAG)) {
      if (m.index > last) into.appendChild(document.createTextNode(text.slice(last, m.index)));
      into.appendChild(h(interactive ? "button" : "span", { class: "tr-tag", attrs: { ...(interactive ? { type: "button", tabindex: "-1" } : {}), "data-tag": m[0], title: tagTitle(s, m[0]) }, text: m[0].slice(1, -1) }));
      last = m.index + m[0].length;
    }
    if (last < text.length) into.appendChild(document.createTextNode(text.slice(last)));
  };
  let at = 0;
  for (const c of cuts) {
    if (c.start < at || c.end <= c.start || c.end > s.source.length) continue;
    plain(s.source.slice(at, c.start), out);
    const mark = h("mark", { class: "tr-term", attrs: { title: c.target, "data-status": c.status } });
    plain(s.source.slice(c.start, c.end), mark);
    out.append(mark);
    at = c.end;
  }
  plain(s.source.slice(at), out);
  el.replaceChildren(out);
}

export function markMissing(source: HTMLElement, text: string, target: string, on: boolean): void {
  const missing = on ? missingTags(text, target) : [];
  for (const el of source.querySelectorAll<HTMLElement>(".tr-tag")) {
    const i = missing.indexOf(el.dataset.tag ?? "");
    if (i >= 0) missing.splice(i, 1);
    setAttr(el, "data-missing", i >= 0 ? "true" : null);
  }
}

export function createRow(src: string, tgt: string): RowEl {
  const mark = (icon: Parameters<typeof iconNode>[0], name: string) => h("span", { class: "tr-mark", attrs: { "data-mark": name } }, iconNode(icon));
  const marks = { changed: mark("refresh", "changed"), repeat: mark("copy", "repeat"), note: mark("comment", "note"), lock: mark("lock", "lock"), alert: mark("alert", "alert"), failed: mark("offline", "failed") };
  const num = h("span", { class: "tr-row__num" });
  const source = h("div", { class: "tr-text tr-row__source", attrs: { lang: src, dir: direction(src) } });
  const target = h("div", { class: "tr-text tr-row__target", attrs: { lang: tgt, dir: direction(tgt) } });
  const stateText = h("span");
  const state = h("span", { class: "tr-state" }, h("i"), stateText);
  const origin = h("span", { class: "tr-origin" });
  const row = h("div", { class: "tr-row", attrs: { role: "listitem" } }, num, source, h("div", { class: "tr-row__cell" }, target), h("div", { class: "tr-row__side" }, state, origin, h("span", { class: "tr-marks" }, marks.failed, marks.alert, marks.changed, marks.repeat, marks.note, marks.lock))) as unknown as RowEl;
  row.parts = { num, source, target, state, stateText, origin, marks, shown: "" };
  return row;
}

function flag(el: HTMLElement, on: boolean, label: string): void {
  el.hidden = !on;
  if (!on) return;
  setAttr(el, "title", label);
  setAttr(el, "aria-label", label);
}

export function paintRow(row: RowEl, v: RowView): void {
  const { parts } = row;
  const s = v.segment;
  setAttr(row, "data-id", s.id);
  setAttr(row, "data-active", v.active ? "true" : null);
  setAttr(row, "aria-current", v.active ? "true" : null);
  setAttr(row, "aria-posinset", String(v.place + 1));
  setAttr(row, "aria-setsize", String(v.size));
  setAttr(row, "data-state", s.state);
  setAttr(row, "data-locked", s.locked ? "true" : null);
  setAttr(row, "data-shut", v.shut ? "true" : null);
  setAttr(row, "data-starts", v.starts ? "true" : null);
  setText(parts.num, String(v.number));
  const key = `${s.source}\u0000${v.active ? `1${v.terms.map((x) => `${x.start}-${x.end}`).join()}` : ""}`;
  if (parts.shown !== key) {
    parts.shown = key;
    paintSource(parts.source, s, v.active ? v.terms : [], v.active);
  }
  markMissing(parts.source, s.source, s.target, !!s.target && !v.active);
  if (parts.target.textContent !== s.target) parts.target.textContent = s.target;
  setAttr(parts.state, "data-seg", s.state);
  setText(parts.stateText, segLabel(s.state));
  setText(parts.origin, s.origin === "repeat" ? "" : originLabel(s.origin, s.score));
  flag(parts.marks.repeat, s.origin === "repeat", t("Repeated"));
  flag(parts.marks.changed, !!s.before, t("Source changed"));
  flag(parts.marks.note, !!s.note, t("Has a note"));
  flag(parts.marks.lock, s.locked, t("Locked"));
  flag(parts.marks.alert, v.problems > 0, t("Has a problem"));
  flag(parts.marks.failed, v.failed, t("Not saved"));
}
