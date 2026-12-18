import type { Engine } from "../engine";
import { ApiError } from "../engine/api";
import { plural, t } from "../engine/i18n";
import { confirmDialog, simpleDialog } from "./dialog";
import { h, isCustomColour, paintTint } from "./dom";
import { actions, button, field, input } from "./form";
import { TINTS } from "./glyphs";
import { type MenuEntry, openMenu } from "./menu";
import { toast } from "./toast";

const title = (c: string) => t(c.charAt(0).toUpperCase() + c.slice(1));

function shownHex(el: HTMLElement): string {
  const c = document.createElement("canvas").getContext("2d");
  const v = getComputedStyle(el).getPropertyValue("--tint").trim();
  if (!c || !v) return "#a78bfa";
  c.fillStyle = "#000000";
  c.fillStyle = v;
  return isCustomColour(c.fillStyle) ? c.fillStyle : "#a78bfa";
}

export function customTagColour(engine: Engine, anchor: HTMLElement, workspaceId: string, tag: string): void {
  const was = engine.pages.tagColor(workspaceId, tag);
  const start = isCustomColour(was) ? was : shownHex(anchor);
  let settled = false;
  void import("./colour/picker").then(({ openColourPicker }) =>
    openColourPicker(anchor, start, {
      label: `#${tag}`,
      onInput: (v) => engine.pages.previewTagColor(workspaceId, tag, v),
      onChange: (v) => {
        settled = true;
        void engine.pages.setTagColor(workspaceId, tag, v, was).catch(engine.reportError);
      },
      onCancel: () => {
        if (settled) void engine.pages.setTagColor(workspaceId, tag, was, was).catch(engine.reportError);
        else engine.pages.previewTagColor(workspaceId, tag, was);
        settled = true;
      },
      onClose: () => {
        if (!settled) engine.pages.previewTagColor(workspaceId, tag, was);
      },
    }),
  );
}

export function tagColourEntries(engine: Engine, anchor: () => HTMLElement, workspaceId: string, tag: string): MenuEntry[] {
  const now = engine.pages.tagColor(workspaceId, tag);
  const set = (c: string) => () => void engine.pages.setTagColor(workspaceId, tag, c).catch(engine.reportError);
  const entries: MenuEntry[] = [{ kind: "heading", label: t("Colour") }, { label: t("Automatic"), checked: !now, run: set("") }];
  for (const c of TINTS) entries.push({ label: title(c), lead: h("span", { class: "tag-dot", attrs: { "data-color": c } }), checked: now === c, run: set(c) });
  const dot = h("span", { class: "tag-dot" });
  paintTint(dot, isCustomColour(now) ? now : "any");
  entries.push({ label: t("Custom"), lead: dot, checked: isCustomColour(now), run: () => customTagColour(engine, anchor(), workspaceId, tag) });
  return entries;
}

export interface TagMenuOptions {
  writable: boolean;
  sidebar?: boolean;
  remove?: () => void;
}

export function openTagMenu(engine: Engine, chip: HTMLElement, workspaceId: string, tag: string, o: TagMenuOptions): void {
  const box = chip.parentElement;
  const key = CSS.escape(tag.toLowerCase());
  const live = () => (chip.isConnected ? chip : box?.querySelector<HTMLElement>(`.tag-chip[data-key="${key}"]`)) ?? chip;
  const on = !!o.sidebar && engine.state.get("tagFilter").toLowerCase() === tag.toLowerCase();
  const entries: MenuEntry[] = [{ label: on ? t("Clear filter") : t("Show pages tagged #{tag}", { tag }), icon: "filter", run: () => engine.state.set("tagFilter", on ? "" : tag) }];
  if (o.writable) {
    entries.push(...tagColourEntries(engine, live, workspaceId, tag), { kind: "separator" });
    entries.push({ label: t("Rename tag"), icon: "pencil", run: () => void askRenameTag(engine, workspaceId, tag) });
    if (o.remove) entries.push({ label: t("Remove tag"), icon: "close", danger: true, run: o.remove });
  }
  openMenu(chip, entries, { side: "bottom", align: "start", label: `#${tag}` });
}

export async function renameTag(engine: Engine, workspaceId: string, from: string, to: string, merge: boolean): Promise<{ tag: string; pages: number; skipped: number }> {
  const { api, pages } = engine;
  const c = pages.tagColor(workspaceId, from);
  const keep = !c || !!pages.tagColor(workspaceId, to);
  if (!keep) pages.previewTagColor(workspaceId, to, c);
  try {
    const r = await api.workspaces.renameTag(workspaceId, from, to, merge);
    const k = from.toLowerCase();
    for (const id of r.ids) {
      const p = pages.get(id);
      if (!p) continue;
      const tags = new Map<string, string>();
      for (const x of p.tags) {
        const name = x.toLowerCase() === k ? r.tag : x;
        if (!tags.has(name.toLowerCase())) tags.set(name.toLowerCase(), name);
      }
      pages.upsert({ ...p, tags: [...tags.values()] });
    }
    if (!r.skipped && k !== r.tag.toLowerCase()) pages.previewTagColor(workspaceId, from, "");
    if (r.color) pages.previewTagColor(workspaceId, r.tag, r.color);
    return r;
  } catch (e) {
    if (!keep) pages.previewTagColor(workspaceId, to, "");
    throw e;
  }
}

