package cmd

import (
	"fmt"
	"time"

	"leafnode/internal/notify"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Productivity stats + 14-day heatmap",
	RunE: func(cmd *cobra.Command, args []string) error {
		tasks, err := storeDB.List(true)
		if err != nil {
			return err
		}
		total, done, overdue := len(tasks), 0, 0
		byPri := map[string]int{"p1": 0, "p2": 0, "p3": 0, "p4": 0}
		for _, t := range tasks {
			if t.Trashed {
				continue
			}
			if t.Done {
				done++
			}
			if t.IsOverdue() {
				overdue++
			}
			byPri[t.Priority]++
		}
		title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("75")).Render("🍃 LeafNode stats")
		fmt.Println(title)
		fmt.Printf("total %d  done %d  pending %d  overdue %d\n", total, done, total-done, overdue)
		fmt.Printf("P1:%d P2:%d P3:%d P4:%d\n", byPri["p1"], byPri["p2"], byPri["p3"], byPri["p4"])

		// 14-day created heatmap
		counts := map[string]int{}
		for _, t := range tasks {
			d := t.CreatedAt.Format("01-02")
			counts[d]++
		}
		fmt.Println("\nlast 14 days (created):")
		block := lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
		dim := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
		for i := 13; i >= 0; i-- {
			d := time.Now().AddDate(0, 0, -i)
			key := d.Format("01-02")
			n := counts[key]
			bar := ""
			for j := 0; j < n && j < 10; j++ {
				bar += "■"
			}
			if bar == "" {
				fmt.Printf("%s %s\n", dim.Render(d.Format("02 Jan")), dim.Render("·"))
			} else {
				fmt.Printf("%s %s %d\n", d.Format("02 Jan"), block.Render(bar), n)
			}
		}
		if total > 0 {
			pct := float64(done) / float64(total) * 100
			fmt.Printf("\ncompletion %.0f%%\n", pct)
		}
		return nil
	},
}

var focusCmd = &cobra.Command{
	Use:   "focus [minutes]",
	Short: "Pomodoro timer (default 25m)",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		mins := 25
		if len(args) == 1 {
			fmt.Sscanf(args[0], "%d", &mins)
		}
		fmt.Printf("🍅 focus %dm — Ctrl+C to stop\n", mins)
		end := time.Now().Add(time.Duration(mins) * time.Minute)
		for {
			left := time.Until(end)
			if left <= 0 {
				fmt.Println("\n✅ done! take a break.")
				notify.Send("LeafNode focus", "Pomodoro done! Take a break. 🍅")
				notify.Beep()
				break
			}
			fmt.Printf("\r%02.0fm %02.0fs left  ", left.Minutes(), float64(int(left.Seconds())%60))
			time.Sleep(time.Second)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(statsCmd)
	rootCmd.AddCommand(focusCmd)
}
