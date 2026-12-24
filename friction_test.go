package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResize(t *testing.T) {

	cases := []struct {
		name string
		in   int64
		want string
	}{
		{"Bytes", 16, "16 B"},
		{"Exactly 1 Kilobyte", 1024, "1.0 KB"},
		{"Rounding", 16777216, "16.0 MB"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := resize(c.in); got != c.want {
				t.Errorf("resize(%d) = %q, want %q", c.in, got, c.want)
			}
		})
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

func TestRun(t *testing.T) {

	t.Run("no args", func(t *testing.T) {

		var out, terr bytes.Buffer
		if code := run(nil, &out, &terr); code != 2 {
			t.Fatalf("want 2, got %d", code)
		}
		if terr.Len() == 0 {
			t.Fatal("want a usage message on stderr")
		}
		if out.Len() != 0 {
			t.Fatal("want nothing on stdout")
		}

	})

	tempdir := t.TempDir()

	os.WriteFile(filepath.Join(tempdir, "aa.txt"), []byte("Hello"), 0644)
	os.WriteFile(filepath.Join(tempdir, "bb.txt"), []byte("Stranger"), 0644)
	os.WriteFile(filepath.Join(tempdir, "cc.txt"), []byte("Hi"), 0644)

	testFile := filepath.Join(tempdir, "wassup.txt")
	os.WriteFile(testFile, []byte("hwu?"), 0644)

	cases := []struct {
		name     string
		argument []string
		contains []string
		missing  []string
		want     int
	}{
		{"missing path", []string{`C:\I\Love\You`}, nil, nil, 1},
		{"not a directory", []string{testFile}, nil, nil, 1},
		{"negative number", []string{"-n", "-1", tempdir}, nil, nil, 2},
		{"all working", []string{"-n", "2", tempdir}, []string{"aa.txt", "bb.txt"}, []string{"cc.txt"}, 0},
		{"zero n", []string{"-n", "0", tempdir}, nil, []string{"aa.txt", "bb.txt", "cc.txt"}, 0},
		{"n bigger than count", []string{"-n", "99", tempdir}, []string{"aa.txt", "bb.txt", "cc.txt"}, nil, 0},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {

			var out, terr bytes.Buffer
			if got := run(c.argument, &out, &terr); got != c.want {
				t.Fatalf("want %d, got %d", c.want, got)
			}

			for _, want := range c.contains {

				if !strings.Contains(out.String(), want) {
					t.Errorf("stdout missing %q\noutput:\n%s", want, out.String())
				}
			}

			for _, bad := range c.missing {

				if strings.Contains(out.String(), bad) {
					t.Errorf("stdout should not contain %q\noutput:\n%s", bad, out.String())
				}
			}
		})
	}

}
