package tui

import (
	"fmt"
	"strings"

	"leafnode/core/model"
	"leafnode/core/store"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("75"))
	selStyle   = lipgloss.NewStyle().Background(lipgloss.Color("57")).Foreground(lipgloss.Color("255"))
	helpStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
)

type Model struct {
	s      *store.Store
	tasks  []model.Task
	cur    int
	mode   string // "all" | "pending" | "done"
	query  string
	input  bool // filter input mode
	kanban bool
}

func New(s *store.Store) Model {
	return Model{s: s, mode: "pending"}
}

func (m Model) Init() tea.Cmd { return m.reload() }

func (m Model) reload() tea.Cmd {
	return func() tea.Msg {
		showDone := true
		tasks, _ := m.s.List(showDone)
		return tasksMsg(tasks)
	}
}

type tasksMsg []model.Task

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tasksMsg:
		m.tasks = []model.Task(msg)
		if m.cur >= len(m.visible()) {
			m.cur = 0
		}
		return m, nil
	case tea.KeyMsg:
		if m.input {
			switch msg.String() {
			case "enter", "esc":
				m.input = false
				m.cur = 0
				return m, nil
			case "backspace":
				if len(m.query) > 0 {
					m.query = m.query[:len(m.query)-1]
				}
				m.cur = 0
				return m, nil
			default:
				if len(msg.String()) == 1 {
					m.query += msg.String()
					m.cur = 0
				}
				return m, nil
			}
		}
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "j", "down":
			if m.cur < len(m.visible())-1 {
				m.cur++
			}
		case "k", "up":
			if m.cur > 0 {
				m.cur--
			}
		case "x", " ":
			m.toggle()
			return m, m.reload()
		case "d":
			m.trash()
			return m, m.reload()
		case "1":
			m.mode = "all"
			m.cur = 0
		case "2":
			m.mode = "pending"
			m.cur = 0
		case "3":
			m.mode = "done"
			m.cur = 0
		case "tab":
			m.kanban = !m.kanban
			m.cur = 0
		case "/":
			m.input = true
			m.query = ""
		}
	}
	return m, nil
}

func (m *Model) toggle() {
	t, ok := m.current()
	if !ok {
		return
	}
	_ = m.s.SavePrev(t)
	t.Done = !t.Done
	_ = m.s.Update(t)
}

func (m *Model) trash() {
	t, ok := m.current()
	if !ok {
		return
	}
	_ = m.s.Trash(t.ID)
	if m.cur > 0 {
		m.cur--
	}
}

func (m Model) current() (model.Task, bool) {
	v := m.visible()
	if len(v) == 0 {
		return model.Task{}, false
	}
	if !m.kanban {
		if m.cur >= len(v) {
			return model.Task{}, false
		}
		return v[m.cur], true
	}
	flat := []model.Task{}
	for _, c := range []string{"p1", "p2", "p3", "p4"} {
		for _, t := range v {
			if t.Priority == c {
				flat = append(flat, t)
			}
		}
	}
	if m.cur >= len(flat) {
		return model.Task{}, false
	}
	return flat[m.cur], true
}

func (m Model) visible() []model.Task {
	var out []model.Task
	q := strings.ToLower(m.query)
	for _, t := range m.tasks {
		switch m.mode {
		case "pending":
			if t.Done {
				continue
			}
		case "done":
			if !t.Done {
				continue
			}
		}
		if q != "" {
			hay := strings.ToLower(t.Title + " " + strings.Join(t.Tags, " ") + " " + t.Project)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, t)
	}
	return out
}

func (m Model) View() string {
	if m.kanban {
		return m.kanbanView()
	}
	var b strings.Builder
	b.WriteString(titleStyle.Render(fmt.Sprintf("🍃 LeafNode  [%s]  %d tasks", m.mode, len(m.visible()))))
	b.WriteString("\n")
	if m.input {
		b.WriteString("filter: " + m.query + "█\n")
	}
	v := m.visible()
	if len(v) == 0 {
		b.WriteString("No tasks. Press q to quit.\n")
	}
	for i, t := range v {
		mark := "○"
		if t.Done {
			mark = "●"
		}
		line := fmt.Sprintf("%3d %s [%s] %s", t.ID, mark, strings.ToUpper(t.Priority), t.Title)
		if len(t.Tags) > 0 {
			line += " #" + strings.Join(t.Tags, " #")
		}
		if t.IsOverdue() {
			line += " !overdue"
		}
		if i == m.cur {
			b.WriteString(selStyle.Render("> "+line) + "\n")
		} else {
			b.WriteString("  " + line + "\n")
		}
		if i > 30 {
			b.WriteString(fmt.Sprintf("... +%d more\n", len(v)-i-1))
			break
		}
	}
	b.WriteString(helpStyle.Render("j/k move • x done • d trash • 1 all 2 pending 3 done • tab kanban • / filter • q quit"))
	b.WriteString("\n")
	return b.String()
}

func (m Model) kanbanView() string {
	cols := []string{"p1", "p2", "p3", "p4"}
	titles := map[string]string{"p1": "🔴 P1", "p2": "🟠 P2", "p3": "🟡 P3", "p4": "⚪ P4"}
	colTasks := map[string][]model.Task{}
	for _, t := range m.visible() {
		colTasks[t.Priority] = append(colTasks[t.Priority], t)
	}
	width := 30
	var b strings.Builder
	b.WriteString(titleStyle.Render(fmt.Sprintf("🍃 LeafNode KANBAN  %d tasks  (tab=list)", len(m.visible()))))
	b.WriteString("\n")
	for _, c := range cols {
		head := titles[c] + fmt.Sprintf(" (%d)", len(colTasks[c]))
		b.WriteString(lipgloss.NewStyle().Bold(true).Width(width).Render(head))
		b.WriteString("  ")
	}
	b.WriteString("\n")
	max := 0
	for _, c := range cols {
		if len(colTasks[c]) > max {
			max = len(colTasks[c])
		}
	}
	if max > 10 {
		max = 10
	}
	// flat index for cursor
	flat := []model.Task{}
	for _, c := range cols {
		flat = append(flat, colTasks[c]...)
	}
	for r := 0; r < max; r++ {
		for _, c := range cols {
			cell := ""
			if r < len(colTasks[c]) {
				t := colTasks[c][r]
				mark := "○"
				if t.Done {
					mark = "●"
				}
				cell = fmt.Sprintf("%d %s %s", t.ID, mark, truncate(t.Title, width-8))
				// highlight if this flat item is selected
				idx := flatIndex(flat, t.ID)
				if idx == m.cur {
					cell = selStyle.Render(cell)
				}
			}
			b.WriteString(lipgloss.NewStyle().Width(width).Render(cell))
			b.WriteString("  ")
		}
		b.WriteString("\n")
	}
	b.WriteString(helpStyle.Render("j/k move • x done • d trash • tab list • / filter • q quit"))
	b.WriteString("\n")
	return b.String()
}

func flatIndex(tasks []model.Task, id uint64) int {
	for i, t := range tasks {
		if t.ID == id {
			return i
		}
	}
	return -1
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}

func Run(s *store.Store) error {
	p := tea.NewProgram(New(s), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
