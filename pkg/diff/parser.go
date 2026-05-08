// Package diff parses AI-generated Search/Replace blocks and unified diffs
// from a text response, ready to be applied by the editor/patcher.
package diff

import (
	"strings"
)

// Block represents a single Search/Replace change to be applied to a file.
type Block struct {
	// File is the target filename, if explicitly declared (optional).
	File   string
	Search string
	Replace string
}

// ParseBlocks extracts all Search/Replace blocks from an AI response.
// It understands two syntaxes produced by LLMs:
//
//  1. Aider-style:
//     <<<<<<< SEARCH
//     <search>
//     =======
//     <replace>
//     >>>>>>> REPLACE
//
//  2. Fenced code block with optional filename comment:
//     ```search-replace
//     // filename: main.go   (optional)
//     <<<<<<< SEARCH
//     ...
func ParseBlocks(response string) []Block {
	var blocks []Block

	// Normalise line endings
	response = strings.ReplaceAll(response, "\r\n", "\n")
	lines := strings.Split(response, "\n")

	const (
		stateIdle    = iota
		stateSearch
		stateReplace
	)

	state := stateIdle
	var currentFile, searchBuf, replaceBuf strings.Builder

	flush := func() {
		s := strings.TrimRight(searchBuf.String(), "\n")
		r := strings.TrimRight(replaceBuf.String(), "\n")
		blocks = append(blocks, Block{
			File:    strings.TrimSpace(currentFile.String()),
			Search:  s,
			Replace: r,
		})
		searchBuf.Reset()
		replaceBuf.Reset()
		currentFile.Reset()
	}

	for _, line := range lines {
		stripped := strings.TrimSpace(line)

		switch state {
		case stateIdle:
			if isSearchMarker(stripped) {
				state = stateSearch
			} else if strings.HasPrefix(stripped, "// filename:") ||
				strings.HasPrefix(stripped, "# filename:") {
				// Capture optional filename hint before the block
				fname := strings.TrimSpace(
					strings.TrimPrefix(
						strings.TrimPrefix(stripped, "// filename:"),
						"# filename:"))
				currentFile.WriteString(fname)
			}

		case stateSearch:
			if isSeparatorMarker(stripped) {
				state = stateReplace
			} else {
				searchBuf.WriteString(line + "\n")
			}

		case stateReplace:
			if isReplaceMarker(stripped) {
				flush()
				state = stateIdle
			} else {
				replaceBuf.WriteString(line + "\n")
			}
		}
	}

	return blocks
}

// ExtractFilename tries to find a filename hint from lines near a block.
// It looks for patterns like "In `main.go`:" or "**main.go**".
func ExtractFilename(context string) string {
	for _, line := range strings.Split(context, "\n") {
		line = strings.TrimSpace(line)
		// Pattern: `filename.ext`:
		if strings.HasPrefix(line, "`") && strings.Contains(line, "`") {
			start := strings.Index(line, "`") + 1
			end := strings.Index(line[start:], "`")
			if end > 0 {
				candidate := line[start : start+end]
				if looksLikeFilename(candidate) {
					return candidate
				}
			}
		}
		// Pattern: **filename.ext**
		if strings.HasPrefix(line, "**") && strings.Contains(line[2:], "**") {
			inner := strings.TrimPrefix(line, "**")
			inner = strings.SplitN(inner, "**", 2)[0]
			if looksLikeFilename(inner) {
				return inner
			}
		}
	}
	return ""
}

func looksLikeFilename(s string) bool {
	return strings.Contains(s, ".") && !strings.Contains(s, " ")
}

func isSearchMarker(s string) bool {
	return s == "<<<<<<< SEARCH" || s == "<<<<<<<SEARCH" || s == "<<<<<<< search"
}

func isSeparatorMarker(s string) bool {
	return s == "=======" || s == "==="
}

func isReplaceMarker(s string) bool {
	return s == ">>>>>>> REPLACE" || s == ">>>>>>>REPLACE" || s == ">>>>>>> replace"
}
