package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var (
	extensions = flag.String("ext", "", "comma-separated list of file extensions to count (e.g. .go,.py,.js)")
)

func main() {
	flag.Parse()

	dir := flag.Arg(0)
	if dir == "" {
		fmt.Fprintln(os.Stderr, "Usage: loc-count [options] <directory>")
		fmt.Fprintln(os.Stderr, "Options:")
		flag.PrintDefaults()
		os.Exit(1)
	}

	exts := parseExtensions(*extensions)

	counts, err := countLines(dir, exts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	type extCount struct {
		ext   string
		count int
	}

	var sorted []extCount
	total := 0
	for ext, count := range counts {
		sorted = append(sorted, extCount{ext, count})
		total += count
	}

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].ext < sorted[j].ext
	})

	for _, ec := range sorted {
		fmt.Printf("%s: %d\n", ec.ext, ec.count)
	}
	fmt.Printf("\nTotal lines of code: %d\n", total)
}

func parseExtensions(extStr string) map[string]bool {
	if extStr == "" {
		return nil
	}
	exts := make(map[string]bool)
	for _, ext := range strings.Split(extStr, ",") {
		ext = strings.TrimSpace(ext)
		if ext != "" {
			exts[ext] = true
		}
	}
	return exts
}

func countLines(root string, exts map[string]bool) (map[string]int, error) {
	counts := make(map[string]int)

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}

		if d.IsDir() {
			return nil
		}

		ext := filepath.Ext(path)
		if exts != nil && !exts[ext] {
			return nil
		}

		count, err := countFileLines(path)
		if err != nil {
			return nil
		}
		counts[ext] += count
		return nil
	})

	return counts, err
}

func countFileLines(path string) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lines := 0
	for scanner.Scan() {
		lines++
	}

	return lines, scanner.Err()
}
