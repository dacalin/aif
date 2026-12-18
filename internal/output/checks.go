package output

import (
	"fmt"
	"io"
	"strings"

	"ai-factory/internal/rules"
)

type Report struct {
	Checks  []string       `json:"checks"`
	Results []rules.Result `json:"results"`
}

func (r *Report) Add(batch []rules.Result, w io.Writer, preview, explicit bool) error {
	width, passed, required := 0, 0, 0
	for _, item := range batch {
		width = max(width, len(item.Name))
	}
	for _, item := range batch {
		if item.Status == rules.Pass {
			passed++
		} else if item.Status != rules.Selected && item.Required {
			required++
		}
		line := writeResult(w, item, width)
		r.Checks = append(r.Checks, line)
		r.Results = append(r.Results, item)
	}
	if required > 0 {
		return fmt.Errorf("%d/%d checks passed. Unmet required checks: %d.", passed, len(batch), required)
	}
	if preview {
		return nil
	}
	switch {
	case len(batch) == 0:
		if explicit {
			fmt.Fprintln(w, "No applicable checks. Use aif check --list to inspect configured rules.")
		}
	case passed == len(batch):
		fmt.Fprintf(w, "%d/%d checks passed.\n", passed, len(batch))
	default:
		fmt.Fprintf(w, "%d/%d checks passed. Unmet advisory checks: %d.\n", passed, len(batch), len(batch)-passed)
	}
	return nil
}

func writeResult(w io.Writer, item rules.Result, width int) string {
	line := item.Name + ": " + string(item.Status)
	fmt.Fprintf(w, "%-*s  %-7s  %s\n", width, item.Name, item.Type, strings.ToUpper(string(item.Status)))
	for i, f := range item.Findings {
		msg := f.Message
		if f.File != "" {
			msg = fmt.Sprintf("%s:%d %s", f.File, f.Line, f.Message)
		}
		if i == 0 {
			line += ": "
		} else {
			line += "\n"
		}
		line += msg
		fmt.Fprintln(w, "  "+strings.ReplaceAll(msg, "\n", "\n  "))
	}
	return line
}
