// Package files provides filesystem utilities for scanning and reading
// source files in the working directory.
package files

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Entry represents a file found in the working directory.
type Entry struct {
	Path  string // Relative path from cwd
	Size  int64
	IsDir bool
}

// ignoredDirs contains directories to skip during scanning.
var ignoredDirs = map[string]bool{
	".git": true, ".svn": true, "node_modules": true,
	"vendor": true, ".idea": true, ".vscode": true,
	"__pycache__": true, ".cache": true, "dist": true,
	"build": true, "target": true, ".next": true,
}

// ignoredExts contains file extensions to skip.
var ignoredExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true,
	".ico": true, ".svg": true, ".woff": true, ".woff2": true,
	".ttf": true, ".eot": true, ".mp4": true, ".mp3": true,
	".zip": true, ".tar": true, ".gz": true, ".bin": true,
	".exe": true, ".dll": true, ".so": true, ".dylib": true,
}

// Scan returns all non-ignored files under root, sorted alphabetically.
func Scan(root string) ([]Entry, error) {
	var entries []Entry

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable entries
		}

		name := d.Name()

		// Skip hidden dirs and known noise dirs
		if d.IsDir() {
			if strings.HasPrefix(name, ".") || ignoredDirs[name] {
				return filepath.SkipDir
			}
			return nil
		}

		// Skip hidden files and ignored extensions
		if strings.HasPrefix(name, ".") {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(name))
		if ignoredExts[ext] {
			return nil
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}

		info, _ := d.Info()
		size := int64(0)
		if info != nil {
			size = info.Size()
		}

		entries = append(entries, Entry{Path: rel, Size: size})
		return nil
	})

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Path < entries[j].Path
	})

	return entries, err
}

// ReadFile reads and returns the content of a file relative to root.
// Returns an error if the file is too large (>500 KB) to avoid bloating the context.
func ReadFile(root, rel string) (string, error) {
	const maxSize = 500 * 1024 // 500 KB

	full := filepath.Join(root, rel)
	info, err := os.Stat(full)
	if err != nil {
		return "", err
	}
	if info.Size() > maxSize {
		return "", &FileTooLargeError{Path: rel, Size: info.Size()}
	}

	data, err := os.ReadFile(full)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// FileTooLargeError is returned when a file exceeds the size limit.
type FileTooLargeError struct {
	Path string
	Size int64
}

func (e *FileTooLargeError) Error() string {
	return fmt.Sprintf("%s is too large (%d bytes) to add to context", e.Path, e.Size)
}
