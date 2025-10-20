# Find And Sort

This program walks files and directories and sorts them by date, size,
name or path.  The purpose of this tool is to avoid the need to pipe
`find` to `sort`, by doing the sort directly in memory.

## Usage

```
find-sort [options] <dir> [<dir> ...]
```

### Options

- `-ignore-dot` - Ignore entries starting with . (default: true)
- `-order string` - Sort order: asc, desc (default: asc)
- `-output string` - Output style: path, detailed, size (default: path)
- `-r` - Recurse into subdirectories
- `-readable-size` - Display sizes in human-readable format (KB, MB, GB)
- `-sort string` - Sort key: name, size, mtime, path (default: mtime)
- `-type string` - Entry type: file, dir, all (default: all)

### Examples

```bash
# Find the last modified file in the current directory
./find-sort | tail -1

# Find the last modified file in the current directory and its descendant
./find-sort -r | tail -1

# Find the last modified file in the last 10 modified directories
./find-sort -r $(find-sort --type=dirs | tail -10) | tail -1

# Recursively list all files sorted by size (largest first)
./find-sort -r --sort=size --order=desc .

# Show detailed output with human-readable sizes
./find-sort --output=detailed --readable-size .

# List only directories, sorted by name
./find-sort --type=dir --sort=name .

# Include hidden files/directories
./find-sort --ignore-dot=false .
```
