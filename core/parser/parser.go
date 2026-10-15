package parser

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"leafnode/core/model"
)

var (
	dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	timeRe = regexp.MustCompile(`^(\d{1,2})(?::(\d{2}))?\s*(am|pm)?$`)
)

var weekdays = map[string]time.Weekday{
	"sun": time.Sunday, "sunday": time.Sunday,
	"mon": time.Monday, "monday": time.Monday,
	"tue": time.Tuesday, "tues": time.Tuesday, "tuesday": time.Tuesday,
	"wed": time.Wednesday, "wednesday": time.Wednesday,
	"thu": time.Thursday, "thurs": time.Thursday, "thursday": time.Thursday,
	"fri": time.Friday, "friday": time.Friday,
	"sat": time.Saturday, "saturday": time.Saturday,
}

// Parse natural input like: "fix auth tomorrow 5pm #backend p1 +proj @home next week mon"
func Parse(input string) model.Task {
	t := model.Task{
		Title:     input,
		Priority:  model.P4,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	tokens := strings.Fields(input)
	var titleParts []string
	var dueDate *time.Time
	hour, min := 23, 59
	hasTime := false

	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		l := strings.ToLower(tok)
		switch {
		case l == "p1" || l == "p2" || l == "p3" || l == "p4":
			t.Priority = l
		case strings.HasPrefix(tok, "#") && len(tok) > 1:
			t.Tags = append(t.Tags, strings.TrimPrefix(tok, "#"))
		case strings.HasPrefix(tok, "+") && len(tok) > 1 && !strings.HasPrefix(l, "+recur="):
			t.Project = strings.TrimPrefix(tok, "+")
		case strings.HasPrefix(tok, "@") && len(tok) > 1:
			t.Tags = append(t.Tags, strings.TrimPrefix(tok, "@"))
		case l == "today":
			d := endOfDay(time.Now())
			dueDate = &d
		case l == "tomorrow" || l == "tmr" || l == "tmrw":
			d := endOfDay(time.Now().AddDate(0, 0, 1))
			dueDate = &d
		case l == "daily" || l == "everyday" || l == "every-day":
			t.Recur = "daily"
		case l == "weekly" || l == "every-week":
			t.Recur = "weekly"
		case l == "monthly" || l == "every-month":
			t.Recur = "monthly"
		case strings.HasPrefix(l, "repeat:") || strings.HasPrefix(l, "recur:") || strings.HasPrefix(l, "repeat=") || strings.HasPrefix(l, "recur="):
			v := l
			for _, p := range []string{"repeat:", "recur:", "repeat=", "recur="} {
				v = strings.TrimPrefix(v, p)
			}
			// also handle +recur=daily passed as +recur=daily -> project parse caught it; fix below
			t.Recur = normalizeRecur(v)
		case strings.HasPrefix(l, "+recur="):
			t.Recur = normalizeRecur(strings.TrimPrefix(l, "+recur="))
		case l == "every" && i+1 < len(tokens):
			nx := strings.ToLower(tokens[i+1])
			if nx == "day" || nx == "daily" {
				t.Recur = "daily"
				i++
			} else if nx == "week" || nx == "weekly" {
				t.Recur = "weekly"
				i++
			} else if nx == "month" || nx == "monthly" {
				t.Recur = "monthly"
				i++
			} else if weekdays[nx] != 0 || nx == "sunday" {
				t.Recur = nx
				d := nextWeekday(time.Now(), weekdays[nx])
				if nx == "sunday" {
					d = nextWeekday(time.Now(), time.Sunday)
				}
				d = endOfDay(d)
				dueDate = &d
				i++
			} else {
				titleParts = append(titleParts, tok)
			}
		case l == "next" && i+1 < len(tokens) && strings.ToLower(tokens[i+1]) == "week":
			d := endOfDay(time.Now().AddDate(0, 0, 7))
			dueDate = &d
			i++
		case weekdays[l] != 0 || l == "sunday":
			wd := weekdays[l]
			d := nextWeekday(time.Now(), wd)
			d = endOfDay(d)
			dueDate = &d
		case dateRe.MatchString(l):
			if d, err := time.ParseInLocation("2006-01-02", l, time.Local); err == nil {
				d = endOfDay(d)
				dueDate = &d
			} else {
				titleParts = append(titleParts, tok)
			}
		case timeRe.MatchString(l):
			if h, m, ok := parseTime(l); ok {
				hour, min, hasTime = h, m, true
			} else {
				titleParts = append(titleParts, tok)
			}
		default:
			titleParts = append(titleParts, tok)
		}
	}
	if dueDate != nil {
		if hasTime {
			d := time.Date(dueDate.Year(), dueDate.Month(), dueDate.Day(), hour, min, 0, 0, dueDate.Location())
			dueDate = &d
		}
		t.Due = dueDate
	} else if hasTime {
		d := time.Now()
		d = time.Date(d.Year(), d.Month(), d.Day(), hour, min, 0, 0, d.Location())
		t.Due = &d
	}
	t.Title = strings.Join(titleParts, " ")
	if t.Title == "" {
		t.Title = input
	}
	if t.Recur != "" && t.Due == nil && dueDate == nil {
		d := endOfDay(time.Now())
		if t.Recur == "weekly" {
			d = endOfDay(time.Now().AddDate(0, 0, 7))
		}
		t.Due = &d
	}
	return t
}

func normalizeRecur(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	switch v {
	case "day", "everyday", "every-day":
		return "daily"
	case "week", "every-week":
		return "weekly"
	case "month", "every-month":
		return "monthly"
	default:
		return v
	}
}

func parseTime(s string) (int, int, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	m := timeRe.FindStringSubmatch(s)
	if m == nil {
		return 0, 0, false
	}
	h, _ := strconv.Atoi(m[1])
	min := 0
	if m[2] != "" {
		min, _ = strconv.Atoi(m[2])
	}
	if m[3] == "pm" && h < 12 {
		h += 12
	}
	if m[3] == "am" && h == 12 {
		h = 0
	}
	if h < 0 || h > 23 || min < 0 || min > 59 {
		return 0, 0, false
	}
	// bare "5" without am/pm is ambiguous — treat as pm-ish evening only if 1-11?
	return h, min, true
}

func nextWeekday(now time.Time, wd time.Weekday) time.Time {
	days := (int(wd) - int(now.Weekday()) + 7) % 7
	if days == 0 {
		days = 7
	}
	return now.AddDate(0, 0, days)
}

func endOfDay(d time.Time) time.Time {
	return time.Date(d.Year(), d.Month(), d.Day(), 23, 59, 0, 0, d.Location())
}
