package cli

import (
	"go/version"
	"os"
	"os/exec"
	"strings"
)

func requireGo() {
	cmd := exec.Command("go", "env", "GOVERSION")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	if err != nil || version.Compare(strings.TrimSpace(string(out)), "go1.22") < 0 {
		fail("Go 1.22 or later is required on PATH. See https://go.dev/dl/")
	}
}
