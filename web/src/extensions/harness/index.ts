import type { Engine } from "../../engine";
import { request } from "../../engine/api";
import { t } from "../../engine/i18n";
import type { Unsubscribe } from "../../engine/state";
import type { AgentDock } from "../../dock-adapter";
import { toast } from "../../ui/toast";
import type { Extension } from "../registry";

const GROUP = () => t("Agents");
const PROGRAMS = [["claude", "Claude Code"], ["codex", "Codex"], ["opencode", "OpenCode"], ["grok", "Grok Build"], ["cursor", "Cursor"], ["antigravity", "Antigravity"], ["ollama", "Ollama"]] as const;
let teardown: Unsubscribe[] = [];

function setup(engine: Engine): void {
  const { commands, keymap, state } = engine;
  let job: Promise<AgentDock> | null = null;
  const dock = () => {
    job ??= import("../../dock-adapter").then((m) => m.mountDock(engine));
    job.catch(() => (job = null));
    return job;
  };
  const fail = (e: unknown) => engine.reportError(e);

  let timer: ReturnType<typeof setTimeout> | undefined;
  const mirror = () => {
    clearTimeout(timer);
    timer = setTimeout(() => {
      if (!state.get("me")) return;
      void request(fetch, "PUT", "/api/commands/catalogue", { commands: commands.catalogue() }).catch(() => undefined);
    }, 400);
  };
  commands.onChange = mirror;
  if (document.documentElement.getAttribute("data-ft-dock") === "open") void dock().catch(() => undefined);

  teardown = [
    commands.register({
      id: "dock.toggle",
      label: () => t("Show or hide the terminal"),
      group: GROUP,
      description: "Shows or hides the panel with terminals, Claude Code and the Claude Code chat, at the bottom or the right of the window.",
      mutates: false,
      run: () => void dock().then((d) => d.toggle(), fail),
    }),
    commands.register({
      id: "dock.tour",
      label: () => t("Show agent dock tour again"),
      group: GROUP,
      description: "Closes Settings, opens the terminal panel and starts its short tour from the first step.",
      mutates: false,
      run: () => {
        state.set("overlay", null);
        void dock().then((d) => d.tour(), fail);
      },
    }),
    commands.register({
      id: "dock.newTerminal",
      label: () => t("New terminal"),
      group: GROUP,
      description: "Opens a new shell tab in the bottom panel, on the computer form.md runs on.",
      mutates: true,
      run: () => dock().then((d) => d.newTerminal()),
    }),
    commands.register({
      id: "agent.claude",
      label: () => t("Claude Code in a terminal"),
      group: GROUP,
      description: "Opens Claude Code in a terminal tab, already connected to this form.md through its MCP tools.",
      when: "Use when the person wants the full Claude Code terminal experience inside form.md.",
      mutates: true,
      run: () => dock().then((d) => d.claude()),
    }),
    commands.register({
      id: "agent.chat",
      label: () => t("Chat with Claude Code"),
      group: GROUP,
      description: "Opens the Claude Code chat tab: Claude Code answers through form.md's tools, with each tool call shown as it runs.",
      mutates: true,
      run: () => dock().then((d) => d.chat()),
    }),
    commands.register({
      id: "agent.adopt",
      label: () => t("From Claude Code"),
      group: GROUP,
      description: "Brings a conversation from a Claude Code terminal tab into the Chat tab, chosen from a menu.",
      mutates: true,
      run: () => dock().then((d) => d.adopt()),
    }),
    commands.register({
      id: "formslot.status",
      label: () => t("FormSlot status"),
      group: GROUP,
      description: "Shows whether FormSlot, the codebase memory for agents that Android builds carry as its own program, is in this build, and how many tools it offers.",
      mutates: false,
      run: () =>
        void request<{ available: boolean; said?: string; tools: unknown[] }>(fetch, "GET", "/api/formslot").then(
          (s) => toast({ id: "formslot", message: s.available ? t("FormSlot is running with {n} tools.", { n: String(s.tools.length) }) : (s.said ?? t("FormSlot is not in this build.")) }),
          fail,
        ),
    }),
    ...PROGRAMS.map(([kind, name]) =>
      commands.register({
        id: `dock.install.${kind}`,
        label: () => t("Install {program}", { program: name }),
        group: GROUP,
        description: `Runs the maker's install command for ${name} in a new terminal tab on the computer form.md runs on, with the command shown in the tab, and opens ${name} there when it is done.`,
        mutates: true,
        run: () => dock().then((d) => d.install(kind)),
      }),
    ),
    keymap.register({ id: "dock.toggle", command: "dock.toggle", chords: ["mod+j"], scope: "global", whileTyping: true }),
    keymap.register({ id: "agent.claude", command: "agent.claude", chords: ["mod+alt+j"], scope: "global", whileTyping: true }),
    keymap.register({ id: "agent.chat", command: "agent.chat", chords: ["mod+alt+k"], scope: "global", whileTyping: true }),
    state.watch("me", (me) => {
      if (me) mirror();
    }),
  ];
}

const harness: Extension = {
  id: "harness",
  setup,
  dispose() {
    for (const fn of teardown) fn();
    teardown = [];
  },
};

export default harness;
