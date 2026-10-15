package ui

import "github.com/charmbracelet/lipgloss"

// SetTheme swaps the palette. Names: default, dracula, nord, light.
func SetTheme(name string) {
	switch name {
	case "dracula":
		p1Style = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
		p2Style = lipgloss.NewStyle().Foreground(lipgloss.Color("215")).Bold(true)
		p3Style = lipgloss.NewStyle().Foreground(lipgloss.Color("228"))
		p4Style = lipgloss.NewStyle().Foreground(lipgloss.Color("141"))
		doneStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("84")).Strikethrough(true)
		idStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("141"))
		dueStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("117"))
		overStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
		tagStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("141"))
	case "nord":
		p1Style = lipgloss.NewStyle().Foreground(lipgloss.Color("167")).Bold(true)
		p2Style = lipgloss.NewStyle().Foreground(lipgloss.Color("173")).Bold(true)
		p3Style = lipgloss.NewStyle().Foreground(lipgloss.Color("222"))
		p4Style = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
		doneStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("108")).Strikethrough(true)
		idStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
		dueStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("110"))
		overStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("167")).Bold(true)
		tagStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("110"))
	case "light":
		p1Style = lipgloss.NewStyle().Foreground(lipgloss.Color("160")).Bold(true)
		p2Style = lipgloss.NewStyle().Foreground(lipgloss.Color("166")).Bold(true)
		p3Style = lipgloss.NewStyle().Foreground(lipgloss.Color("136"))
		p4Style = lipgloss.NewStyle().Foreground(lipgloss.Color("242"))
		doneStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("28")).Strikethrough(true)
		idStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("242"))
		dueStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("25"))
		overStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("160")).Bold(true)
		tagStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("25"))
	default: // default dark
		p1Style = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
		p2Style = lipgloss.NewStyle().Foreground(lipgloss.Color("208")).Bold(true)
		p3Style = lipgloss.NewStyle().Foreground(lipgloss.Color("226"))
		p4Style = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
		doneStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Strikethrough(true)
		idStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("243"))
		dueStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("12"))
		overStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
		tagStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("75"))
	}
}
