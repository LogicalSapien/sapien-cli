# sapien-cli

Rate-limit-aware AI coding CLI multiplexer: **headless** prompts (`sapien "your prompt"`), **interactive** PTY passthrough (`sapien` with a TTY), live **`sapien ui`** dashboard (Bubble Tea), session **`list` / `show` / `export` / `delete`**, provider rotation on rate limits, `status`, and `providers list`.

`go install` embeds module version via `runtime/debug` when release ldflags are not used (still shows `dev` when built outside a module).

## Install (from source)

```bash
go install github.com/logicalsapien/sapien-cli/cmd/sapien@latest
```

`@latest` tracks the newest **release tag** on the module proxy; commits on `main` may not show up until a tag is published. To install **from a local clone** (includes unreleased fixes):

```bash
cd /path/to/sapien-cli && go install ./cmd/sapien
hash -r   # zsh; or use `rehash`, or open a new terminal
```

Confirm with **`which sapien`** (expect **`$(go env GOPATH)/bin/sapien`**) and **`sapien --help`** listing **`state`** — otherwise an older `sapien` earlier on your `PATH` is still being executed.

Override config path with `SAPIEN_CONFIG`, logging with `SAPIEN_LOG_LEVEL` (`debug`, `info`, `warn`, `error`). **Interactive** `sapien` (no prompt) defaults to **error-only** logging on stderr unless you set `SAPIEN_LOG_LEVEL` — keeps nested TUIs readable. Data defaults to `~/.sapien/` or `$XDG_DATA_HOME/sapien`.

## Usage

```bash
sapien "summarize the git history"          # headless
sapien                                       # interactive PTY (TTY required)
sapien status
sapien ui                                    # live cooldown dashboard
sapien session list
sapien session show <id>
sapien session export <id>
sapien providers list
sapien state reset                           # clear rate-limit cooldown state (~/.sapien/state.json)
sapien version
```

Use `--session <id>` or `SAPIEN_SESSION_DIR` as needed.

**In-session CLI switch (interactive only):** you’ll see a one-line hint when the menu is available. Press **Ctrl+Backslash** (not **Ctrl+/** — different keys). Set `SAPIEN_SWITCH_HOTKEY=ctrl+b` if your terminal steals Ctrl+Backslash; `SAPIEN_SWITCH_HOTKEY=none` disables the hook.

**Providers:** plain `sapien` / `sapien "prompt"` uses `default_provider` from config as the **rotation anchor** and **still skips** providers marked **cooldown** in `~/.sapien/state.json`. **`--provider NAME`** picks who goes first and **bypasses cooldown for that name only** (so you can force Claude/Codex after a false cooldown). **`SAPIEN_PROVIDER`** changes order **without** bypassing cooldown.

**PTY vs headless:** plain **`sapien`** (no prompt) only runs agents configured with **`mode: pty`**. **`mode: headless`** entries are skipped until you pass a prompt (one-shot **`agent --print "…"`** style). **Cursor’s `agent`** defaults to **interactive** in Cursor’s docs; bundled config uses **`mode: pty`** like Claude/Codex. Headless invocations use **`--print`**. Provider name **`cursor-agent`** is only a label — **`command: agent`** is the binary.

**Cursor MCP:** MCP servers are configured in Cursor (**`.cursor/mcp.json`**, `agent mcp …`). **`sapien`** only wraps the process with a PTY and forwards stdin/stdout; it does not inject MCP. Interactive **`agent`** under **`sapien`** gets the same MCP behavior as running **`agent`** directly in your terminal (stdio tooling stays inside Cursor Agent).

**Session / transcript:** interactive PTY **does not** scrape Claude/Codex’s internal chat UI — only prompts **injected by sapien** (seed/handoff strings and summaries we append) live in the session file. Before each switch, sapien tries to copy **one short last prompt line** parsed from visible `›` / `❯` / `>` markers in stripped PTY output (capped ~512 chars; tune buffer with `SAPIEN_CAPTURE_TAIL_BYTES`). Use **`sapien "prompt"`** headless when you want full prompts captured in-session before rotation.

**Interactive quota compaction:** when rotation is triggered by a usage/quota signal, sapien tries to **export** a best-effort local transcript where implemented (e.g. Codex under `~/.codex/sessions`), then runs a **headless compaction** step on **later providers in the rotation order** until one succeeds (so the next interactive agent gets a short summary instead of burning context). Lines on stderr like **`[sapien]`** (cyan) explain export/compaction/rotation. Set **`SAPIEN_COMPACT=0`** (or `false` / `off` / `no`) to disable compaction.

`status` shows **sapien’s local bookkeeping**, not live API quotas — entries become **limited** after a prior run matched rate-limit heuristics (patterns / exit codes on headless runs, etc.).

On first run, `~/.sapien/config.yaml` is created with Claude, Codex, and Cursor **`agent`** in **pty** mode (headless prompts use **`--print`** like Cursor’s docs).

## Troubleshooting (TUIs / iTerm)

Interactive mode forwards **terminal size** (`SIGWINCH`) and puts **stdin in raw mode** so nested full-screen apps (e.g. Claude Code) get correct escape sequences.

If you still see **garbled text** or CSI sequences bleeding into the UI:

- Run Claude Code **inside a real TTY** (Terminal.app or iTerm) at a **reasonable column width** (wide enough for the prompt).
- In **iTerm2**, try disabling conflicting features under **Settings → Profiles → Terminal** (e.g. problematic keyboard/reporting modes), or compare behavior in **Terminal.app**.
- If the problem appears **only when launching Claude Code directly** (not via `sapien`), it is a Claude Code + terminal interaction; updating **Claude Code** and **iTerm** usually fixes rendering issues.

If **Esc**, **Ctrl+C**, or normal typing break **after** `sapien` exits (stray characters such as `9;5u` at the prompt), try **`reset`** or a new terminal tab. Current versions stop the stdin forwarder before restoring cooked mode and emit a small ANSI cleanup after the agent exits.

**Interactive PTY** scans **long quota phrases only** (see `InteractivePTYPatterns`) on stripped stdout; when a match fires, sapien **kills the child** so it can rotate — short tokens like `429` are **not** applied interactively (they matched escape noise before). Some CLIs read `/dev/tty` directly, so the **Ctrl+Backslash** hook may not receive keys; try **`SAPIEN_SWITCH_HOTKEY=ctrl+b`** or quit the agent so rotation can proceed.

Routine orchestrator messages during interactive runs stay at **debug** when `SAPIEN_LOG_LEVEL` is unset (quiet stderr).

## Release snapshot

Requires [GoReleaser](https://goreleaser.com/):

```bash
make snapshot
```
