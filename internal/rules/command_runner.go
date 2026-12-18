package rules

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

func Execute(ctx context.Context, argv []string, input []byte, dir string) (string, string, error) {
	if len(argv) == 0 {
		return "", "", fmt.Errorf("empty command")
	}
	c := exec.CommandContext(ctx, argv[0], argv[1:]...)
	c.Dir = dir
	c.Stdin = bytes.NewReader(input)
	c.WaitDelay = time.Second
	var stderr bytes.Buffer
	c.Stderr = &stderr
	out, e := c.Output()
	if ctx.Err() != nil {
		e = ctx.Err()
	}
	return string(out), stderr.String(), e
}

type CommandRunner struct{}

func (CommandRunner) Run(ctx context.Context, c Check, b []byte) (Status, []Finding, error) {
	out, stderr, err := Execute(ctx, c.Argv, b, ".")
	if err == nil && c.Empty && out != "" {
		err = fmt.Errorf("expected empty stdout")
	}
	return outcome(out, stderr, err)
}

func outcome(out, stderr string, err error) (Status, []Finding, error) {
	if err == nil {
		return Pass, nil, nil
	}
	var findings []Finding
	if json.Unmarshal([]byte(out), &findings) != nil || len(findings) == 0 || findings[0].Message == "" {
		findings = nil
		if msg := strings.TrimSpace(out); msg != "" {
			findings = append(findings, Finding{Message: msg})
		}
	}
	if msg := strings.TrimSpace(stderr); msg != "" {
		findings = append(findings, Finding{Message: msg})
	}
	if _, ok := err.(*exec.ExitError); ok && len(findings) > 0 {
		err = nil
	}
	return Fail, findings, err
}
