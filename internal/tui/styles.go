package tui

import "github.com/charmbracelet/lipgloss"

var colors map[string]lipgloss.Style

const Header = `┌──────────┬─────────────────────────────┐
│ ┏┳┓┓     │                             │
│  ┃ ┣┓┏┓╋ │ Aplicación CLI minimalista  │
│  ┻ ┛┗┗┛┗ │ para practicar mecanografía │
└──────────┴─────────────────────────────┘`

func init() {
	colors = map[string]lipgloss.Style{
		"correct":   lipgloss.NewStyle().Foreground(lipgloss.Color("10")),
		"incorrect": lipgloss.NewStyle().Foreground(lipgloss.Color("9")),
		"pending":   lipgloss.NewStyle().Foreground(lipgloss.Color("7")),
		"cursor":    lipgloss.NewStyle().Background(lipgloss.Color("8")),
		"stats":     lipgloss.NewStyle().Foreground(lipgloss.Color("13")),
		"error":     lipgloss.NewStyle().Foreground(lipgloss.Color("1")),
	}
}

func Style(name string) lipgloss.Style {
	if val, ok := colors[name]; ok {
		return val
	}

	return lipgloss.NewStyle()
}
