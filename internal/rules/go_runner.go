package rules

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type GoRunner struct{}

func (GoRunner) Run(ctx context.Context, c Check, b []byte) (Status, []Finding, error) {
	path := filepath.Clean(c.Package)
	if !filepath.IsLocal(path) || !strings.HasPrefix(filepath.ToSlash(path), "aif/rules/") {
		return Fail, nil, fmt.Errorf("invalid Go package %q", path)
	}
	cache, e := os.UserCacheDir()
	if v := os.Getenv("GOCACHE"); filepath.IsAbs(v) {
		cache = v
		e = nil
	}
	if e != nil {
		return Fail, nil, e
	}
	full, e := filepath.Abs(path)
	if e != nil {
		return Fail, nil, e
	}
	// Go's build IDs decide whether linking is needed. A stable target lets
	// the toolchain reuse a binary without trusting a source-only hash.
	dir := filepath.Join(cache, "ai-factory", fmt.Sprintf("%x", sha256.Sum256([]byte(full+"\x00"+c.Name))))
	if e = os.MkdirAll(dir, 0700); e != nil {
		return Fail, nil, e
	}
	bin := filepath.Join(dir, "check.exe")
	out, stderr, e := Execute(ctx, []string{"go", "build", "-buildvcs=false", "-o", bin, "."}, nil, path)
	if e != nil {
		return outcome(out, stderr, e)
	}
	return outcome(Execute(ctx, []string{bin}, b, "."))
}
