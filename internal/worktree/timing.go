package worktree

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ai-factory/internal/git"
)

// The checkout writer lock serializes changes. Readers see complete files.
type Clock struct{ Dir, Root string }
type Span struct {
	Run                            string
	Phase, Source, Detail, Outcome string
	Start, End                     time.Time
	Completed, Selected            int
	Active                         []string
	Rules                          []Measurement
}
type Measurement struct {
	Name, Outcome string
	Millis        int64
}
type History struct {
	ID, Checkout      string
	Started, Finished time.Time
	Current           Span
	Past              []Span
}

func LocalClock() Clock {
	dir, err := git.Run(".", "rev-parse", "--path-format=absolute", "--git-common-dir")
	root, e := os.Getwd()
	if err != nil || e != nil || !filepath.IsAbs(dir) {
		return Clock{}
	}
	return Clock{filepath.Join(dir, "aif-timings"), root}
}

func (c Clock) path(id string) string {
	return filepath.Join(c.Dir, fmt.Sprintf("%x.json", sha256.Sum256([]byte(c.Root+"\x00"+id))))
}

func readHistory(path string) (History, error) {
	var h History
	b, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(b, &h)
	}
	return h, err
}

func (c Clock) Load(id string) (History, error) {
	if c.Dir == "" {
		return History{}, fmt.Errorf("timing history unavailable outside Git")
	}
	h, err := readHistory(c.path(id))
	if os.IsNotExist(err) {
		return History{ID: id, Checkout: c.Root}, nil
	}
	if err == nil && (h.ID != id || h.Checkout != c.Root) {
		err = fmt.Errorf("invalid timing identity")
	}
	return h, err
}

func (c Clock) All() ([]History, error) {
	if c.Dir == "" {
		return nil, fmt.Errorf("timing history unavailable outside Git")
	}
	files, err := os.ReadDir(c.Dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []History
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".json") {
			continue
		}
		h, err := readHistory(filepath.Join(c.Dir, f.Name()))
		if err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, nil
}

func (c Clock) Save(h History) error {
	if err := os.MkdirAll(c.Dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(c.Dir, ".new-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(h)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), c.path(h.ID))
}

func (s Span) Stale(now time.Time) bool {
	switch s.Source {
	case "agent":
		return now.Sub(s.Start) > 30*time.Minute
	case "command":
		return now.Sub(s.Start) > 2*time.Hour
	default:
		return false
	}
}

func (h *History) Set(now time.Time, phase, source, detail, outcome string) {
	s := h.Current
	if s.Phase != "" {
		s.End = now
		s.Outcome = outcome
		if s.Stale(now) || s.Source == "command" && outcome == "" {
			s.Outcome = "interrupted"
		}
		h.Past = append(h.Past, s)
	}
	var key [16]byte
	rand.Read(key[:])
	h.Current = Span{Run: fmt.Sprintf("%x", key), Phase: phase, Source: source, Detail: detail, Start: now}
	if phase == "Done" || phase == "Handed off" {
		h.Finished = now
	}
}

func (h History) Total(now time.Time) int64 {
	if h.Started.IsZero() {
		return -1
	}
	if !h.Finished.IsZero() {
		now = h.Finished
	}
	return max(0, now.Sub(h.Started).Milliseconds())
}
