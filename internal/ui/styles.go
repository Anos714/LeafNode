package ui

import (
	"fmt"
	"strings"
	"time"

	"leafnode/core/model"

	"github.com/charmbracelet/lipgloss"
)

var (
	p1Style   = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
	p2Style   = lipgloss.NewStyle().Foreground(lipgloss.Color("208")).Bold(true)
	p3Style   = lipgloss.NewStyle().Foreground(lipgloss.Color("226"))
	p4Style   = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	doneStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Strikethrough(true)
	idStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("243"))
	dueStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("12"))
	overStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
	tagStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("75"))
)

func Priority(s string) string {
	switch s {
	case model.P1:
		return p1Style.Render("P1")
	case model.P2:
		return p2Style.Render("P2")
	case model.P3:
		return p3Style.Render("P3")
	default:
		return p4Style.Render("P4")
	}
}

func FormatTask(t model.Task) string {
	title := t.Title
	if t.Done {
		title = doneStyle.Render(title)
	}
	tags := ""
	if len(t.Tags) > 0 {
		ts := make([]string, len(t.Tags))
		for i, tg := range t.Tags {
			ts[i] = "#" + tg
		}
		tags = " " + tagStyle.Render(strings.Join(ts, " "))
	}
	due := ""
	if t.Due != nil {
		d := t.Due.Format("02 Jan 15:04")
		if t.IsOverdue() {
			due = " " + overStyle.Render("overdue "+d)
		} else if time.Until(*t.Due) < 24*time.Hour {
			due = " " + dueStyle.Render("due "+d)
		} else {
			due = " " + idStyle.Render("due "+d)
		}
	}
	proj := ""
	if t.Project != "" {
		proj = " +" + t.Project
	}
	recur := ""
	if t.Recur != "" {
		recur = " ↻" + t.Recur
	}
	mark := "○"
	if t.Done {
		mark = "●"
	}
	return fmt.Sprintf("%s %s %s %s%s%s%s%s", idStyle.Render(fmt.Sprintf("%3d", t.ID)), mark, Priority(t.Priority), title, tags, proj, recur, due)
}
