# dir-size

A Go utility to display directory sizes and find the largest directories.

## Usage

```bash
dir-size <directory>
```

### Options

- `-depth N` - Show results for subdirs at depth N only
- If no depth is specified, shows all directories

### Output

Directories are sorted by size (largest first) with sizes displayed in human-readable format (B, KB, MB, GB).

## Example

```bash
# Show all directories sorted by size
dir-size /path/to/directory

# Show only depth 2 subdirectories
dir-size -depth 2 /path/to/directory
```
