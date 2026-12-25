package main

import (
	"flag"
	"fmt"
	"io"
	"os"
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
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {

	fs := flag.NewFlagSet("friction", flag.ContinueOnError)
	fs.SetOutput(stderr)

	n := fs.Int("n", 10, "How many files to show.")

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	if *n < 0 {
		fmt.Fprintf(stderr, "Friction: -n must be 0 or greater.\n")
		return 2
	}

	dir := fs.Arg(0)

	if dir == "" {
		fmt.Fprintln(stderr, "Usage: friction [-n N] <dir>")
		return 2
	}

	fileInfo, statError := os.Stat(dir)

	if statError != nil {
		fmt.Fprintf(stderr, "Friction: %v\n", statError)
		return 1
	}

	if !fileInfo.IsDir() {
		fmt.Fprintf(stderr, "Friction: %s is not a directory\n", dir)
		return 1
	}

	sc := &Scanner{}
	files, err := sc.readDir(dir)

	if err != nil {
		fmt.Fprintf(stderr, "Friction: %v\n", err)
		return 1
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

	w := tabwriter.NewWriter(stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "\nSIZE\tPATH")
	for _, f := range files {
		fmt.Fprintf(w, "%v\t%s\n", resize(f.size), f.path)
	}
	w.Flush()
	fmt.Println()

	if sc.skipped > 0 {
		fmt.Fprintf(stderr, "Friction: %d Folders Skipped, Results Incomplete\n", sc.skipped)
		return 1
	}

	return 0
}
