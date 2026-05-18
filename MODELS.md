# DeepSeek Direct Model Guide

This fork is optimized for a small alias surface exposed to Claude Code and a small real-model surface exposed to DeepSeek.

## Alias Mapping

Recommended mapping:

- `claude-opus-*` -> `deepseek-v4-pro`
- `claude-sonnet-*` -> `deepseek-v4-flash`
- `claude-haiku-*` -> `deepseek-v4-flash`

## Recommended Usage

Use `deepseek-v4-pro` when you want the highest quality route behind an `opus` alias.

Use `deepseek-v4-flash` for:

- default traffic
- fast traffic
- background traffic
- sonnet and haiku aliases

## Minimal Example

```json
{
  "models": {
    "sonnet": {
      "provider": "opencode-go",
      "model_id": "deepseek-v4-flash",
      "anthropic_base_url": "https://api.deepseek.com/anthropic/v1/messages",
      "api_key": "${DEEPSEEK_API_KEY}",
      "use_anthropic_endpoint": true
    },
    "opus": {
      "provider": "opencode-go",
      "model_id": "deepseek-v4-pro",
      "anthropic_base_url": "https://api.deepseek.com/anthropic/v1/messages",
      "api_key": "${DEEPSEEK_API_KEY}",
      "use_anthropic_endpoint": true
    }
  }
}
```

## Legacy Naming Note

The config schema still contains legacy keys such as:

- `provider: "opencode-go"`
- `opencode_go`

In this fork those keys are retained for schema compatibility only. The real upstream used by direct-routing entries is the configured `anthropic_base_url`.
