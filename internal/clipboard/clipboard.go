// Package clipboard copies text to the desktop clipboard.
//
// The per-OS files pick the right tool: X11 utility shells on Linux, pbcopy on
// macOS. Callers can treat any error as "clipboard unavailable" and carry on.
package clipboard

import "errors"

// ErrUnavailable means this session has no usable clipboard tool.
var ErrUnavailable = errors.New("clipboard unavailable")

// WriteAll copies text to the system clipboard.
func WriteAll(text string) error { return writeAll(text) }
