# sapien-cli

Rate-limit-aware AI coding CLI multiplexer — **Phase 1** ships headless mode (`sapien "your prompt"`), session persistence, provider rotation on rate limits, `status`, and `providers list`.

## Install (from source)

```bash
go install github.com/logicalsapien/sapien-cli/cmd/sapien@latest
```

Override config path with `SAPIEN_CONFIG`, logging with `SAPIEN_LOG_LEVEL` (`debug`, `info`, `warn`, `error`). Data defaults to `~/.sapien/` or `$XDG_DATA_HOME/sapien`.

## Usage

```bash
sapien "summarize the git history"
sapien status
sapien providers list
sapien version
```

Use `--provider codex` or `SAPIEN_PROVIDER` to pick the starting provider.

On first run, `~/.sapien/config.yaml` is created with defaults for Claude Code, Codex, and Cursor Agent (headless flags `--print` / `--message` as in the PRD).

## Release snapshot

Requires [GoReleaser](https://goreleaser.com/):

```bash
make snapshot
```
