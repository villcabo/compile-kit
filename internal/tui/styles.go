package tui

import "github.com/charmbracelet/lipgloss"

// Color palette
var (
	ColorSuccess = lipgloss.Color("#A3E635") // green
	ColorError   = lipgloss.Color("#F87171") // red
	ColorWarning = lipgloss.Color("#FACC15") // yellow
	ColorInfo    = lipgloss.Color("#60A5FA") // blue
	ColorDim     = lipgloss.Color("#6B7280") // gray
)

// Style definitions
var (
	StyleSuccess = lipgloss.NewStyle().Foreground(ColorSuccess).Bold(true)
	StyleError   = lipgloss.NewStyle().Foreground(ColorError).Bold(true)
	StyleWarning = lipgloss.NewStyle().Foreground(ColorWarning)
	StyleInfo    = lipgloss.NewStyle().Foreground(ColorInfo)
	StyleDim     = lipgloss.NewStyle().Foreground(ColorDim)
	StyleBold    = lipgloss.NewStyle().Bold(true)
)
