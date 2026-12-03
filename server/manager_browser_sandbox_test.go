package server

import (
	"os"
	"strings"
	"testing"
)

func TestEnsureBrowserMCPArgsPreservesSandboxForUnprivilegedUser(t *testing.T) {
	args := ensureBrowserMCPArgs([]string{"--no-sandbox"}, false)
	hasNoSandbox := false
	for _, arg := range args {
		if strings.HasPrefix(arg, "--no-sandbox") {
			hasNoSandbox = true
		}
	}
	if os.Geteuid() == 0 && !hasNoSandbox {
		t.Fatal("root-run Chromium should retain --no-sandbox")
	}
	if os.Geteuid() != 0 && hasNoSandbox {
		t.Fatal("unprivileged Chromium must keep its sandbox enabled")
	}
}