export async function askRenameTag(engine: Engine, workspaceId: string, tag: string): Promise<void> {
  const cleanTag = (raw: string) => engine.pages.cleanTag(raw);
  const name = await new Promise<string>((resolve) => {
    let out = "";
    simpleDialog(
      t("Rename tag"),
      (body, close) => {
        const typed = input({ value: tag, autocomplete: "off" });
        typed.setAttribute("data-tag-rename", "");
        const hint = h("span", { class: "field__hint" });
        const go = button(t("Rename"), "primary", undefined, "submit");
        const cancel = button(t("Cancel"), "ghost");
        cancel.addEventListener("click", close);
        const check = () => {
          const v = cleanTag(typed.value);
          go.disabled = !v || v === tag;
          hint.textContent = !v ? t("A tag needs a name.") : v !== typed.value.trim() ? `#${v}` : "";
        };
        typed.addEventListener("input", check);
        const form = h("form", { class: "form-grid", attrs: { novalidate: "" } }, field(t("New name"), typed), hint, actions(cancel, go));
        form.addEventListener("submit", (e) => {
          e.preventDefault();
          if (go.disabled) return;
          out = cleanTag(typed.value);
          close();
        });
        body.append(form);
        check();
        requestAnimationFrame(() => typed.select());
        return typed;
      },
      () => resolve(out),
    );
  });
  if (!name || name === tag) return;
  const exists = name.toLowerCase() !== tag.toLowerCase() && engine.pages.tagCounts(workspaceId).some((c) => c.tag.toLowerCase() === name.toLowerCase());
  const merge = async (into: string) =>
    confirmDialog({
      title: t("Merge #{from} into #{to}?", { from: tag, to: into }),
      body: t("#{to} already exists. Every page tagged #{from} will be tagged #{to} instead, and #{from} goes away.", { from: tag, to: into }),
      confirm: t("Merge"),
    });
  if (exists && !(await merge(name))) return;
  const run = async (allow: boolean): Promise<void> => {
    try {
      const r = await renameTag(engine, workspaceId, tag, name, allow);
      if (engine.state.get("tagFilter").toLowerCase() === tag.toLowerCase()) engine.state.set("tagFilter", r.tag);
      if (r.skipped) toast({ tone: "warning", message: plural(r.skipped, "{count} page you cannot edit keeps #{tag}.", "{count} pages you cannot edit keep #{tag}.", { tag }) });
    } catch (e) {
      if (!allow && e instanceof ApiError && e.code === "tag_exists" && (await merge(String(e.data.tag ?? name)))) return run(true);
      if (!(e instanceof ApiError && e.code === "tag_exists")) engine.reportError(e);
    }
  };
  await run(exists);
}

export function registerTagCommands(engine: Engine): void {
  const { commands, pages, state } = engine;
  const group = () => t("Pages");
  const enabled = () => engine.canWrite(state.get("workspaceId"));
  commands.register({
    id: "tags.rename",
    label: () => t("Rename tag"),
    group,
    description: "Renames a tag on every page and database row of the open workspace that carries it, keeping its colour. Without to, asks the user for the new name. Merging into a tag that already exists needs merge: true.",
    mutates: true,
    hidden: () => true,
    params: {
      tag: { type: "string", required: true, description: "The tag to rename, with or without #" },
      to: { type: "string", description: "The new name" },
      merge: { type: "boolean", description: "Merge into an existing tag of that name" },
    },
    enabled,
    run: (params = {}) => {
      const ws = state.get("workspaceId");
      const tag = pages.cleanTag(String(params.tag ?? ""));
      if (!tag) throw new Error("tags.rename: tag is required");
      if (typeof params.to !== "string") return askRenameTag(engine, ws, tag);
      return renameTag(engine, ws, tag, pages.cleanTag(params.to), params.merge === true);
    },
  });
  commands.register({
    id: "tags.color",
    label: () => t("Tag colour"),
    group,
    description: "Sets the colour of a tag in the open workspace: violet, blue, cyan, teal, green, lime, amber, orange, rose, pink, a #rrggbb colour, or an empty string for the automatic colour.",
    mutates: true,
    hidden: () => true,
    params: {
      tag: { type: "string", required: true, description: "The tag, with or without #" },
      color: { type: "string", required: true, description: "Palette name, #rrggbb, or empty" },
    },
    enabled,
    run: (params = {}) => pages.setTagColor(state.get("workspaceId"), pages.cleanTag(String(params.tag ?? "")), String(params.color ?? "").toLowerCase()),
  });
}
