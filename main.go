package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"text/tabwriter"
)

type Entries struct {
	size int64
	path string
}

type Scanner struct {
	skipped int
}

func main() {

	n := flag.Int("n", 10, "How many files to show.")
	flag.Parse()

	dir := flag.Arg(0)

	if dir == "" {
		fmt.Fprintln(os.Stderr, "Usage: Friction [-n N] <dir>")
		os.Exit(2)
	}

	fileInfo, statError := os.Stat(dir)

	if statError != nil {
		fmt.Fprintf(os.Stderr, "Friction: %v\n", statError)
		os.Exit(1)
	}

	if !fileInfo.IsDir() {
		fmt.Fprintf(os.Stderr, "Friction: %s is not a directory\n", dir)
		os.Exit(1)
	}

	sc := &Scanner{}
	files, err := sc.readDir(dir)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Friction: %v\n", err)
		os.Exit(1)
	}

	sort.Slice(files, func(i, j int) bool {

		if files[i].size == files[j].size {
			return files[i].path < files[j].path
		}

		return files[i].size > files[j].size
	})

	if len(files) > *n {
		files = files[:*n]
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "\nSIZE\tPATH")
	for _, f := range files {
		fmt.Fprintf(w, "%v\t%s\n", resize(f.size), f.path)
	}
	w.Flush()
	fmt.Println()

	if sc.skipped > 0 {
		fmt.Fprintf(os.Stderr, "Friction: %d Folders Skipped, Results Incomplete\n", sc.skipped)
		os.Exit(1)
	}
}

func resize(s int64) string {
	const unit = 1024
	if s < unit {
		return fmt.Sprintf("%d B", s)
	}
	div, exp := int64(unit), 0
	for n := s / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(s)/float64(div), "KMGTPE"[exp])
}

func (s *Scanner) readDir(dir string) ([]Entries, error) {

	fileEntry, dirError := os.ReadDir(dir)

	if dirError != nil {
		s.skipped++
		return nil, dirError
	}

	var files []Entries

	for _, filEnt := range fileEntry {

		filePaths := filepath.Join(dir, filEnt.Name())

		if filEnt.IsDir() {

			sub, err := s.readDir(filePaths)

			if err != nil {
				fmt.Fprintf(os.Stderr, "Friction: %v\n", err)
				continue
			}

			files = append(files, sub...)
			continue
		}

		info, err := filEnt.Info()

		if err != nil {
			fmt.Fprintf(os.Stderr, "Friction: %v\n", err)
			continue
		}

		files = append(files, Entries{size: info.Size(), path: filePaths})
	}

	return files, nil
}
