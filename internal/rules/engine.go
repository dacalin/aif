package rules

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"ai-factory/internal/config"
)

type Input struct {
	Version    int          `json:"version"`
	ID         string       `json:"id"`
	Event      config.Event `json:"event"`
	Components []string     `json:"components"`
	Paths      []string     `json:"paths"`
}

type Status string

const (
	Pass     Status = "pass"
	Fail     Status = "fail"
	Pending  Status = "pending"
	Selected Status = "selected"
)

type Finding struct {
	File    string `json:"file,omitempty"`
	Line    int    `json:"line,omitempty"`
	Message string `json:"message"`
}

type Result struct {
	Name       string          `json:"name"`
	Type       config.RuleType `json:"type"`
	Event      config.Event    `json:"event"`
	Status     Status          `json:"status"`
	Required   bool            `json:"required"`
	DurationMS int64           `json:"duration_ms"`
	Findings   []Finding       `json:"findings"`
}

type Runner interface {
	Run(context.Context, Check, []byte) (Status, []Finding, error)
}

type Engine struct {
	Observe     func(string, *Result)
	Runners     map[config.RuleType]Runner
	Parallelism int
}

// Run keeps a barrier between types and emits results in selection order.
func (e Engine) Run(ctx context.Context, checks []Check, input Input, preview bool) []Result {
	payload, _ := json.Marshal(input)
	results := make([]Result, len(checks))
	for first := 0; first < len(checks); {
		last := first + 1
		kind := checks[first].Type
		for last < len(checks) && checks[last].Type == kind {
			last++
		}
		workers := max(e.Parallelism, 1)
		if kind == config.Skill {
			workers = 1
		}
		var wg sync.WaitGroup
		jobs := make(chan int)
		for range min(workers, last-first) {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range jobs {
					results[i] = e.execute(ctx, checks[i], input.Event, payload, preview)
				}
			}()
		}
		for i := first; i < last; i++ {
			jobs <- i
		}
		close(jobs)
		wg.Wait()
		first = last
	}
	return results
}

func run(ctx context.Context, runner Runner, c Check, event config.Event, payload []byte, preview bool) Result {
	result := Result{Name: c.Name, Type: c.Type, Required: c.Required, Event: event, Status: Selected, Findings: []Finding{}}
	if preview {
		return result
	}
	start := time.Now()
	timeout := c.Timeout
	if timeout == 0 {
		timeout = 10 * time.Minute
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var err error
	if runner == nil {
		err = fmt.Errorf("no runner for %s", c.Type)
	} else {
		var findings []Finding
		result.Status, findings, err = runner.Run(ctx, c, payload)
		result.Findings = append(result.Findings, findings...)
	}
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	if err != nil {
		result.Status = Fail
		result.Findings = append(result.Findings, Finding{Message: err.Error()})
	}
	result.DurationMS = time.Since(start).Milliseconds()
	return result
}

// Observe receives concurrent starts (nil) and completed results, never previews.
func (e Engine) execute(ctx context.Context, c Check, event config.Event, payload []byte, preview bool) Result {
	if !preview && e.Observe != nil {
		e.Observe(c.Name, nil)
	}
	r := run(ctx, e.Runners[c.Type], c, event, payload, preview)
	if !preview && e.Observe != nil {
		e.Observe(c.Name, &r)
	}
	return r
}
