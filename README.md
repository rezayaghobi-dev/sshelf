# SSHELF

A TUI SSH connection manager for the terminal, built for **Linux Mint on X11**. Save your servers, organize them into groups, and connect with a single keypress. Built as a [Termius](https://termius.com/) replacement for terminal-native workflows.

This fork retargets [ParsaImi/sshelf](https://github.com/ParsaImi/sshelf) from Ubuntu to Linux Mint 22.x (Cinnamon, MATE, Xfce) running X11, and ships a `.deb` with a Mint menu entry.

![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-blue)

## Features

- **Server groups** — organize hosts into named, color-coded groups
- **One-keypress connect** — select a host and SSH fires instantly (process replacement via `exec`)
- **Search** — press `/` to fuzzy-search across all hosts by name, hostname, user, group, or tags
- **Connection history** — `sshelf -h` shows your last 5 connections for quick reconnect
- **Git sync** — auto-pull on startup, auto-commit+push on every save. Sync your config across machines via a private GitHub repo
- **X11 clipboard** — the host password is copied with `xclip` before connecting, so sudo prompts can be answered with a paste
- **Mint menu entry** — the package adds a launcher, icon, and desktop entry next to your other Mint apps
- **tmux integration** — sets the tmux window name to the host you're connected to
- **Password & key auth** — supports SSH keys, passwords (via `sshpass`), and ssh-agent

## Install

### Debian package (Linux Mint / Ubuntu)

Grab the `.deb` from [Releases](https://github.com/rezayaghobi-dev/sshelf/releases), then install it with `apt` so the recommended tools come along:

```bash
gh release download --repo rezayaghobi-dev/sshelf --pattern '*_amd64.deb' --dir /tmp
sudo apt install /tmp/sshelf_*_amd64.deb
```

`apt` installs the `sshpass` and `xclip` recommends automatically. If you use `dpkg -i` instead, run `sudo apt-get -f install` afterwards.

### From source (requires Go 1.24+)

```bash
git clone https://github.com/rezayaghobi-dev/sshelf.git
cd sshelf
make build
sudo make install        # binary + menu entry + icon under /usr/local
```

Or build and install the package:

```bash
make deb
sudo apt install ./dist/sshelf_*_amd64.deb
```

Or with the Go toolchain alone:

```bash
go install github.com/rezayaghobi-dev/sshelf/cmd/sshelf@latest
```

### Standalone binary (no Go required)

```bash
curl -L https://github.com/rezayaghobi-dev/sshelf/releases/latest/download/sshelf-linux-amd64 -o sshelf
chmod +x sshelf
sudo mv sshelf /usr/local/bin/
```

### System dependencies

Linux Mint 22.x and Ubuntu 24.04 share the same package set:

```bash
sudo apt install sshpass xclip    # password auth + X11 clipboard
# on a Wayland session instead of X11:
sudo apt install wl-clipboard
# macOS: brew install sshpass
```

`sshpass` is only needed for hosts that store a password; key and ssh-agent hosts work without it. `xclip` is only needed for the clipboard copy of that password.

## Usage

```bash
# Launch the TUI (or pick SSHELF from the Mint menu)
sshelf

# Show last 5 connections (quick reconnect)
sshelf -h
```

### Key bindings

**Group list (main screen)**

| Key | Action |
|-----|--------|
| `↑/k` `↓/j` | Navigate |
| `Enter` | Open group |
| `a` | Add group |
| `e` | Edit group |
| `d` | Delete group |
| `/` | Search all hosts |
| `s` | Git sync (pull + push) |
| `q` | Quit |

**Host list**

| Key | Action |
|-----|--------|
| `Enter` | Connect (SSH) |
| `a` | Add host |
| `e` | Edit host |
| `d` | Delete host |
| `b` / `Esc` | Back (`b` is instant) |

**Forms**

| Key | Action |
|-----|--------|
| `Tab` / `↓` | Next field |
| `Shift+Tab` / `↑` | Previous field |
| `Enter` / `Ctrl+S` | Save |
| `Esc` / `Ctrl+B` | Cancel |

## Configuration

Config is stored at `~/.config/sshelf/config.toml` (XDG config dir, the same path on Mint and Ubuntu). Example:

```toml
[meta]
  version = 1
  git_remote = ""
  git_auto_pull = true
  git_auto_push = true

[[groups]]
  name = "Production"
  description = "Live servers"
  color = "#FF5555"

  [[groups.hosts]]
    name = "web-01"
    hostname = "192.168.1.10"
    user = "ubuntu"
    port = 22
    key_path = "~/.ssh/id_rsa"
    password = ""
    tags = ["nginx"]
```

You can edit this file directly or use the TUI forms.

### Git sync setup

Sync your config across machines via a private GitHub repo:

```bash
# 1. Create a private repo on GitHub (e.g., sshelf-config)

# 2. Initialize the config directory as a git repo
cd ~/.config/sshelf
git init
git add config.toml
git commit -m "initial config"
git remote add origin git@github.com:YOUR_USER/sshelf-config.git
git push -u origin master

# 3. Enable auto-sync in config.toml
# Set git_auto_pull = true and git_auto_push = true
```

On a new machine:

```bash
git clone git@github.com:YOUR_USER/sshelf-config.git ~/.config/sshelf
```

## Linux Mint / X11 notes

- **Clipboard tool choice.** `sshelf` prefers `xclip` on X11 and only prefers `wl-copy` when `XDG_SESSION_TYPE=wayland`. A leftover `WAYLAND_DISPLAY` in an X11 session (XWayland, nested compositors, tmux) does not change that, and `xsel` is the fallback when `xclip` is missing.
- **Clipboard failures are not fatal.** If no clipboard tool can reach the display, `sshelf` prints one dim line naming the `apt install` that fixes it and connects anyway.
- **The menu entry is a TUI.** SSHELF runs in your default terminal, so the launcher starts the terminal emulator configured in Cinnamon/MATE/Xfce rather than drawing its own window.
- **Session boundary.** `sshelf` replaces itself with `ssh` through `exec`, so the connection inherits the terminal, `TERM`, and the X11 session from the terminal you launched it in. Launching it from a root shell changes which user's `~/.ssh` and `~/.config/sshelf` are used.
- **No Ubuntu-server assumptions.** The `ubuntu` value in the host form is just a placeholder user name; the host you connect to can run any distro.

## Authentication

| Method | Config | How it works |
|--------|--------|-------------|
| SSH key | `key_path = "~/.ssh/id_rsa"` | `ssh -i <key> user@host` |
| Password | `password = "secret"` | `sshpass -p <pass> ssh user@host` |
| SSH agent | Both empty | `ssh user@host` (agent handles it) |

Key path takes priority if both `key_path` and `password` are set.

## Development

```bash
make build      # ./sshelf for this machine
make run        # go run ./cmd/sshelf
make deb        # dist/sshelf_<version>_amd64.deb
make install    # binary + menu entry + icon (sudo for /usr/local)
make uninstall  # remove those files
```

`packaging/deb.sh` builds the package with `dpkg-deb` and takes `VERSION`, `ARCH`, `BIN_PATH`, and `OUT_DIR` from the environment. Release tags `v*` run the GitHub Actions workflow, which builds the binaries plus the `.deb` and attaches all of them to the release.

## License

MIT — forked from [ParsaImi/sshelf](https://github.com/ParsaImi/sshelf).
