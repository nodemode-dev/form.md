# Changelog

form.md's releases from 0.68.0 on. Earlier releases are listed on the wiki's Releases page (`.docs/wiki/Releases.md`) and described in their release commits and the HASHOUT logs.

## 0.68.0

form.md comes to Android and joins the Form family's shared setup: more AI providers, a fuller terminal panel, and its own titlebar with the menus on Windows and Linux.

### New

- Android: form.md runs on Android 14 and newer (tablets, Samsung DeX, Chromebooks and phones) with the same server and window as the desktop app. Your workspace stays on the device.
- Android: a wide window with a mouse gets the desktop layout, a tablet touch-sized controls and a phone one column; the menu row (File, Edit, View, Extensions, Window, Help) shows on all of them and scrolls sideways when narrow.
- Android: Markdown, text, HTML, CSV, OPML, ENEX, JSON, ZIP, PDF, Word and Excel files open in form.md from other apps and from Share, straight into Import, up to 20 files and 100 MB at a time. Downloads go through Android's save sheet.
- Android: your workspace is encrypted on the device with a key that the Android Keystore protects. If that key cannot be unlocked, form.md does not start and says why; it never replaces the key.
- Android: the terminal panel opens with Providers and Termux agents. Claude Code, Codex, OpenCode and Grok Build start in Termux when Termux has them; otherwise the tab explains the two setup steps.
- Android: an Ollama tab takes the address of an Ollama server on your network or in Termux, lists its models and sets the one the AI tools use.
- Android: FormSlot, the family's codebase memory for agents, ships inside the app as its own program. FormSlot status in the Window menu says whether this build has it.
- Android: other Form apps signed with the same key (FormMCP, FormPortal, form.ext) can find form.md's server on the device.
- AI providers: Admin settings, AI offers OpenCode, OpenCode Go, xAI, OpenRouter, Ollama and LM Studio beside Anthropic, OpenAI, Google and your own OpenAI-compatible provider. OpenCode's GPT models use the Responses API and its Anthropic models the Messages API, chosen per model.
- Terminal panel: OpenCode, Grok Build and Ollama join Claude Code, Codex, Cursor and Antigravity. Programs that are not on the computer are listed under Not found with their install line and an Install button. A Providers tab shows the AI provider and model in use.
- Window: on Windows and Linux form.md draws its own titlebar with its menus, the title, and minimise, maximise and close, and the window resizes from every edge. On Linux, Preferences, Desktop app, Use the desktop's titlebar brings the desktop's frame back with the menus in a row under it.

### Changed

- Grok is called Grok Build everywhere.
- Cursor is also found as `cursor`, and Antigravity as `antigravity`. `form-md where` knows all seven programs.
- form.md reads FormPortal's chosen apps folder and install records the way FormPortal does, and the family list says where FormPortal installed each sibling app.
- The instance keeps the family's `providers` setting, written from its providers; keys stay in its encrypted store.
- The new menus, window buttons, settings and terminal panel tabs are translated into all 26 languages.
- macOS: unchanged; the menus stay in the menu bar at the top of the screen.
