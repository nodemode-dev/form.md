import { termuxAllow, termuxCheck, termuxRun, termuxState } from "./android";
import type { DockAppTab } from "./dock/adapter";
import { dockIcon } from "./dock/icons";
import type { Engine } from "./engine";
import { request } from "./engine/api";
import { t } from "./engine/i18n";
import { h, setText } from "./ui/dom";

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
        const st = termuxState();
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
