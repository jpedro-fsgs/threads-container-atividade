package tui

import "github.com/charmbracelet/lipgloss"

var (
	colorBg       = lipgloss.Color("#1e1e2e")
	colorFg       = lipgloss.Color("#cdd6f4")
	colorGreen    = lipgloss.Color("#a6e3a1")
	colorRed      = lipgloss.Color("#f38ba8")
	colorBlue     = lipgloss.Color("#89b4fa")
	colorYellow   = lipgloss.Color("#f9e2af")
	colorSubtext  = lipgloss.Color("#7f849c")
	colorSurface  = lipgloss.Color("#313244")

	styleBase = lipgloss.NewStyle().
		Foreground(colorFg).
		Padding(0, 1)

	styleHeader = styleBase.
		Bold(true).
		Foreground(colorBlue).
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(colorSurface).
		MarginBottom(1)

	stylePanel = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorSurface).
		Padding(0, 1)

	styleMetricName  = lipgloss.NewStyle().Foreground(colorSubtext)
	styleMetricValue = lipgloss.NewStyle().Foreground(colorGreen).Bold(true)
	
	styleThreadReader = lipgloss.NewStyle().Foreground(colorBlue)
	styleThreadWriter = lipgloss.NewStyle().Foreground(colorRed)
	styleThreadWait   = lipgloss.NewStyle().Foreground(colorYellow)
	
	styleProgressBarFull  = lipgloss.NewStyle().Foreground(colorGreen)
	styleProgressBarEmpty = lipgloss.NewStyle().Foreground(colorSurface)
	
	styleLogTime = lipgloss.NewStyle().Foreground(colorSubtext)
	styleLogMsg  = lipgloss.NewStyle().Foreground(colorFg)
)
