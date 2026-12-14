package ui

import "github.com/charmbracelet/lipgloss"

var (
	styleActiveTab = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("12")).
			Padding(0, 1)

	styleInactiveTab = lipgloss.NewStyle().
				Foreground(lipgloss.Color("8")).
				Padding(0, 1)

	styleTabBar = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(lipgloss.Color("8"))

	styleTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("12"))

	styleSelected = lipgloss.NewStyle().
			Foreground(lipgloss.Color("0")).
			Background(lipgloss.Color("12"))

	styleDone = lipgloss.NewStyle().
			Foreground(lipgloss.Color("8")).
			Strikethrough(true)

	styleNormal = lipgloss.NewStyle().
			Foreground(lipgloss.Color("15"))

	styleMuted = lipgloss.NewStyle().
			Foreground(lipgloss.Color("8"))

	styleAccent = lipgloss.NewStyle().
			Foreground(lipgloss.Color("10"))

	styleHeader = lipgloss.NewStyle().
			Foreground(lipgloss.Color("11")).
			Bold(true)

	styleCmdBar = lipgloss.NewStyle().
			Foreground(lipgloss.Color("11"))

	styleError = lipgloss.NewStyle().
			Foreground(lipgloss.Color("9"))

	styleStatusBar = lipgloss.NewStyle().
			Foreground(lipgloss.Color("8"))

	styleToday = lipgloss.NewStyle().
			Foreground(lipgloss.Color("12")).
			Bold(true)

	// styleCalSel usa Reverse para no sangrar el fondo a las celdas vecinas.
	styleCalSel = lipgloss.NewStyle().Reverse(true).Bold(true)

	styleCalToday = lipgloss.NewStyle().
			Foreground(lipgloss.Color("12")).
			Bold(true)

	styleBorder = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("8"))
)
