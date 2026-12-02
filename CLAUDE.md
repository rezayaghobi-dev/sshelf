# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

This fork targets Linux Mint 22.x on X11 (Cinnamon/MATE/Xfce). The module path is
`github.com/rezayaghobi-dev/sshelf`; keep new imports under that path.

## Build & Run

The Go toolchain must be 1.24.2+ (Mint's apt `golang-go` is 1.22 and is too old
for `go.mod`; install Go to `/usr/local/go` and put it on `PATH`).

```bash
make build                              # build ./sshelf
make run                                # dev run (needs a real TTY)
make install                            # binary + menu entry + icon (sudo for /usr/local)
make deb                                # dist/sshelf_<version>_amd64.deb
go build -o sshelf ./cmd/sshelf/         # equivalent manual build
```

No test suite yet. Verify manually by running the binary in a terminal — piped input won't work (Bubble Tea requires a TTY).

## Architecture

Elm-architecture TUI built with Bubble Tea (charmbracelet/bubbletea).

**Data flow:** `main.go` loads config → optional git pull → starts Bubble Tea → user navigates → on host select, TUI exits → `syscall.Exec` replaces process with SSH.

**Key constraint:** `syscall.Exec` must happen AFTER `p.Run()` returns, never inside a `tea.Cmd`. Bubble Tea restores the terminal on exit; exec inside Update would corrupt it.

**Package dependency graph** (arrows = imports):
```
cmd/sshelf/main.go → config, git, history, ssh, ui
ui/app.go → config, git, model, ui/screens, ui/styles
ui/screens/* → model, ui/keys, ui/styles
ssh/exec.go → clipboard, model
clipboard/ → (no internal deps; Linux, macOS, and stub implementations)
config/ → model
git/ → (no internal deps)
history/ → config, model
model/ → (no internal deps, center of the graph)
```

**Screen routing:** `ui/app.go` holds a `screen` enum and dispatches `Update`/`View` to the active screen. Screens communicate back via typed `tea.Msg` values (e.g., `HostSelectedMsg`, `BackMsg`). Navigation messages are handled in `App.Update` before delegation.

**Git sync:** Runs as a `tea.Cmd` (background goroutine) to avoid freezing the TUI. Returns `syncResultMsg` when done.

## Mint / X11 specifics

- `internal/clipboard` is X11-first: `xclip`, then `xsel`, and `wl-copy` only in a
  Wayland session (`XDG_SESSION_TYPE` wins over `WAYLAND_DISPLAY`, which can be set
  inside an X11 session). Resolution happens on every write, so installing `xclip`
  in another terminal takes effect without restarting.
- A clipboard failure must stay non-fatal: `ssh/exec.go` prints one dim line and
  connects anyway. Password auth depends on `sshpass` from the Mint repos.
- Anything that shells out to the desktop must tolerate a bare TTY (no display,
  `$TERM` unset): treat a failure as "feature unavailable", not as an error that
  aborts the connection.

## Packaging

- `packaging/sshelf.desktop` is the Mint menu entry, `packaging/sshelf.svg` its
  icon, and `packaging/deb.sh` builds the `.deb` with `dpkg-deb` for the Ubuntu
  24.04-based Mint 22.x. Both the `make install` layout and the `.deb` install the
  binary in `bin/`, the entry in `share/applications/`, and the icon in
  `share/icons/hicolor/scalable/apps/`.
- The release workflow builds the `.deb` from the `linux-amd64` binary and attaches
  it to the GitHub release, so tag pushes publish it automatically.

## Config

TOML at `~/.config/sshelf/config.toml` (XDG config dir). Structs in `internal/model/types.go`. Load/Save in `internal/config/config.go`.
