package documents

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"ai-factory/internal/workflow"

	"gopkg.in/yaml.v3"
)

const maxHeader = 16384

func Parse(path string, b []byte) (*workflow.Record, error) {
	b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	h, body, ok := bytes.Cut(bytes.TrimPrefix(b, []byte("---\n")), []byte("\n---\n"))
	if !bytes.HasPrefix(b, []byte("---\n")) || !ok || len(h) > maxHeader {
		return nil, fmt.Errorf("%s: expected YAML header up to 16 KiB", path)
	}
	d := &workflow.Record{Path: path, Body: string(body), Extra: map[string]any{}}
	if e := yaml.Unmarshal(h, d); e != nil {
		return nil, fmt.Errorf("%s: %w", path, e)
	}
	if d.ID == "" || d.Name == "" || d.Status == "" || d.Kind == "" {
		return nil, fmt.Errorf("%s: missing ID, Name, Status or Kind", path)
	}
	return d, nil
}

func Encode(d *workflow.Record) ([]byte, error) {
	b, e := yaml.Marshal(d)
	if e != nil {
		return nil, e
	}
	if len(b) > maxHeader+1 {
		return nil, fmt.Errorf("%s: header exceeds 16 KiB", d.Path)
	}
	return []byte("---\n" + string(b) + "---\n" + d.Body), nil
}

func Load(dir string, headersOnly bool) (workflow.Records, error) {
	m := workflow.Records{}
	for _, area := range []string{"features", "issues", "adr"} {
		root := filepath.Join(dir, "aif", area)
		if _, e := os.Lstat(root); errors.Is(e, os.ErrNotExist) {
			continue
		}
		err := filepath.WalkDir(root, func(p string, f os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if f.IsDir() || !strings.HasSuffix(p, ".md") {
				return nil
			}
			if !f.Type().IsRegular() {
				return fmt.Errorf("expected regular file: %s", p)
			}
			path, e := filepath.Rel(dir, p)
			if e != nil {
				return e
			}
			file, e := os.Open(p)
			if e != nil {
				return e
			}
			defer file.Close()
			// ADR content participates in the approval fingerprint.
			var b []byte
			if headersOnly && !needsApprovalBody(area, f.Name()) {
				b, e = readHeader(file)
			} else {
				b, e = io.ReadAll(file)
			}
			if e != nil {
				return fmt.Errorf("%s: %w", path, e)
			}
			d, e := Parse(filepath.ToSlash(path), b)
			if e != nil {
				return e
			}
			if m[d.ID] != nil {
				return fmt.Errorf("duplicate ID %s in %s", d.ID, p)
			}
			m[d.ID] = d
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return m, nil
}

func readHeader(r io.Reader) ([]byte, error) {
	reader := bufio.NewReader(io.LimitReader(r, 2*maxHeader+16))
	var header bytes.Buffer
	for {
		line, err := reader.ReadString('\n')
		if err == io.EOF && line == "---" {
			line += "\n"
			err = nil
		}

		if err != nil {
			return nil, fmt.Errorf("expected YAML header up to 16 KiB")
		}
		marker := line == "---\n" || line == "---\r\n"
		if header.Len() == 0 && !marker {
			return nil, fmt.Errorf("expected opening YAML marker")
		}
		closed := header.Len() > 0 && marker
		header.WriteString(line)
		if closed {
			return header.Bytes(), nil
		}
	}
}

func needsApprovalBody(area, name string) bool {
	return area == "adr" || strings.HasPrefix(name, "decision-")
}
