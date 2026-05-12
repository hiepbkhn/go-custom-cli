package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
)

func main() {
	depth := flag.Int("depth", -1, "Show results for subdirs at depth only")
	flag.Parse()

	if len(flag.Args()) < 1 {
		fmt.Println("Usage: dir-size [-depth N] <directory>")
		os.Exit(1)
	}

	rootDir := flag.Args()[0]

	dirs, err := getDirSizes(rootDir, *depth)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	sort.Slice(dirs, func(i, j int) bool {
		return dirs[i].size > dirs[j].size
	})

	for _, d := range dirs {
		fmt.Printf("%-10s %s\n", formatSize(d.size), d.path)
	}
}

type dirInfo struct {
	path string
	size int64
}

func getDirSizes(root string, depth int) ([]dirInfo, error) {
	var dirs []dirInfo

	baseDepth := strings.Count(root, string(os.PathSeparator))

	err := walkDirs(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			currentDepth := strings.Count(path, string(os.PathSeparator)) - baseDepth
			if depth == -1 || currentDepth == depth {
				size, err := getDirectorySize(path)
				if err != nil {
					return err
				}
				dirs = append(dirs, dirInfo{path: path, size: size})
			}
		}
		return nil
	})

	return dirs, err
}

func getDirectorySize(path string) (int64, error) {
	var size int64

	err := walkDirs(path, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})

	return size, err
}

func walkDirs(root string, fn walkFunc) error {
	return walkDirsImpl(root, fn, make(map[string]bool), 0)
}

func walkDirsImpl(root string, fn walkFunc, visited map[string]bool, depth int) error {
	info, err := os.Lstat(root)
	if err != nil {
		return err
	}

	if err := fn(root, info, nil); err != nil {
		return err
	}

	if !info.IsDir() {
		return nil
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.Name() == "." || entry.Name() == ".." {
			continue
		}

		path := root + string(os.PathSeparator) + entry.Name()

		if entry.IsDir() {
			if visited[path] {
				continue
			}
			visited[path] = true

			if err := walkDirsImpl(path, fn, visited, depth+1); err != nil {
				return err
			}
		} else {
			info, err := os.Lstat(path)
			if err != nil {
				continue
			}
			if err := fn(path, info, nil); err != nil {
				return err
			}
		}
	}

	return nil
}

type walkFunc func(path string, info os.FileInfo, err error) error

func formatSize(size int64) string {
	if size < 1024 {
		return fmt.Sprintf("%d B", size)
	}
	if size < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(size)/1024)
	}
	if size < 1024*1024*1024 {
		return fmt.Sprintf("%.1f MB", float64(size)/(1024*1024))
	}
	return fmt.Sprintf("%.1f GB", float64(size)/(1024*1024*1024))
}
