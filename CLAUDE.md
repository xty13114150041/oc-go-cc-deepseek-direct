# CLAUDE.md

This repository is a DeepSeek-direct proxy fork for Claude Code.

## Commands

```bash
make build
make run
make test
make clean
make install
make dist
```

## Architecture

- Claude Code sends Anthropic-format requests to `/v1/messages`
- the proxy preserves Claude-facing aliases at the edge
- for configured direct routes, the proxy rewrites the request model to a real DeepSeek model ID
- the proxy forwards that request to the configured Anthropic-compatible DeepSeek endpoint

## Configuration Notes

- sample public config: `config.example.deepseek-direct.json`
- generic config sample: `configs/config.example.json`
- direct routing relies on `use_anthropic_endpoint: true`
- secrets should come from environment variables such as `DEEPSEEK_API_KEY`

## Privacy Notes

- do not commit machine-specific launchd files
- do not commit real config files containing local paths
- do not commit logs or request traces from real usage
