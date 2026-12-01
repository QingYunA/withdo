//go:build !windows

package procutil

import "os/exec"

// HideWindow does nothing: only Windows gives a console program a window.
func HideWindow(*exec.Cmd) {}
