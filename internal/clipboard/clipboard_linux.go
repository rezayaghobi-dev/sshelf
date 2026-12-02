//go:build linux

package clipboard

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// tool is one clipboard utility plus the arguments that make it read stdin.
// install is the Debian/Mint package that provides the utility.
type tool struct {
	name    string
	args    []string
	install string
}

// x11Tools are preferred on Linux Mint, whose desktops run on X11.
var x11Tools = []tool{
	{name: "xclip", args: []string{"-in", "-selection", "clipboard"}, install: "xclip"},
	{name: "xsel", args: []string{"--input", "--clipboard"}, install: "xsel"},
}

var waylandTools = []tool{
	{name: "wl-copy", install: "wl-clipboard"},
}

// onWayland reports whether this really is a Wayland session. XDG_SESSION_TYPE
// is authoritative: a leftover WAYLAND_DISPLAY in an X11 session (XWayland,
// nested compositors, tmux) must not demote xclip to a fallback.
func onWayland() bool {
	if t := strings.ToLower(strings.TrimSpace(os.Getenv("XDG_SESSION_TYPE"))); t != "" {
		return t == "wayland"
	}
	return os.Getenv("WAYLAND_DISPLAY") != "" && os.Getenv("DISPLAY") == ""
}

// candidates lists utilities to try, most likely first for this session.
func candidates() []tool {
	if onWayland() {
		return append(append([]tool{}, waylandTools...), x11Tools...)
	}
	return append(append([]tool{}, x11Tools...), waylandTools...)
}

func writeAll(text string) error {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" && !onWayland() {
		return fmt.Errorf("%w — no X11 or Wayland display in this shell", ErrUnavailable)
	}

	var attempted []tool
	for _, t := range candidates() {
		path, err := exec.LookPath(t.name)
		if err != nil {
			continue
		}

		cmd := exec.Command(path, t.args...)
		cmd.Stdin = strings.NewReader(text)
		if err := cmd.Run(); err == nil {
			return nil
		}
		attempted = append(attempted, t)
	}

	if len(attempted) > 0 {
		names := make([]string, len(attempted))
		for i, t := range attempted {
			names[i] = t.name
		}
		return fmt.Errorf("%w — %s could not reach the display; try: sudo apt install %s",
			ErrUnavailable, strings.Join(names, ", "), attempted[0].install)
	}
	return fmt.Errorf("%w — install one with: sudo apt install %s",
		ErrUnavailable, candidates()[0].install)
}
