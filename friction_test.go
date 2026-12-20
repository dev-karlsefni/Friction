package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResize(t *testing.T) {
	cases := map[int64]string{
		40:      "40 B",
		1024:    "1.0 KB",
		2900000: "2.8 MB",
	}
	for size, want := range cases {
		if got := resize(size); got != want {
			t.Errorf("resize(%d) = %q, want %q", size, got, want)
		}
	}
}

func TestWalk(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello"), 0644)
	os.MkdirAll(filepath.Join(dir, "sub"), 0755)
	os.WriteFile(filepath.Join(dir, "sub/b.txt"), []byte("hi"), 0644)

	sc := &Scanner{}
	files, err := sc.readDir(dir)

	if err != nil {
		t.Fatal(err)
	}

	if len(files) != 2 {
		t.Fatalf("want 2 files, got %d", len(files))
	}
	if sc.skipped != 0 {
		t.Fatalf("want 0 skipped, got %d", sc.skipped)
	}
}
