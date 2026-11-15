package quotes

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStore(t *testing.T) {
	s := &Store{Path: filepath.Join(t.TempDir(), "sub", "quotes.csv")}
	if _, ok := s.Match("A.W. Tozer"); ok {
		t.Error("empty store matched")
	}
	if n, err := s.Learn("A.W. Tozer", " a.w.  tozer ", ""); err != nil || n != 1 {
		t.Fatalf("Learn = %d, %v", n, err)
	}
	if n, _ := s.Learn("a.w. tozer"); n != 0 {
		t.Error("duplicate learned")
	}
	if name, ok := s.Match("a.w.   TOZER"); !ok || name != "A.W. Tozer" {
		t.Errorf("Match = %q, %v", name, ok)
	}
	// Hand-edited alias.
	os.WriteFile(s.Path, []byte("name,aliases\nA.W. Tozer,AW Tozer; A W Tozer\nC.S. Lewis,\n"), 0o644)
	if name, ok := s.Match("AW Tozer"); !ok || name != "A.W. Tozer" {
		t.Errorf("alias Match = %q, %v", name, ok)
	}
	if n, _ := s.Learn("AW Tozer", "Corrie ten Boom"); n != 1 {
		t.Error("alias should count as known; new name should be added")
	}
	if _, ok := s.Match("Corrie ten Boom"); !ok {
		t.Error("learned name not found")
	}
	var nilStore *Store
	if _, ok := nilStore.Match("x"); ok {
		t.Error("nil store matched")
	}
}
