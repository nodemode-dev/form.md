import { currentLang, t } from "../../engine/i18n";
import { h, setAttr } from "../../ui/dom";
import { select } from "../../ui/form";
import { type Finding, type Origin, type Progress, SEG_STATES, type SegState, type TargetState } from "./api";

const CODES =
  "af am ar az be bg bn bs ca cs cy da de el en en-GB en-US es es-MX et eu fa fi fr fr-CA ga gl gu ha he hi hr hu hy id ig is it ja jv ka kk km kn ko lb lo lt lv mg mk ml mn mr ms my nb ne nl nn or pa pl ps pt pt-BR ro ru sd si sk sl so sq sr su sv sw ta th tl tn tr uk ur uz vi wo xh yi yo zh-Hans zh-Hant zu".split(" ");

let namer: { lang: string; names: Intl.DisplayNames } | null = null;

export function langName(code: string): string {
  const lang = currentLang();
  if (namer?.lang !== lang) namer = { lang, names: new Intl.DisplayNames([lang, "en"], { type: "language", languageDisplay: "standard" }) };
  try {
    return namer.names.of(code) ?? code;
  } catch {
    return code;
  }
}

export function languageOptions(extra: readonly string[] = []): [string, string][] {
  const order = new Intl.Collator(currentLang());
  return [...new Set([...CODES, ...extra.filter(Boolean)])].map((c) => [c, langName(c)] as [string, string]).sort((a, b) => order.compare(a[1], b[1]));
}

export function languageSelect(value: string, first = ""): HTMLSelectElement {
  const s = select<string>([...(first ? [["", first] as [string, string]] : []), ...languageOptions([value])], value);
  return s;
}

const RTL = /^(ar|fa|he|ps|sd|ur|yi)(-|$)/;

export function direction(lang: string): "rtl" | "ltr" {
  return RTL.test(lang) ? "rtl" : "ltr";
}

export function segLabel(s: SegState): string {
  return { new: t("New"), draft: t("Draft"), translated: t("Translated"), reviewed: t("Reviewed"), approved: t("Approved") }[s];
}

export function targetLabel(s: TargetState): string {
  return { new: t("Not started"), translating: t("In translation"), review: t("In review"), approved: t("Approved") }[s];
}

export function originLabel(o: Origin, score: number): string {
  if (o === "machine") return t("Machine");
  if (o === "memory") return t("Memory {score}%", { score: percent(score) });
  if (o === "import") return t("Imported");
  if (o === "repeat") return t("Repeated");
  return "";
}

export function percent(score: number): number {
  return Math.floor(score * 100 + 1e-6);
}

export function doneOf(p: Progress): number {
  return p.translated + p.reviewed + p.approved;
}

export function share(p: Progress): number {
  return p.total ? Math.floor((doneOf(p) / p.total) * 100) : 0;
}

export function findingText(f: Finding): string {
  const args = f.values ?? [];
  const a = args[0] ?? "";
  const all = args.map((x) => x.replace(/^\+/, "")).join(", ");
  switch (f.rule) {
    case "empty":
      return t("There is no translation yet.");
    case "same-as-source":
      return t("The translation is the same as the source.");
    case "placeholder":
      return a ? t("Check the placeholder {tag}.", { tag: all }) : t("The placeholders do not match the source.");
    case "number":
      return a ? t("Check the number {number}.", { number: all }) : t("The numbers do not match the source.");
    case "term-missing":
      return a && args[1] ? t("“{source}” should be translated as “{target}”.", { source: a, target: args.slice(1).join(", ") }) : f.message;
    case "term-forbidden":
      return a ? t("“{term}” should not be used.", { term: a }) : f.message;
    case "double-space":
      return t("There are two spaces in a row.");
    case "end-punctuation":
      return t("The end punctuation differs from the source.");
    case "length":
      return t("The length differs a lot from the source.");
    case "inconsistent":
      return t("The same source text is also translated as: {text}", { text: args.join(" · ") });
    case "same-target":
      return t("This translation is also used for a different source text: {text}", { text: args.join(" · ") });
  }
  return f.message;
}

export function meter(): HTMLElement {
  const el = h("span", { class: "tr-meter", attrs: { role: "img" } });
  for (const s of [...SEG_STATES].reverse()) el.append(h("i", { attrs: { "data-seg": s } }));
  return el;
}

export function paintMeter(el: HTMLElement, p: Progress): void {
  for (const part of Array.from(el.children) as HTMLElement[]) {
    const n = String(p[part.dataset.seg as SegState]);
    if (part.style.flexGrow !== n) part.style.flexGrow = n;
  }
  const label = t("{done} of {total} segments translated", { done: doneOf(p), total: p.total });
  setAttr(el, "aria-label", label);
  setAttr(el, "title", label);
}
