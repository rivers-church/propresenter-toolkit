// Package quotes keeps a small CSV of people whose quotes appear in sermon
// notes. It is the first thing the notes parser checks for a bare author
// line ("A.W. Tozer"), and it grows by itself: authors on slides the user
// downloads are added.
//
// File format (header row, then one author per row):
//
//	name,aliases
//	A.W. Tozer,AW Tozer; A W Tozer
//
// Aliases are separated by semicolons. The file can be edited by hand.
package quotes

import (
	"encoding/csv"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Store is a CSV file of quote authors. The zero value (no Path) knows
// nobody and learns nothing.
type Store struct {
	Path string
	mu   sync.Mutex
}

// Author is one row of the file.
type Author struct {
	Name    string
	Aliases []string
}

func norm(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

func (s *Store) read() ([]Author, error) {
	f, err := os.Open(s.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	var out []Author
	for i, row := range rows {
		if len(row) == 0 || strings.TrimSpace(row[0]) == "" || (i == 0 && norm(row[0]) == "name") {
			continue
		}
		a := Author{Name: strings.TrimSpace(row[0])}
		if len(row) > 1 {
			for _, al := range strings.Split(row[1], ";") {
				if al = strings.TrimSpace(al); al != "" {
					a.Aliases = append(a.Aliases, al)
				}
			}
		}
		out = append(out, a)
	}
	return out, nil
}

// Match returns the author's canonical name if line is a known name or alias.
func (s *Store) Match(line string) (string, bool) {
	if s == nil || s.Path == "" {
		return "", false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	authors, err := s.read()
	if err != nil {
		return "", false
	}
	want := norm(line)
	for _, a := range authors {
		if norm(a.Name) == want {
			return a.Name, true
		}
		for _, al := range a.Aliases {
			if norm(al) == want {
				return a.Name, true
			}
		}
	}
	return "", false
}

// Learn adds names that aren't known yet and reports how many were added.
func (s *Store) Learn(names ...string) (int, error) {
	if s == nil || s.Path == "" {
		return 0, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	authors, err := s.read()
	if err != nil {
		return 0, err
	}
	known := map[string]bool{}
	for _, a := range authors {
		known[norm(a.Name)] = true
		for _, al := range a.Aliases {
			known[norm(al)] = true
		}
	}
	added := 0
	for _, n := range names {
		n = strings.Join(strings.Fields(n), " ")
		if n == "" || known[norm(n)] {
			continue
		}
		known[norm(n)] = true
		authors = append(authors, Author{Name: n})
		added++
	}
	if added == 0 {
		return 0, nil
	}
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o755); err != nil {
		return 0, err
	}
	tmp := s.Path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return 0, err
	}
	w := csv.NewWriter(f)
	_ = w.Write([]string{"name", "aliases"})
	for _, a := range authors {
		_ = w.Write([]string{a.Name, strings.Join(a.Aliases, "; ")})
	}
	w.Flush()
	if err := errors.Join(w.Error(), f.Close()); err != nil {
		os.Remove(tmp)
		return 0, err
	}
	return added, os.Rename(tmp, s.Path)
}
