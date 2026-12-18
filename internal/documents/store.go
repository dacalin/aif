package documents

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ai-factory/internal/workflow"
)

func Write(p string, b []byte) error {
	dir := filepath.Dir(p)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	f, e := os.CreateTemp(dir, ".aif-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	mode := os.FileMode(0644)
	if st, e := os.Stat(p); e == nil {
		mode = st.Mode().Perm()
	}
	if e = f.Chmod(mode); e == nil {
		_, e = f.Write(b)
	}
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), p)
}

// A write-ahead record allows an interrupted multi-document transition to
// finish without silently replacing edits made after the interruption.
const Journal = "aif/.pending.json"

type change struct {
	Path, Previous string
	Data           []byte
}

type transaction struct {
	Files    []change
	From, To string
}

func current(path string) (string, error) {
	b, e := os.ReadFile(path)
	if errors.Is(e, os.ErrNotExist) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", sha256.Sum256(b)), nil
}

func Save(moveTo string, records ...*workflow.Record) error {
	tx := transaction{}
	for _, d := range records {
		b, err := Encode(d)
		if err != nil {
			return err
		}
		if len(records) == 1 && moveTo == "" {
			return Write(d.Path, b)
		}
		prev, err := current(d.Path)
		if err != nil {
			return err
		}
		tx.Files = append(tx.Files, change{d.Path, prev, b})
		if moveTo != "" && d.Kind.Parent() {
			tx.From = filepath.Dir(d.Path)
			tx.To = filepath.Join(filepath.Dir(filepath.Dir(tx.From)), moveTo, d.ID)
			if _, err := os.Lstat(tx.To); !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("cannot move %s to %s", tx.From, tx.To)
			}
		}
	}
	if err := tx.commit(); err != nil {
		return err
	}
	if tx.From != "" {
		for _, d := range records {
			d.Path = filepath.ToSlash(filepath.Join(tx.To, filepath.Base(d.Path)))
		}
	}
	return nil
}

func (tx transaction) validate() error {
	if len(tx.Files) == 0 {
		return fmt.Errorf("empty recovery record")
	}
	for _, edit := range tx.Files {
		path := filepath.ToSlash(filepath.Clean(edit.Path))
		if !filepath.IsLocal(edit.Path) || !strings.HasSuffix(path, ".md") || (!strings.HasPrefix(path, "aif/features/") && !strings.HasPrefix(path, "aif/issues/") && !strings.HasPrefix(path, "aif/adr/")) {
			return fmt.Errorf("invalid recovery path %q", edit.Path)
		}
		if _, err := Parse(path, edit.Data); err != nil {
			return err
		}
		if err := tx.validateMove(edit); err != nil {
			return err
		}
	}
	return nil
}

func Recover(dry bool) error {
	b, e := os.ReadFile(Journal)
	if e != nil {
		return e
	}
	var tx transaction
	if e = json.Unmarshal(b, &tx); e != nil {
		return e
	}
	if e = tx.validate(); e != nil {
		return e
	}
	return tx.apply(dry)
}

func (tx transaction) apply(dry bool) error {
	moved := false
	if tx.From != "" {
		_, err := os.Stat(tx.From)
		moved = errors.Is(err, os.ErrNotExist)
		if moved {
			if _, e := os.Stat(tx.To); e != nil {
				return e
			}
		}
	}
	for _, edit := range tx.Files {
		if err := tx.applyChange(edit, moved, dry); err != nil {
			return err
		}
	}
	if dry {
		return nil
	}
	if tx.From != "" && !moved {
		if e := os.MkdirAll(filepath.Dir(tx.To), 0755); e != nil {
			return e
		}
		if _, err := os.Lstat(tx.To); !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("destination exists: %s", tx.To)
		}
		if e := os.Rename(tx.From, tx.To); e != nil {
			return e
		}
	}
	return os.Remove(Journal)
}

func (tx transaction) commit() error {
	if err := tx.validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(tx)
	if err != nil {
		return err
	}
	if err = Write(Journal, raw); err != nil {
		return err
	}
	return tx.apply(false)
}

func (tx transaction) validateMove(edit change) error {
	if tx.From != "" || tx.To != "" {
		from, to := filepath.Base(filepath.Dir(tx.From)), filepath.Base(filepath.Dir(tx.To))
		if !(from == "open" && to == "done" || from == "done" && to == "open") || filepath.Dir(edit.Path) != tx.From || tx.To != filepath.Join(filepath.Dir(filepath.Dir(tx.From)), to, filepath.Base(tx.From)) {
			return fmt.Errorf("invalid recovery move")
		}
	}
	return nil
}

func (tx transaction) applyChange(edit change, moved, dry bool) error {
	path := edit.Path
	if moved {
		path = filepath.Join(tx.To, filepath.Base(path))
	}
	got, e := current(path)
	if e != nil {
		return e
	}
	if got == fmt.Sprintf("%x", sha256.Sum256(edit.Data)) {
		return nil
	}
	if got != edit.Previous || moved {
		return fmt.Errorf("cannot recover changed file %s", path)
	}
	if dry {
		return nil
	}
	return Write(path, edit.Data)
}
