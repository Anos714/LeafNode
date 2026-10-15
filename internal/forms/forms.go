package forms

import (
	"strings"

	"leafnode/core/model"
	"leafnode/core/parser"

	"github.com/charmbracelet/huh"
)

// AddForm runs an interactive huh form and returns the parsed task.
// Returns ok=false if user aborted.
func AddForm() (model.Task, bool) {
	var title, project, tags, dueText, priority, recur string
	priority = "p4"
	recur = "none"

	f := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Title").Value(&title),
			huh.NewSelect[string]().
				Title("Priority").
				Options(huh.NewOptions("p1", "p2", "p3", "p4")...).
				Value(&priority),
			huh.NewInput().Title("Project (+proj, optional)").Value(&project),
			huh.NewInput().Title("Tags (comma separated, optional)").Value(&tags),
			huh.NewInput().Title("Due (today, tomorrow, mon, 2026-10-20, 5pm)").Value(&dueText),
			huh.NewSelect[string]().
				Title("Repeat").
				Options(huh.NewOptions("none", "daily", "weekly", "monthly", "mon", "fri")...).
				Value(&recur),
		),
	)
	if err := f.Run(); err != nil {
		return model.Task{}, false
	}
	if strings.TrimSpace(title) == "" {
		return model.Task{}, false
	}
	extra := ""
	if dueText != "" {
		extra += " " + dueText
	}
	if tags != "" {
		for _, tg := range strings.Split(tags, ",") {
			tg = strings.TrimSpace(strings.TrimPrefix(tg, "#"))
			if tg != "" {
				extra += " #" + tg
			}
		}
	}
	t := parser.Parse(title + extra)
	t.Priority = priority
	if project != "" {
		t.Project = strings.TrimPrefix(project, "+")
	}
	if recur != "" && recur != "none" {
		t.Recur = recur
		// ensure due exists for recurring
		if t.Due == nil {
			nt := t
			if nd := nt.NextDue(); nd != nil {
				t.Due = nd
			}
		}
	}
	return t, true
}

// EditForm runs the form prefilled with existing task values.
func EditForm(cur model.Task) (model.Task, bool) {
	title := cur.Title
	project := cur.Project
	tags := strings.Join(cur.Tags, ", ")
	priority := cur.Priority
	recur := cur.Recur
	if recur == "" {
		recur = "none"
	}
	dueText := ""
	if cur.Due != nil {
		dueText = cur.Due.Format("2006-01-02 15:04")
	}

	f := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Title").Value(&title),
			huh.NewSelect[string]().
				Title("Priority").
				Options(huh.NewOptions("p1", "p2", "p3", "p4")...).
				Value(&priority),
			huh.NewInput().Title("Project").Value(&project),
			huh.NewInput().Title("Tags (comma separated)").Value(&tags),
			huh.NewInput().Title("Due (YYYY-MM-DD HH:MM or natural)").Value(&dueText),
			huh.NewSelect[string]().
				Title("Repeat").
				Options(huh.NewOptions("none", "daily", "weekly", "monthly", "mon", "fri")...).
				Value(&recur),
		),
	)
	if err := f.Run(); err != nil {
		return cur, false
	}
	if strings.TrimSpace(title) != "" {
		cur.Title = title
	}
	cur.Priority = priority
	cur.Project = strings.TrimPrefix(project, "+")
	cur.Tags = nil
	for _, tg := range strings.Split(tags, ",") {
		tg = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(tg, "#"), "@"))
		if tg != "" {
			cur.Tags = append(cur.Tags, tg)
		}
	}
	if recur == "none" {
		cur.Recur = ""
	} else {
		cur.Recur = recur
	}
	// parse due text: try natural via parser, else keep
	if strings.TrimSpace(dueText) != "" {
		probe := parser.Parse("x " + dueText)
		if probe.Due != nil {
			cur.Due = probe.Due
		}
	} else {
		cur.Due = nil
	}
	return cur, true
}
