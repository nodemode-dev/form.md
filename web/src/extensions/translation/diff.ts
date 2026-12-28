import { h } from "../../ui/dom";

function words(text: string): string[] {
  const seg = new Intl.Segmenter(undefined, { granularity: "word" });
  return Array.from(seg.segment(text), (x) => x.segment);
}

export function diffNodes(before: string, after: string): Node[] {
  const a = words(before);
  const b = words(after);
  if (a.length * b.length > 250000) return [h("del", { text: before }), h("ins", { text: after })];
  const w = b.length + 1;
  const len = new Uint32Array((a.length + 1) * w);
  for (let i = a.length - 1; i >= 0; i--)
    for (let j = b.length - 1; j >= 0; j--) len[i * w + j] = a[i] === b[j] ? (len[(i + 1) * w + j + 1] as number) + 1 : Math.max(len[(i + 1) * w + j] as number, len[i * w + j + 1] as number);
  const out: { kind: "same" | "del" | "ins"; text: string }[] = [];
  const add = (kind: "same" | "del" | "ins", text: string) => {
    const last = out.at(-1);
    if (last?.kind === kind) last.text += text;
    else out.push({ kind, text });
  };
  let i = 0;
  let j = 0;
  while (i < a.length || j < b.length) {
    if (i < a.length && j < b.length && a[i] === b[j]) {
      add("same", a[i] as string);
      i++;
      j++;
    } else if (i < a.length && (j >= b.length || (len[(i + 1) * w + j] as number) >= (len[i * w + j + 1] as number))) add("del", a[i++] as string);
    else add("ins", b[j++] as string);
  }
  return out.map((x) => (x.kind === "same" ? document.createTextNode(x.text) : h(x.kind, { text: x.text })));
}
