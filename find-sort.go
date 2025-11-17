package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// FileInfo holds information about a file or directory
type FileInfo struct {
	Path    string
	Name    string
	Size    int64
	ModTime time.Time
	IsDir   bool
	Mode    fs.FileMode
}

// Flags for command-line options
var (
	sortBy      string
	sortOrder   string
	typeFilter  string
	depth       int
	ignoreDot   bool
	sizeFormat  string
	outputStyle string
	longFormat  bool
)

func init() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] <dir> [<dir> ...]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}
	flag.StringVar(&sortBy, "sort", "mtime", "Sort key: name, size, mtime, path")
	flag.StringVar(&sortOrder, "order", "asc", "Sort order: asc, desc")
	flag.StringVar(&typeFilter, "type", "all", "Entry type: file, dir, all")
	flag.IntVar(&depth, "depth", -1, "Maximum recursion depth (-1 for unlimited, 0 for non-recursive)")
	flag.BoolVar(&ignoreDot, "ignore-dot", true, "Ignore entries starting with .")
	flag.StringVar(&sizeFormat, "size", "human", "Size format: human, integer")
	flag.StringVar(&outputStyle, "output", "path", "Output style: path, long, size")
	flag.BoolVar(&longFormat, "l", false, "Use long output format (equivalent to --output=long)")
	flag.BoolVar(&longFormat, "long", false, "Use long output format (equivalent to --output=long)")
}

func main() {
	flag.Parse()

	// If -l or --long is specified, set output style to long
	if longFormat {
		outputStyle = "long"
	}

	dirs := flag.Args()
	if len(dirs) == 0 {
		dirs = []string{"."}
	}

	// Collect all files
	var files []FileInfo
	for _, dir := range dirs {
		collected, err := walkDir(dir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error walking %s: %v\n", dir, err)
			continue
		}
		files = append(files, collected...)
	}

	// Sort files
	sortFiles(files)

	// Output files
	for _, f := range files {
		printFile(f)
	}
}

// walkDir walks a directory and collects file information
func walkDir(root string) ([]FileInfo, error) {
	var files []FileInfo

	if depth == 0 {
		// Non-recursive: only list immediate children
		entries, err := os.ReadDir(root)
		if err != nil {
			return nil, err
		}

		for _, entry := range entries {
			name := entry.Name()

			// Skip dot files/dirs if requested
			if ignoreDot && strings.HasPrefix(name, ".") {
				continue
			}

			path := filepath.Join(root, name)
			info, err := entry.Info()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error getting info for %s: %v\n", path, err)
				continue
			}

			// Filter by type
			if typeFilter == "file" && info.IsDir() {
				continue
			}
			if typeFilter == "dir" && !info.IsDir() {
				continue
			}

			files = append(files, FileInfo{
				Path:    path,
				Name:    name,
				Size:    info.Size(),
				ModTime: info.ModTime(),
				IsDir:   info.IsDir(),
				Mode:    info.Mode(),
			})
		}
	} else {
		// Recursive: walk tree with optional depth limit
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			// Skip the root directory itself
			if path == root {
				return nil
			}

			// Calculate current depth relative to root
			relPath, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			currentDepth := len(strings.Split(relPath, string(filepath.Separator)))

			// Skip if beyond max depth
			if depth > 0 && currentDepth > depth {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}

			name := d.Name()

			// Skip dot files/dirs if requested
			if ignoreDot && strings.HasPrefix(name, ".") {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}

			info, err := d.Info()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error getting info for %s: %v\n", path, err)
				return nil
			}

			// Filter by type
			if typeFilter == "file" && info.IsDir() {
				return nil
			}
			if typeFilter == "dir" && !info.IsDir() {
				return nil
			}

			files = append(files, FileInfo{
				Path:    path,
				Name:    name,
				Size:    info.Size(),
				ModTime: info.ModTime(),
				IsDir:   info.IsDir(),
				Mode:    info.Mode(),
			})

			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	return files, nil
}

// sortFiles sorts the file list based on the selected sort key and order
func sortFiles(files []FileInfo) {
	ascending := sortOrder == "asc"

	switch sortBy {
	case "name":
		sort.Slice(files, func(i, j int) bool {
			if ascending {
				return files[i].Name < files[j].Name
			}
			return files[i].Name > files[j].Name
		})
	case "size":
		sort.Slice(files, func(i, j int) bool {
			if ascending {
				return files[i].Size < files[j].Size
			}
			return files[i].Size > files[j].Size
		})
	case "mtime":
		sort.Slice(files, func(i, j int) bool {
			if ascending {
				return files[i].ModTime.Before(files[j].ModTime)
			}
			return files[i].ModTime.After(files[j].ModTime)
		})
	case "path":
		sort.Slice(files, func(i, j int) bool {
			if ascending {
				return files[i].Path < files[j].Path
			}
			return files[i].Path > files[j].Path
		})
	default:
		fmt.Fprintf(os.Stderr, "Unknown sort key: %s (using mtime)\n", sortBy)
		sort.Slice(files, func(i, j int) bool {
			if ascending {
				return files[i].ModTime.Before(files[j].ModTime)
			}
			return files[i].ModTime.After(files[j].ModTime)
		})
	}
}

// formatSize formats a size in bytes to human-readable format
func formatSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	units := []string{"KB", "MB", "GB", "TB", "PB"}
	return fmt.Sprintf("%.1f %s", float64(size)/float64(div), units[exp])
}

// printFile outputs file information based on the output style
func printFile(f FileInfo) {
	switch outputStyle {
	case "path":
		fmt.Println(f.Path)
	case "size":
		if sizeFormat == "human" {
			fmt.Printf("%10s  %s\n", formatSize(f.Size), f.Path)
		} else {
			fmt.Printf("%10d  %s\n", f.Size, f.Path)
		}
	case "long":
		typeChar := "-"
		if f.IsDir {
			typeChar = "d"
		}
		if sizeFormat == "human" {
			fmt.Printf("%s%s  %10s  %s  %s\n",
				typeChar,
				f.Mode.Perm().String(),
				formatSize(f.Size),
				f.ModTime.Format("2006-01-02 15:04:05"),
				f.Path,
			)
		} else {
			fmt.Printf("%s%s  %10d  %s  %s\n",
				typeChar,
				f.Mode.Perm().String(),
				f.Size,
				f.ModTime.Format("2006-01-02 15:04:05"),
				f.Path,
			)
		}
	default:
		fmt.Println(f.Path)
	}
}
