# Go Custom CLI

A collection of custom command-line tools written in Go.

## Tools

### loc-count

A tool to count lines of code in a directory, organized by file extension.

**Usage:**
```bash
./loc-count/loc-count [options] <directory>
```

**Options:**
- `-ext`: Comma-separated list of file extensions to count (e.g., `.go,.py,.js`). If not specified, counts all files.

**Example:**
```bash
./loc-count/loc-count -ext=.go ./myproject
```

**Output:**
```
.go: 150
.py: 75

Total lines of code: 225
```
