# oc-go-cc-deepseek-direct

[中文说明](./README.zh-CN.md)

`oc-go-cc-deepseek-direct` is a **side branch / derivative fork** of `oc-go-cc`, kept for one narrow use case rather than as a polished general-purpose release.

It exists because directly pointing Claude Code at DeepSeek's Anthropic-compatible endpoint usually causes Claude Code to see a third-party endpoint plus non-Claude model names, which can disable some Claude-facing internal features. This branch works around that by preserving Claude-looking model identity at the front edge while routing to real DeepSeek model IDs upstream.

This branch was also put together in a fairly **vibey / pragmatic** way for a specific workflow. It is useful, but it should be treated as an experimental branch, not as a rigorously productized implementation.

`oc-go-cc-deepseek-direct` is a Claude Code proxy fork for one narrow use case:

- Claude Code continues talking to an Anthropic-compatible `/v1/messages` API
- the proxy accepts Claude-facing aliases such as `claude-opus-*` and `claude-sonnet-*`
- before forwarding upstream, the proxy rewrites that alias to a real DeepSeek model ID
- the upstream target is DeepSeek's Anthropic-compatible endpoint

This lets Claude Code keep its Claude-shaped front-end contract while the actual request is served by DeepSeek.

## Status and Scope

This repository should be read as:

- a branch for a specific Claude Code + DeepSeek workflow
- a compatibility hack to preserve Claude-facing behavior
- an experimental implementation that may still contain rough edges

It is **not** a claim that DeepSeek becomes Claude in any real backend sense. The point is only to keep Claude Code's front-end model identity and feature gating in a Claude-shaped state for workflows that depend on that.

Some users may care about features such as internal UI affordances, model-specific gating, or review-related entry points that are more likely to appear when Claude Code still sees `claude-opus-*` / `claude-sonnet-*` instead of `deepseek-v4-*`.

## What This Fork Is

This fork is intended for **direct DeepSeek routing**, not OpenCode Go routing.

Typical alias mapping:

- `claude-opus-*` -> `deepseek-v4-pro`
- `claude-sonnet-*` -> `deepseek-v4-flash`
- `claude-haiku-*` -> `deepseek-v4-flash`

The key custom behavior in this fork is:

- per-model `anthropic_base_url`
- per-model `api_key`
- per-model `use_anthropic_endpoint`
- raw Anthropic passthrough with model replacement before upstream send

## Warning

This branch may have issues.

Reasons:

- it was assembled quickly for a practical workflow
- the behavior depends on Claude Code frontend assumptions that may change
- the implementation has not been hardened like a production proxy
- compatibility with future Claude Code or DeepSeek API changes is not guaranteed

If you use it, assume you may need to read the code, patch behavior, or re-test after upstream changes.

## Requirements

- Go 1.21+ if building from source
- a DeepSeek API key exported as `DEEPSEEK_API_KEY`

## Quick Start

### 1. Build the binary

```bash
make build
```

### 2. Copy the example config

```bash
cp config.example.deepseek-direct.json ~/.config/oc-go-cc/config.json
```

### 3. Export your DeepSeek API key

```bash
export DEEPSEEK_API_KEY="your-deepseek-key"
```

### 4. Start the proxy

```bash
./bin/oc-go-cc serve --config ~/.config/oc-go-cc/config.json
```

### 5. Point Claude Code at the proxy

```bash
export ANTHROPIC_BASE_URL=http://127.0.0.1:4002
export ANTHROPIC_AUTH_TOKEN=unused
```

## Example Config

The repository includes a publishable sample at `config.example.deepseek-direct.json`.

Important note:

- the config schema still uses legacy keys such as `provider: "opencode-go"` and `opencode_go`
- in this fork, those names are **schema compatibility artifacts**
- they do **not** mean requests are sent to OpenCode Go when `use_anthropic_endpoint` is enabled

For this direct-routing fork, the effective upstream is the per-model `anthropic_base_url`, for example:

```json
{
  "model_id": "deepseek-v4-flash",
  "anthropic_base_url": "https://api.deepseek.com/anthropic/v1/messages",
  "api_key": "${DEEPSEEK_API_KEY}",
  "use_anthropic_endpoint": true
}
```

## macOS Launchd Examples

This repository ships **examples**, not machine-specific startup files:

- `run-oc-go-cc.example.sh`
- `start-oc-go-cc.example.command`
- `oc-go-cc-deepseek-direct.example.plist`

Before using them:

1. copy each file to your own local name
2. replace placeholder paths, labels, and log locations
3. keep secrets in environment variables, not in tracked files

## Privacy and Publishing Notes

This publishable copy intentionally avoids:

- personal absolute paths
- local usernames
- machine-specific launchd labels
- host-specific log paths
- committed API keys or bearer tokens

Recommended practice before publishing your own derivative:

- do not commit real `config.json` files
- do not commit logs generated with request logging enabled
- do not hard-code home directories such as `/Users/<name>/...`
- keep API keys only in environment variables or secret stores

## Repository Layout

- `cmd/oc-go-cc/` - CLI entry point
- `internal/client/` - upstream request handling
- `internal/handlers/` - `/v1/messages` handling
- `internal/transformer/` - Anthropic request/response transformation
- `internal/router/` - route selection and fallback chain logic
- `config.example.deepseek-direct.json` - publishable DeepSeek-direct example config
- `configs/config.example.json` - minimal generic sample config

## Notes for Maintainers

If you publish this fork, keep the docs aligned with its actual purpose:

- DeepSeek direct, not OpenCode Go
- Anthropic-compatible upstream, not OpenAI chat completions as the primary path
- example startup files only, never personal workstation artifacts

## Legal / Project Status Notice

This repository is an unofficial, experimental derivative of `oc-go-cc` created for a specific compatibility workflow. It is not affiliated with, endorsed by, or supported by Anthropic, Claude Code, DeepSeek, or the upstream `oc-go-cc` project.

`Claude`, `Anthropic`, `DeepSeek`, and other product names are trademarks or property of their respective owners. They are referenced here only to describe interoperability and compatibility behavior.

This project may stop working at any time as upstream products, APIs, frontend behavior, or service policies change. It is provided on an "as is" basis, without warranty or guarantee of compatibility, compliance, or fitness for any particular purpose.

Users are responsible for ensuring that their own use complies with the relevant product terms, policies, and applicable law.
