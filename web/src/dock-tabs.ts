import { termuxAllow, termuxCheck, termuxRun, termuxState } from "./android";
import type { DockAppTab } from "./dock/adapter";
import { dockIcon } from "./dock/icons";
import type { Engine } from "./engine";
import { request } from "./engine/api";
import { plural, t } from "./engine/i18n";
import { h, setText } from "./ui/dom";
import { input } from "./ui/form";

interface Models { enabled: boolean; default: string; models: { ref: string; label: string; provider: string }[] }

export function providersTab(engine: Engine): DockAppTab {
  return {
    id: "providers",
    label: t("Providers"),
    icon: dockIcon("providers", 14),
    mount: (host) => {
      const now = h("p", { class: "muted", attrs: { "aria-live": "polite" }, text: t("Looking for the AI provider.") });
      const settings = h("button", { class: "btn btn--sm", attrs: { type: "button" }, text: t("Provider settings") });
      settings.addEventListener("click", () => void engine.commands.run("admin.open"));
      host.append(h("div", { class: "dock-own" }, h("p", { class: "muted", text: t("The AI tools in form.md ask the provider set up in Admin settings, AI: OpenCode, Anthropic, OpenAI, xAI, Google, OpenRouter, Ollama, LM Studio or your own.") }), now, h("div", { class: "dock-own__buttons" }, settings)));
      const load = (): void => {
        void request<Models>(fetch, "GET", "/api/ai/models").then(
          (m) => {
            const pick = m.models.find((c) => c.ref === m.default) ?? m.models[0];
            setText(now, !m.enabled || !pick ? t("No AI provider is set up yet.") : t("Answers come from {provider} ({model}).", { provider: pick.provider, model: pick.label }));
          },
          () => setText(now, t("No AI provider is set up yet.")),
        );
      };
      settings.hidden = engine.commands.get("admin.open")?.enabled?.() === false;
      load();
    },
  };
}

interface Admin { default_model: string; providers: { id: string; kind: string; base_url: string; models: { model: string; label: string }[] }[] }

