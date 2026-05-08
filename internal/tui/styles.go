// Package tui provides the terminal UI for Akcode.
// styles.go defines the complete Lipgloss design system.
package tui

import "github.com/charmbracelet/lipgloss"

// ── Colour Palette ────────────────────────────────────────────────────────────
// A premium dark-mode palette with deep indigo/violet accents.

var (
	colorBg        = lipgloss.Color("#0D0F14") // near-black canvas
	colorSurface   = lipgloss.Color("#141720") // panel background
	colorBorder    = lipgloss.Color("#2A2D3E") // subtle border
	colorBorderAct = lipgloss.Color("#6C63FF") // active / focused border (violet)
	colorAccent    = lipgloss.Color("#6C63FF") // primary accent (violet)
	colorAccent2   = lipgloss.Color("#00D9C0") // secondary accent (teal)
	colorMuted     = lipgloss.Color("#4A4D5E") // muted text
	colorSubtle    = lipgloss.Color("#7E8196") // secondary text
	colorText      = lipgloss.Color("#E2E4EE") // primary text
	colorTextBold  = lipgloss.Color("#FFFFFF") // emphasis text
	colorSuccess   = lipgloss.Color("#3DDC97") // green
	colorWarning   = lipgloss.Color("#FFB84D") // amber
	colorError     = lipgloss.Color("#FF5370") // red
	colorUser      = lipgloss.Color("#00D9C0") // user message label
	colorAI        = lipgloss.Color("#6C63FF") // AI message label
)

// ── Base Styles ───────────────────────────────────────────────────────────────

// AppStyle wraps the entire application.
var AppStyle = lipgloss.NewStyle().
	Background(colorBg)

// PanelStyle is the base for all panels (sidebar, chat).
var PanelStyle = lipgloss.NewStyle().
	Background(colorSurface)

// BorderedPanel adds a single-pixel border.
func BorderedPanel(active bool) lipgloss.Style {
	color := colorBorder
	if active {
		color = colorBorderAct
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(color).
		Background(colorSurface)
}

// ── Header ────────────────────────────────────────────────────────────────────

var HeaderStyle = lipgloss.NewStyle().
	Background(colorSurface).
	Foreground(colorTextBold).
	Bold(true).
	PaddingLeft(2).
	PaddingRight(2)

var HeaderAccentStyle = lipgloss.NewStyle().
	Foreground(colorAccent).
	Bold(true)

var HeaderDimStyle = lipgloss.NewStyle().
	Foreground(colorMuted)

// ── Sidebar ───────────────────────────────────────────────────────────────────

var SidebarTitleStyle = lipgloss.NewStyle().
	Foreground(colorAccent).
	Bold(true).
	PaddingLeft(1)

var FileItemStyle = lipgloss.NewStyle().
	Foreground(colorText).
	PaddingLeft(2)

var FileItemSelectedStyle = lipgloss.NewStyle().
	Foreground(colorTextBold).
	Background(lipgloss.Color("#1E2235")).
	PaddingLeft(1).
	Border(lipgloss.ThickBorder(), false, false, false, true).
	BorderForeground(colorAccent)

var FileItemContextStyle = lipgloss.NewStyle().
	Foreground(colorAccent2).
	PaddingLeft(2)

var ContextBadge = lipgloss.NewStyle().
	Foreground(colorBg).
	Background(colorAccent2).
	PaddingLeft(1).
	PaddingRight(1).
	Bold(true)

// ── Chat ──────────────────────────────────────────────────────────────────────

var ChatUserLabel = lipgloss.NewStyle().
	Foreground(colorUser).
	Bold(true)

var ChatAILabel = lipgloss.NewStyle().
	Foreground(colorAI).
	Bold(true)

var ChatUserMsg = lipgloss.NewStyle().
	Foreground(colorText)

var ChatAIMsg = lipgloss.NewStyle().
	Foreground(colorText)

var ChatCodeBlock = lipgloss.NewStyle().
	Foreground(colorAccent2).
	Background(lipgloss.Color("#11141E")).
	PaddingLeft(1).
	PaddingRight(1)

var ChatDivider = lipgloss.NewStyle().
	Foreground(colorBorder)

var ChatSystemMsg = lipgloss.NewStyle().
	Foreground(colorMuted).
	Italic(true).
	PaddingLeft(1)

// ── Input ─────────────────────────────────────────────────────────────────────

var InputBorderStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(colorBorderAct).
	PaddingLeft(1).
	PaddingRight(1)

var InputPromptStyle = lipgloss.NewStyle().
	Foreground(colorAccent).
	Bold(true)

// ── Status Bar ────────────────────────────────────────────────────────────────

var StatusBarStyle = lipgloss.NewStyle().
	Background(colorSurface).
	Foreground(colorSubtle).
	PaddingLeft(1).
	PaddingRight(1)

var StatusKeyStyle = lipgloss.NewStyle().
	Foreground(colorBg).
	Background(colorMuted).
	PaddingLeft(1).
	PaddingRight(1).
	Bold(true)

var StatusValueStyle = lipgloss.NewStyle().
	Foreground(colorSubtle)

var StatusSuccessStyle = lipgloss.NewStyle().
	Foreground(colorSuccess).
	Bold(true)

var StatusErrorStyle = lipgloss.NewStyle().
	Foreground(colorError).
	Bold(true)

var StatusSpinnerStyle = lipgloss.NewStyle().
	Foreground(colorAccent)

// ── Helpers ───────────────────────────────────────────────────────────────────

// Truncate cuts a string to maxWidth runes, appending "…" if needed.
func Truncate(s string, maxWidth int) string {
	runes := []rune(s)
	if len(runes) <= maxWidth {
		return s
	}
	if maxWidth <= 1 {
		return "…"
	}
	return string(runes[:maxWidth-1]) + "…"
}
