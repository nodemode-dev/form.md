# Manual: Agents and AI

form.md is built for people and AI agents working on the same pages. There are four ways in: AI in the editor, the agent pane beside a page, the terminal panel with Claude Code and other agent programs, and outside agents that connect over MCP or the REST API with a token. Whatever an agent writes merges with what people type.

## AI in the editor

AI works once an instance admin has added a provider (Admin settings, AI) and the workspace allows it (Workspace settings, AI features in this workspace). Otherwise it says "AI is turned off here. An admin can turn it on."

- **Ask AI** (Mod+J, or the button in the selection toolbar): with text selected, **Ask AI to edit or explain the selection**: **Improve writing**, **Fix spelling and grammar**, **Make shorter**, **Make longer**, **Professional tone**, **Casual tone**, **Explain this**, **Find action items**, or type your own. With nothing selected, **Ask AI to write anything** or **Continue writing**. Then **Replace selection**, **Insert below**, **Regenerate** or **Discard**.
- **AI block** (from the slash menu): **Describe what this block should write**, then **Generate**.
- **AI answer** in search answers from the workspace's pages, with sources ([[Manual-Workspace]]).

## The agent pane

**Show or hide the agent** (Shift+Mod+J) opens a chat beside the page. **Ask or tell the agent anything**: it reads the pages you let it see (click a page to let the agent see it) and can change them. **New chat**, **Recent chats**, and **Remember things I tell it** for memory across chats. **Agent settings** chooses the model.

## The terminal panel

**Show or hide the terminal** (Mod+J, Window menu) opens the family terminal panel at the bottom or the right. It is for the owner of a form.md on this computer (the desktop app, or `./form-md`); on a server it is off unless the admin turned it on.

- **Tabs:** a shell, **Claude Code**, Codex, OpenCode, Grok Build, Cursor, Antigravity and Ollama. Programs that are not installed are listed under **Not found** with their install line and an **Install** button.
- **Claude Code in a terminal** (Mod+Alt+J) and **Chat with Claude Code** (Mod+Alt+K). Each agent tab is connected to this form.md's tools with a token of its own, which ends when the tab closes.
- **Providers** tab: which AI provider and model form.md is using.
- On Windows the tabs run in the Windows pseudo console (Windows 10 version 1809 or newer).

[[Terminal-and-Claude-Code]] has the details.

## Providers

Admin settings, **AI**: **Add a provider**: Anthropic, OpenAI, Google, OpenCode, OpenCode Go, xAI, OpenRouter, Ollama, LM Studio, or your own OpenAI-compatible provider with its **Base URL** and **API key**. **Fetch the model list**, **Add a model by id**, choose the **Default model**, and set **Requests per person per hour**. Keys stay in the instance's encrypted store. Not yet tried against live provider keys.

## Outside agents

Claude Code, Codex, Cursor and other agents started outside form.md connect to its MCP endpoint (`/mcp` on the server) or the REST API with a personal API token (Account settings, API tokens).

1. Account settings, **API tokens**, **New token** (Read only, or Read and write), copy it once.
2. Export it as `FORMMD_MCP_TOKEN` in the shell where you start the agent.
3. `./form-md agents install` registers form.md with Claude Code; for Codex, Cursor and Antigravity copy the configs from `examples/agents/`.

Workspace settings, **What agents may do here**, limits agents in each workspace. Agents can also run the window's own commands. See [[API-and-agents]], [[Context-and-knowledge]] and [[Agents-and-MCP]].

## Related

[[User-Manual]] · [[Terminal-and-Claude-Code]] · [[API-and-agents]]
