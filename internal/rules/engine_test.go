package rules

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"ai-factory/internal/config"
)

type runFunc func(context.Context, Check, []byte) (Status, []Finding, error)

func (f runFunc) Run(ctx context.Context, c Check, b []byte) (Status, []Finding, error) {
	return f(ctx, c, b)
}

func TestParallelOrderAndBarrier(t *testing.T) {
	c, e := config.Parse([]byte(`version: 1
parallelism: 2
global: [go-rule, one, two, one]
rules:
  one: {type: command, argv: [one], events: [ci], timeout: 1s}
  two: {type: command, argv: [two], events: [ci]}
  go-rule: {type: go, package: ./aif/rules/arch, events: [ci]}
`))
	if e != nil {
		t.Fatal(e)
	}
	checks, _, e := Select(c, Scope{Event: config.Manual})
	if e != nil || len(checks) != 3 {
		t.Fatal(checks, e)
	}
	var count atomic.Int32
	both := make(chan struct{})
	cmd := runFunc(func(ctx context.Context, c Check, b []byte) (Status, []Finding, error) {
		if count.Add(1) == 2 {
			close(both)
		}
		select {
		case <-both:
			return Pass, nil, nil
		case <-ctx.Done():
			return Fail, nil, ctx.Err()
		}
	})
	goRule := runFunc(func(ctx context.Context, c Check, b []byte) (Status, []Finding, error) {
		if count.Load() != 2 {
			t.Error("Go ran before command checks")
		}
		return Pass, nil, nil
	})
	engine := Engine{Parallelism: c.Parallelism, Runners: map[config.RuleType]Runner{config.Command: cmd, config.Go: goRule}}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	got := engine.Run(ctx, checks, Input{}, false)
	for i, name := range []string{"one", "two", "go-rule"} {
		if got[i].Name != name || got[i].Status != Pass {
			t.Fatalf("%+v", got)
		}
	}
}

func TestTimeoutAndPreview(t *testing.T) {
	cmd := runFunc(func(ctx context.Context, c Check, b []byte) (Status, []Finding, error) {
		<-ctx.Done()
		return Fail, nil, ctx.Err()
	})
	engine := Engine{Runners: map[config.RuleType]Runner{config.Command: cmd}}
	checks := []Check{{Name: "slow", Rule: config.Rule{Type: config.Command, Timeout: time.Millisecond}}}
	for _, preview := range []bool{true, false} {
		result := engine.Run(context.Background(), checks, Input{}, preview)[0]
		if preview && result.Status != Selected || !preview && (result.Status != Fail || len(result.Findings) == 0) {
			t.Fatal(result)
		}
	}
}

func TestObserveSkipsPreview(t *testing.T) {
	var starts, ends atomic.Int32
	engine := Engine{Parallelism: 2, Observe: func(name string, r *Result) {
		if r == nil {
			starts.Add(1)
		} else if r.Status == Fail && name == r.Name {
			ends.Add(1)
		}
	}}
	checks := []Check{{Name: "one"}, {Name: "two"}}
	engine.Run(context.Background(), checks, Input{}, true)
	engine.Run(context.Background(), checks, Input{}, false)
	if starts.Load() != 2 || ends.Load() != 2 {
		t.Fatal(starts.Load(), ends.Load())
	}
}
