// Package editor applies Search/Replace patches to files on disk.
package editor

import (
	"fmt"
	"os"
	"strings"

	"github.com/bugrapc/akcode/pkg/diff"
)

// Result describes the outcome of applying one patch block.
type Result struct {
	File    string
	Applied bool
	Error   error
}

// ApplyBlocks applies a slice of diff.Block changes to the filesystem.
// Each block's File field must point to a valid path (relative to cwd).
func ApplyBlocks(blocks []diff.Block, defaultFile string) []Result {
	results := make([]Result, 0, len(blocks))

	for _, block := range blocks {
		target := block.File
		if target == "" {
			target = defaultFile
		}
		if target == "" {
			results = append(results, Result{
				File:  "(unknown)",
				Error: fmt.Errorf("no target file specified for block"),
			})
			continue
		}

		res := applyBlock(target, block)
		results = append(results, res)
	}

	return results
}

// applyBlock applies a single Search/Replace block to the given file.
func applyBlock(path string, block diff.Block) Result {
	// If SEARCH is empty, treat as a new file creation.
	if strings.TrimSpace(block.Search) == "" {
		if err := os.WriteFile(path, []byte(block.Replace), 0644); err != nil {
			return Result{File: path, Error: fmt.Errorf("create file: %w", err)}
		}
		return Result{File: path, Applied: true}
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return Result{File: path, Error: fmt.Errorf("read file: %w", err)}
	}

	original := string(content)

	// Exact string match first
	if !strings.Contains(original, block.Search) {
		// Try with normalized whitespace as a fallback hint
		return Result{
			File: path,
			Error: fmt.Errorf(
				"SEARCH block not found in %s\n  hint: check exact whitespace/indentation", path),
		}
	}

	// Replace first occurrence only (safer than ReplaceAll)
	updated := strings.Replace(original, block.Search, block.Replace, 1)

	if err := os.WriteFile(path, []byte(updated), 0644); err != nil {
		return Result{File: path, Error: fmt.Errorf("write file: %w", err)}
	}

	return Result{File: path, Applied: true}
}

// FormatResults formats patch results into a human-readable string.
func FormatResults(results []Result) string {
	var sb strings.Builder
	for _, r := range results {
		if r.Error != nil {
			sb.WriteString(fmt.Sprintf("  ✗ %s — %v\n", r.File, r.Error))
		} else {
			sb.WriteString(fmt.Sprintf("  ✓ %s — applied\n", r.File))
		}
	}
	return sb.String()
}
