package procutil

import (
	"os/exec"
	"testing"
)

func TestHideWindowSetsCreateNoWindowAndKeepsOtherFlags(t *testing.T) {
	cmd := exec.Command("gh")
	HideWindow(cmd)
	if cmd.SysProcAttr.CreationFlags&createNoWindow == 0 {
		t.Fatalf("CreationFlags = %#x, want CREATE_NO_WINDOW set", cmd.SysProcAttr.CreationFlags)
	}
	cmd.SysProcAttr.CreationFlags = 0x200
	HideWindow(cmd)
	if cmd.SysProcAttr.CreationFlags != 0x200|createNoWindow {
		t.Fatalf("CreationFlags = %#x, want existing flags kept", cmd.SysProcAttr.CreationFlags)
	}
}
