---
name: formmd-providers
description: "The instance's AI providers in form.md: the ready-made presets, your own OpenAI-compatible provider, OpenCode's endpoint choice per model, where keys live, and the family providers setting the server writes. Use when changing internal/ai or Admin settings, AI."
---

# Providers

## Kinds

| Kind | Name | Address |
| --- | --- | --- |
| `opencode-zen` | OpenCode | `https://opencode.ai/inference/openai/v1` (models from `https://opencode.ai/inference/v1/models`) |
| `opencode-go` | OpenCode Go | `https://opencode.ai/zen/go/v1` |
| `anthropic` | Anthropic | `https://api.anthropic.com` (Messages) |
| `openai` | OpenAI | `https://api.openai.com/v1` |
| `xai` | xAI | `https://api.x.ai/v1` |
| `gemini` | Google | `https://generativelanguage.googleapis.com/v1beta/openai` |
| `openrouter` | OpenRouter | `https://openrouter.ai/api/v1` |
| `ollama` | Ollama | `http://127.0.0.1:11434/v1`, any address |
| `lmstudio` | LM Studio | `http://127.0.0.1:1234/v1`, any address |
| `compatible` | Your own | any address, OpenAI-compatible |

## OpenCode

`zen` in `internal/ai/providers.go` picks the endpoint per model: `gpt-` models go to Responses (`responses.go`), models whose list entry says Anthropic go to Messages at `https://opencode.ai/inference/anthropic`, the rest to chat completions. A provider stored with the older `https://opencode.ai/zen/v1` keeps working, with its own `/models` and `/v1/messages`.

## Storage

Providers are rows of `ai_providers` with their models in `ai_models`; keys are sealed with the instance's secrets box. The settings key `providers` holds the family's shape (`active`, and a `list` of presets and custom entries with `base_url`, `model` and `key_ref`), written by `Service.Sync` at start and after every change. Never put a key in it.
