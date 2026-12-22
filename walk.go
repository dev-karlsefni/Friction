package main

import (
	"fmt"
	"os"
	"path/filepath"
)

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
