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
	depth      = flag.Int("depth", -1, "maximum directory depth to traverse (-1 for unlimited)")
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

	counts, err := countLines(dir, exts, *depth)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	type extCount struct {
		ext   string
		count int
	}

	dirs := make([]string, 0, len(counts))
	for d := range counts {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)

	total := 0
	for _, d := range dirs {
		fmt.Println(d)

		extMap := counts[d]
		exts := make([]extCount, 0, len(extMap))
		for ext, count := range extMap {
			exts = append(exts, extCount{ext, count})
		}
		sort.Slice(exts, func(i, j int) bool {
			return exts[i].ext < exts[j].ext
		})

		dirTotal := 0
		for _, ec := range exts {
			fmt.Printf("  %s: %d\n", ec.ext, ec.count)
			dirTotal += ec.count
		}
		fmt.Printf("  Total: %d\n\n", dirTotal)
		total += dirTotal
	}

	fmt.Printf("Total lines of code: %d\n", total)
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

func countLines(root string, exts map[string]bool, maxDepth int) (map[string]map[string]int, error) {
	counts := make(map[string]map[string]int)

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}

		relPath, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		depth := 0
		if relPath != "." {
			depth = len(strings.Split(relPath, string(filepath.Separator)))
		}

		if d.IsDir() {
			if maxDepth >= 0 && depth > maxDepth {
				return filepath.SkipDir
			}
			name := d.Name()
			if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
				return filepath.SkipDir
			}
			return nil
		}

		if maxDepth >= 0 && depth-1 > maxDepth {
			return nil
		}

		ext := filepath.Ext(path)
		if exts != nil && !exts[ext] {
			return nil
		}

		if isBinaryFile(path) {
			return nil
		}

		count, err := countFileLines(path)
		if err != nil {
			return nil
		}

		dir := filepath.Dir(relPath)
		displayDir := "./"
		if dir != "." {
			displayDir = "./" + dir + "/"
		}

		displayExt := ext
		if displayExt == "" {
			displayExt = "(no extension)"
		}

		if counts[displayDir] == nil {
			counts[displayDir] = make(map[string]int)
		}
		counts[displayDir][displayExt] += count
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

func isBinaryFile(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()

	buf := make([]byte, 512)
	n, err := file.Read(buf)
	if err != nil && err.Error() != "EOF" {
		return false
	}

	for i := 0; i < n; i++ {
		if buf[i] == 0 {
			return true
		}
	}
	return false
}
