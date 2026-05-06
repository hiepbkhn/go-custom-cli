# Go Custom CLI

A collection of custom command-line tools written in Go.

## Building

```bash
cd loc-count && go build -o loc-count
```

## Tools

### loc-count

A tool to count lines of code in a directory, organized by file extension and subdirectory.

**Usage:**
```bash
./loc-count/loc-count [options] <directory>
```

**Options:**
- `-ext`: Comma-separated list of file extensions to count (e.g., `.go,.py,.js`). If not specified, counts all files.
- `-depth`: Maximum directory depth to traverse (-1 for unlimited, default: -1).

**Example:**
```bash
./loc-count/loc-count -ext=.go ./myproject
```

**Output:**
```
./
  .go: 150
  Total: 150

subdir/
  .go: 75
  Total: 75

Total lines of code: 225
```
