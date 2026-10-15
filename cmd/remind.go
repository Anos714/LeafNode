package cmd

import (
	"fmt"
	"time"

	"leafnode/internal/notify"
	"leafnode/internal/ui"

	"github.com/spf13/cobra"
)

var remindCmd = &cobra.Command{
	Use:   "remind",
	Short: "System notification for overdue + due-soon tasks",
	RunE: func(cmd *cobra.Command, args []string) error {
		hours, _ := cmd.Flags().GetInt("within")
		tasks, err := storeDB.List(false)
		if err != nil {
			return err
		}
		cutoff := time.Now().Add(time.Duration(hours) * time.Hour)
		var overdue, soon []string
		for _, t := range tasks {
			if t.Done || t.Trashed || t.Due == nil {
				continue
			}
			if t.IsOverdue() {
				overdue = append(overdue, ui.FormatTask(t))
			} else if t.Due.Before(cutoff) {
				soon = append(soon, ui.FormatTask(t))
			}
		}
		if len(overdue) == 0 && len(soon) == 0 {
			fmt.Println("All clear. No due tasks. 🎉")
			return nil
		}
		for _, l := range overdue {
			fmt.Println(l)
		}
		for _, l := range soon {
			fmt.Println(l)
		}
		msg := fmt.Sprintf("%d overdue, %d due in %dh", len(overdue), len(soon), hours)
		notify.Send("LeafNode", msg)
		notify.Beep()
		fmt.Printf("🔔 %s\n", msg)
		return nil
	},
}

func init() {
	remindCmd.Flags().Int("within", 24, "due-soon window in hours")
	rootCmd.AddCommand(remindCmd)
}
