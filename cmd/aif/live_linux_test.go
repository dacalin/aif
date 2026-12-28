package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// Give the real CLI a terminal on stdout while keeping the test runner's
// standard streams untouched.
func dashboardPTY(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("no pseudo-terminal available: %v", err)
	}
	t.Cleanup(func() { master.Close() })
	fd := int(master.Fd())
	check(unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0))
	n, err := unix.IoctlGetInt(fd, unix.TIOCGPTN)
	check(err)
	slave, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR|unix.O_NOCTTY, 0)
	check(err)
	t.Cleanup(func() { slave.Close() })
	check(unix.IoctlSetWinsize(fd, unix.TIOCSWINSZ, &unix.Winsize{Row: 24, Col: 140}))
	return master, slave
}

func TestLiveStatus(t *testing.T) {
	p := fixture(t)
	id := strings.Fields(p.cli("new", "feature", "live"))[0]
	p.cli("task", "add", id, "observe")
	p.approvePlan(id, "None: local fix")
	p.cli("start", id)
	p.edit("aif/config.yaml", "unit: [git, status, --short]", "unit: [git, invalid-command]")
	p.reject("exit status", "test", "unit", id+"/T-001")
	master, slave := dashboardPTY(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestEntry$", "aif", "status", "--current", id)
	cmd.Dir = p.dir
	cmd.Env = append(os.Environ(), "AIF_TEST_CHILD=yes", "TERM=xterm", "NO_COLOR=")
	cmd.Stdout = slave
	cmd.Stderr = os.Stderr
	check(cmd.Start())
	slave.Close()
	defer func() {
		if cmd.ProcessState == nil {
			cancel()
			cmd.Wait()
		}
	}()
	reader := bufio.NewReader(master)
	readUntil := func(end string) string {
		var frame strings.Builder
		for !strings.HasSuffix(frame.String(), end) {
			b, err := reader.ReadByte()
			if err != nil {
				t.Fatalf("reading terminal: %v %q", err, frame.String())
			}
			frame.WriteByte(b)
		}
		return frame.String()
	}
	first := readUntil("\x1b[J")
	blank := strings.Repeat(" ", 139) + "\x1b[K"
	if !strings.Contains(first, blank) {
		t.Fatalf("missing spacing in full-height dashboard: %q", first)
	}
	open, done, ok := strings.Cut(first, "Done tasks")
	if !ok || !strings.Contains(open, "Open tasks (1)") || !strings.Contains(open, "T-001") || strings.Contains(done, "T-001") || strings.Count(first, "Last updated at") != 3 || !strings.Contains(first, "Features & issues (1)") {
		t.Fatal(first)
	}
	if !strings.Contains(first, "\x1b[30;43m") || !strings.Contains(first, "Unit tests failed") {
		t.Fatal(first)
	}
	p.edit("aif/config.yaml", "unit: [git, invalid-command]", "unit: [git, status, --short]")
	p.cli("test", "unit", id+"/T-001")
	p.cli("finish", id+"/T-001")
	// An intermediate refresh can observe the unit test or the checkout journal.
	waitFor := func(text string) string {
		for {
			frame := readUntil("\x1b[J")
			if !strings.Contains(frame, "STALE") && strings.Contains(frame, text) {
				return frame
			}
		}
	}
	second := waitFor("Ready for integration")
	open, done, ok = strings.Cut(second, "Done tasks")
	if !ok || !strings.Contains(open, "Open tasks (0)") || strings.Contains(open, "T-001") || !strings.Contains(done, "T-001") || strings.Count(second, "Last updated at") != 3 {
		t.Fatal(second)
	}
	if strings.Contains(second, "\x1b[30;43m") || !strings.Contains(second, "1/1") {
		t.Fatal(second)
	}
	parent, _, _ := strings.Cut(second, "Open tasks")
	if !strings.Contains(parent, id) || !strings.Contains(parent, "Integration Tests") || !strings.Contains(parent, "1/1") {
		t.Fatal(second)
	}
	p.edit("aif/config.yaml", "integration: [git, status, --short]", `integration: [sh, -c, 'test "$(cat aif/.lock/integration)" = "`+id+`"']`)
	p.cli("test", "integration", id)
	third := waitFor("Pending Review")
	parent, _, _ = strings.Cut(third, "Open tasks")
	if !strings.Contains(parent, id) || !strings.Contains(parent, "Round 1/7") || strings.Contains(third, "Ready for integration") {
		t.Fatal(third)
	}
	check(cmd.Process.Signal(os.Interrupt))
	readUntil("\x1b[?25h\x1b[?1049l")
	check(cmd.Wait())
	if exists(filepath.Join(p.dir, "aif", ".lock")) {
		t.Fatal("left project locked")
	}
}

func TestFetchBaseDashboard(t *testing.T) {
	p := fixture(t)
	p.run(true, "git", "init", "--bare", "../upstream")
	p.run(true, "git", "push", "../upstream", "dev", "dev:other")
	p.run(true, "git", "remote", "add", "origin", "../upstream")
	p.cli("status", "--base", "origin/dev", "--json")
	if refs := p.run(true, "git", "branch", "-r"); refs != "" {
		t.Fatal(refs)
	}
	master, slave := dashboardPTY(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestEntry$", "aif", "status", "--base", "origin/dev", "--fetch")
	cmd.Dir = p.dir
	cmd.Env = append(os.Environ(), "AIF_TEST_CHILD=yes", "TERM=xterm", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	cmd.Stdout = slave
	check(cmd.Start())
	slave.Close()
	defer func() { cancel(); cmd.Wait() }()
	reader := bufio.NewReader(master)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(line, "Fetch failed") {
			t.Fatal(line)
		}
		if strings.Contains(line, "origin/dev @") && strings.TrimSpace(p.run(true, "git", "branch", "-r")) == "origin/dev" {
			break
		}
	}
	if p.run(true, "git", "rev-parse", "origin/dev") != p.run(true, "git", "rev-parse", "HEAD") {
		t.Fatal("wrong remote head")
	}
}
