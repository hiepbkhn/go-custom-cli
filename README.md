# Go Custom CLI

A collection of custom command-line tools written in Go.

## Building

```bash
# loc-count
cd loc-count && go build -o loc-count

# mem-info
cd mem-info && go build -o mem-info

# dir-size
cd dir-size && go build -o dir-size

# proc-info
cd proc-info && go build -o proc-info

# nvidia-gpu
cd nvidia-gpu && go build -o gpu-info
```

## Tools

### loc-count

A tool to count lines of code in a directory, organized by file extension and subdirectory.

**Usage:**
```bash
./loc-count [options] <directory>
```

**Options:**
- `-ext`: Comma-separated list of file extensions to count (e.g., `.go,.py,.js`). If not specified, counts all files.
- `-depth`: Maximum directory depth to traverse (-1 for unlimited, default: -1).

**Example:**
```bash
./loc-count -ext=.go ./myproject
```

---

### mem-info

A tool to measure memory bandwidth performance and display RAM device information.

**Usage:**
```bash
./mem-info [options]
```

**Options:**
- `-device`: Show RAM device info from DMI/SMBIOS
- `-size`: Buffer size in MB for benchmarking (default: 1024)
- `-iter`: Number of iterations per benchmark (default: 3)

**Example:**
```bash
./mem-info -size=2048 -iter=5
./mem-info -device
```

---

### dir-size

A tool to display directory sizes sorted by size in descending order.

**Usage:**
```bash
./dir-size [options] <directory>
```

**Options:**
- `-depth`: Show results for subdirs at depth only (-1 for unlimited, default: -1)

**Example:**
```bash
./dir-size -depth=2 /path/to/dir
```

---

### proc-info

A tool to display running processes with their memory usage in a tree structure.

**Usage:**
```bash
./proc-info [options]
```

**Options:**
- `-compact`: Sum child RAM to parent and hide children (default: true)

**Example:**
```bash
./proc-info
./proc-info -compact=false
```

---

### gpu-info (nvidia-gpu)

A tool to display NVIDIA GPU information using nvidia-smi.

**Usage:**
```bash
./gpu-info
```

**Note:** Requires NVIDIA drivers and nvidia-smi to be installed.
