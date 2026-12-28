package git

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// FetchBase updates just the configured remote-tracking ref. Never pass an
// arbitrary base as a URL and never use the remote's default refspecs.
func FetchBase(ctx context.Context, base string) error {
	remote, branch, ok := strings.Cut(strings.TrimPrefix(base, "refs/remotes/"), "/")
	if !ok || remote == "" || strings.HasPrefix(remote, "-") {
		return fmt.Errorf("expected a remote-tracking base")
	}
	names, err := Run(".", "remote")
	if err != nil || !strings.Contains("\n"+names+"\n", "\n"+remote+"\n") {
		return fmt.Errorf("unknown base remote")
	}
	if _, err := Run(".", "check-ref-format", "refs/heads/"+branch); err != nil {
		return fmt.Errorf("invalid base branch")
	}
	target := "refs/remotes/" + remote + "/" + branch
	if _, err := Run(".", "symbolic-ref", "-q", target); err == nil {
		return fmt.Errorf("specify the actual base branch")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-c", "credential.interactive=false", "fetch", "--no-tags", "--no-prune", "--no-write-fetch-head", "--no-recurse-submodules", "--refmap=", "--", remote, "+refs/heads/"+branch+":"+target)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_SSH_COMMAND=ssh -o BatchMode=yes", "GIT_ASKPASS=", "SSH_ASKPASS_REQUIRE=never")
	return cmd.Run()
}