const toBase = (typed: string): string => {
  let a = typed.trim().replace(/\/+$/, "");
  if (a && !/^https?:\/\//i.test(a)) a = `http://${a}`;
  return a && !/\/v1$/.test(a) ? `${a}/v1` : a;
};

const shown = (base: string): string => base.replace(/\/v1$/, "");

export function ollamaTab(): DockAppTab {
  return {
    id: "ollama-address",
    label: "Ollama",
    icon: dockIcon("ollama", 14),
    mount: (host) => {
      const address = input({ name: "ollama-address", type: "url", placeholder: "http://192.168.1.20:11434", autocomplete: "off", inputmode: "url" });
      address.id = "dock-ollama-address";
      const show = h("button", { class: "btn btn--sm", attrs: { type: "submit" }, text: t("Show its models") });
      const form = h("form", { class: "dock-own__address" }, h("label", { attrs: { for: address.id }, text: t("Server address") }), address, show);
      const say = h("p", { class: "muted", attrs: { "aria-live": "polite" }, text: t("Ollama on a computer on your network, or in Termux on this device, is reached by its address.") });
      const list = h("div", { class: "dock-own__list" });
      const rows = new Map<string, { row: HTMLElement; use: HTMLButtonElement }>();
      host.append(h("div", { class: "dock-own" }, form, say, list));
      let id = "";
      const paint = (a: Admin): number => {
        const p = a.providers.find((x) => x.id === id);
        const models = p?.models ?? [];
        const keep = new Set(models.map((m) => m.model));
        for (const [model, r] of rows) {
          if (!keep.has(model)) {
            r.row.remove();
            rows.delete(model);
          }
        }
        for (const m of models) {
          let r = rows.get(m.model);
          if (!r) {
            const use = h("button", { class: "btn btn--sm", attrs: { type: "button" } });
            use.addEventListener("click", () => void choose(m.model));
            r = { row: h("div", { class: "dock-own__agent" }, h("span", { class: "dock-own__name", text: m.label || m.model }), use), use };
            rows.set(m.model, r);
            list.append(r.row);
          }
          const on = a.default_model === `${id}:${m.model}`;
          setText(r.use, on ? t("In use") : t("Use"));
          r.use.disabled = on;
        }
        return models.length;
      };
      const fail = (e: unknown): void => setText(say, e instanceof Error ? e.message : String(e));
      const choose = async (model: string): Promise<void> => {
        try {
          await request(fetch, "PUT", `/api/admin/ai/providers/${encodeURIComponent(id)}/models`, { model, enabled: true });
          await request(fetch, "PUT", "/api/admin/ai", { enabled: true, default_model: `${id}:${model}` });
          paint(await request<Admin>(fetch, "GET", "/api/admin/ai"));
          setText(say, t("The AI tools in form.md now answer with {model}.", { model }));
        } catch (e) {
          fail(e);
        }
      };
      const check = async (): Promise<void> => {
        const base = toBase(address.value);
        if (!base) return;
        setText(say, t("Asking Ollama at {address}.", { address: shown(base) }));
        show.disabled = true;
        try {
          const before = await request<Admin>(fetch, "GET", "/api/admin/ai");
          const p = before.providers.find((x) => x.kind === "ollama");
          let answered = true;
          if (!p) {
            const made = await request<{ id: string; warning?: string }>(fetch, "POST", "/api/admin/ai/providers", { kind: "ollama", base_url: base }, 45000);
            id = made.id;
            answered = !made.warning;
          } else {
            id = p.id;
            if (p.base_url !== base) await request(fetch, "PATCH", `/api/admin/ai/providers/${encodeURIComponent(id)}`, { base_url: base });
            answered = await request(fetch, "POST", `/api/admin/ai/providers/${encodeURIComponent(id)}/refresh`, undefined, 45000).then(() => true, () => false);
          }
          const n = paint(await request<Admin>(fetch, "GET", "/api/admin/ai"));
          address.value = shown(base);
          setText(say, !answered ? t("Nothing answers at {address}. Start Ollama there, or change the address.", { address: shown(base) })
            : n ? plural(n, "Ollama at {address} has {count} model. Choose it for the AI tools.", "Ollama at {address} has {count} models. Choose the one the AI tools use.", { address: shown(base) })
              : t("Ollama at {address} has no models yet. Run ollama pull there, then show its models again.", { address: shown(base) }));
        } catch (e) {
          fail(e);
        } finally {
          show.disabled = false;
        }
      };
      form.addEventListener("submit", (e) => {
        e.preventDefault();
        void check();
      });
      void request<Admin>(fetch, "GET", "/api/admin/ai").then((a) => {
        const p = a.providers.find((x) => x.kind === "ollama");
        if (!p) return;
        id = p.id;
        address.value = shown(p.base_url);
        paint(a);
      }, fail);
    },
  };
}

const TERMUX_AGENTS: ReadonlyArray<{ bin: string; label: string }> = [
  { bin: "claude", label: "Claude Code" },
  { bin: "codex", label: "Codex" },
  { bin: "opencode", label: "OpenCode" },
  { bin: "grok", label: "Grok Build" },
];

export function termuxTab(): DockAppTab {
  return {
    id: "termux",
    label: t("Termux agents"),
    icon: dockIcon("termux", 14),
    mount: (host) => {
      const say = h("p", { class: "muted", attrs: { "aria-live": "polite" }, text: t("Looking for Termux.") });
      const allow = h("button", { class: "btn btn--sm", attrs: { type: "button" }, text: t("Allow") });
      const steps = h(
        "ol",
        { class: "dock-own__steps" },
        h("li", {}, h("span", { text: t("Allow form.md to run commands in Termux.") }), " ", allow),
        h("li", {}, h("span", { text: t("In Termux, run this line once, then check again:") }), " ", h("code", { text: "echo allow-external-apps=true >> ~/.termux/termux.properties && termux-reload-settings" })),
      );
      steps.hidden = true;
      const list = h("div", { class: "dock-own__list" });
      const rows = TERMUX_AGENTS.map((a) => {
        const start = h("button", { class: "btn btn--sm", attrs: { type: "button" }, text: t("Start") });
        const row = h("div", { class: "dock-own__agent" }, h("span", { class: "dock-own__name", text: a.label }), start);
        row.hidden = true;
        start.addEventListener("click", () => {
          void termuxRun(a.bin).then((ok) => {
            if (!ok) setText(say, t("{program} could not be started in Termux.", { program: a.label }));
          });
        });
        list.append(row);
        return { a, row };
      });
      const again = h("button", { class: "btn btn--sm", attrs: { type: "button" }, text: t("Check again") });
      host.append(h("div", { class: "dock-own" }, say, steps, list, h("div", { class: "dock-own__buttons" }, again)));
      const check = async (): Promise<void> => {
        const st = await termuxState();
        if (!st.installed) {
          steps.hidden = true;
          setText(say, t("Claude Code, Codex, OpenCode and Grok Build run on this device inside Termux. Install Termux from F-Droid or GitHub, then check again."));
          for (const { row } of rows) row.hidden = true;
          return;
        }
        allow.disabled = st.permission;
        if (!st.permission) {
          steps.hidden = false;
          setText(say, t("Termux is installed. Two steps let form.md start agents in it:"));
          return;
        }
        setText(say, t("Asking Termux which agents it has."));
        const got = await termuxCheck(TERMUX_AGENTS.map((a) => a.bin));
        if (!got.ok) {
          steps.hidden = false;
          setText(say, t("Termux did not answer. The second step below may be missing."));
          return;
        }
        steps.hidden = true;
        for (const { a, row } of rows) row.hidden = !got.found.includes(a.bin);
        setText(say, got.found.length ? t("Agents start in a new Termux session. Each one asks you to sign in the first time.") : t("Termux has none of Claude Code, Codex, OpenCode or Grok Build yet. Install one inside Termux, then check again."));
      };
      allow.addEventListener("click", () => void termuxAllow().then(() => check()));
      again.addEventListener("click", () => void check());
      void check();
    },
  };
}
