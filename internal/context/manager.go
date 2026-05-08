// Package context manages the set of files added to the AI conversation context.
package context

import (
	"fmt"
	"strings"

	"github.com/bugrapc/akcode/internal/files"
)

// Manager tracks which files are included in the AI context and assembles
// the system-level file content block sent with every request.
type Manager struct {
	root    string
	added   []string          // ordered list of added relative paths
	content map[string]string // path -> file content cache
}

// New creates a Manager rooted at the given directory.
func New(root string) *Manager {
	return &Manager{
		root:    root,
		content: make(map[string]string),
	}
}

// Add includes a file in the context. Returns an error if unreadable.
func (m *Manager) Add(rel string) error {
	// Avoid duplicates
	for _, p := range m.added {
		if p == rel {
			return nil
		}
	}

	content, err := files.ReadFile(m.root, rel)
	if err != nil {
		return err
	}

	m.added = append(m.added, rel)
	m.content[rel] = content
	return nil
}

// Remove removes a file from the context.
func (m *Manager) Remove(rel string) {
	for i, p := range m.added {
		if p == rel {
			m.added = append(m.added[:i], m.added[i+1:]...)
			delete(m.content, rel)
			return
		}
	}
}

// Clear removes all files from the context.
func (m *Manager) Clear() {
	m.added = nil
	m.content = make(map[string]string)
}

// Files returns the list of added file paths.
func (m *Manager) Files() []string {
	result := make([]string, len(m.added))
	copy(result, m.added)
	return result
}

// Has reports whether a file is in the context.
func (m *Manager) Has(rel string) bool {
	for _, p := range m.added {
		if p == rel {
			return true
		}
	}
	return false
}

// SystemBlock returns a formatted string to append to the system prompt,
// containing all file contents wrapped in XML-like tags that most LLMs understand.
func (m *Manager) SystemBlock() string {
	if len(m.added) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("\n\n## Files in context\n\n")

	for _, rel := range m.added {
		content := m.content[rel]
		ext := fileExt(rel)
		sb.WriteString(fmt.Sprintf("### %s\n```%s\n%s\n```\n\n", rel, ext, content))
	}

	return sb.String()
}

// Refresh re-reads all cached file contents from disk.
func (m *Manager) Refresh() {
	for _, rel := range m.added {
		if content, err := files.ReadFile(m.root, rel); err == nil {
			m.content[rel] = content
		}
	}
}

// ApproxTokens returns a rough token estimate (chars / 4) for the context block.
func (m *Manager) ApproxTokens() int {
	total := 0
	for _, c := range m.content {
		total += len(c)
	}
	return total / 4
}

func fileExt(path string) string {
	parts := strings.Split(path, ".")
	if len(parts) < 2 {
		return ""
	}
	return parts[len(parts)-1]
}
