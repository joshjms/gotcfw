package output

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joshjms/gotcfw/batch"
)

// Writer writes batch results to individual files.
type Writer struct {
	dir    string
	prefix string
	ext    string
}

// NewWriter creates a Writer that produces files like {dir}/{prefix}{index}.{ext}.
func NewWriter(dir, prefix, ext string) *Writer {
	return &Writer{dir: dir, prefix: prefix, ext: ext}
}

// Write saves each successful result to its own file. Failed cases are skipped.
func (w *Writer) Write(results []batch.Result) error {
	if err := os.MkdirAll(w.dir, 0o755); err != nil {
		return err
	}
	for _, r := range results {
		if r.Err != nil {
			fmt.Printf("skipping case %d: %v\n", r.Index, r.Err)
			continue
		}
		name := fmt.Sprintf("%s%d.%s", w.prefix, r.Index, w.ext)
		path := filepath.Join(w.dir, name)
		if err := os.WriteFile(path, []byte(strings.Join(r.Lines, "\n")+"\n"), 0o644); err != nil {
			return fmt.Errorf("writing %s: %w", path, err)
		}
	}
	return nil
}

// WriteSubtasks saves each case to {dir}/{subtaskIndex}-{caseIndex}.{ext}.
func (w *Writer) WriteSubtasks(subtasks []batch.SubtaskResult) error {
	if err := os.MkdirAll(w.dir, 0o755); err != nil {
		return err
	}
	for _, st := range subtasks {
		for _, r := range st.Cases {
			if r.Err != nil {
				fmt.Printf("skipping subtask %d case %d: %v\n", st.SubtaskIndex, r.Index, r.Err)
				continue
			}
			name := fmt.Sprintf("%s%d-%d.%s", w.prefix, st.SubtaskIndex, r.Index, w.ext)
			path := filepath.Join(w.dir, name)
			if err := os.WriteFile(path, []byte(strings.Join(r.Lines, "\n")+"\n"), 0o644); err != nil {
				return fmt.Errorf("writing %s: %w", path, err)
			}
		}
	}
	return nil
}

// WriteLines writes a single slice of lines to a file.
func WriteLines(path string, lines []string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
}
