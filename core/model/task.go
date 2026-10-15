package model

import "time"

// Priority levels
const (
	P1 = "p1"
	P2 = "p2"
	P3 = "p3"
	P4 = "p4"
)

type Task struct {
	ID        uint64     `json:"id"`
	Title     string     `json:"title"`
	Notes     string     `json:"notes,omitempty"`
	Priority  string     `json:"priority"`
	Tags      []string   `json:"tags,omitempty"`
	Project   string     `json:"project,omitempty"`
	Due       *time.Time `json:"due,omitempty"`
	Recur     string     `json:"recur,omitempty"` // daily|weekly|monthly|mon|tue|...
	Done      bool       `json:"done"`
	Trashed   bool       `json:"trashed,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func (t Task) IsOverdue() bool {
	if t.Done || t.Due == nil {
		return false
	}
	return time.Now().After(*t.Due)
}

// NextDue computes next occurrence for recurring tasks.
func (t Task) NextDue() *time.Time {
	base := time.Now()
	if t.Due != nil {
		base = *t.Due
	}
	var n time.Time
	switch t.Recur {
	case "daily", "everyday", "every-day":
		n = base.AddDate(0, 0, 1)
	case "weekly", "every-week":
		n = base.AddDate(0, 0, 7)
	case "monthly", "every-month":
		n = base.AddDate(0, 1, 0)
	case "mon", "monday", "tue", "tues", "tuesday", "wed", "wednesday",
		"thu", "thurs", "thursday", "fri", "friday", "sat", "saturday", "sun", "sunday":
		wd := parseWeekday(t.Recur)
		days := (int(wd) - int(base.Weekday()) + 7) % 7
		if days == 0 {
			days = 7
		}
		n = base.AddDate(0, 0, days)
	default:
		return nil
	}
	return &n
}

func parseWeekday(s string) time.Weekday {
	switch s {
	case "mon", "monday":
		return time.Monday
	case "tue", "tues", "tuesday":
		return time.Tuesday
	case "wed", "wednesday":
		return time.Wednesday
	case "thu", "thurs", "thursday":
		return time.Thursday
	case "fri", "friday":
		return time.Friday
	case "sat", "saturday":
		return time.Saturday
	default:
		return time.Sunday
	}
}
