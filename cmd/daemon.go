package cmd

import (
	"fmt"
	"time"

	"leafnode/core/store"
	"leafnode/internal/notify"

	"github.com/spf13/cobra"
)

var daemonCmd = &cobra.Command{
	Use:   "daemon",
	Short: "Background watcher, notifies every N minutes",
	RunE: func(cmd *cobra.Command, args []string) error {
		every, _ := cmd.Flags().GetInt("every")
		within, _ := cmd.Flags().GetInt("within")
		if every <= 0 {
			every = 15
		}
		fmt.Printf("🍃 daemon on: check every %dm, due window %dh (Ctrl+C to stop)\n", every, within)
		// Release the shared handle: the daemon opens/closes per tick so
		// CLI commands never block on the file lock.
		_ = storeDB.Close()
		lastAlert := ""
		for {
			db, err := store.Open(dataPath)
			if err != nil {
				return err
			}
			tasks, err := db.List(false)
			_ = db.Close()
			if err != nil {
				return err
			}
			cutoff := time.Now().Add(time.Duration(within) * time.Hour)
			over, soon := 0, 0
			for _, t := range tasks {
				if t.Done || t.Trashed || t.Due == nil {
					continue
				}
				if t.IsOverdue() {
					over++
				} else if t.Due.Before(cutoff) {
					soon++
				}
			}
			key := fmt.Sprintf("%d-%d-%d", over, soon, time.Now().Hour())
			status := fmt.Sprintf("[%s] overdue=%d soon=%d", time.Now().Format("15:04"), over, soon)
			fmt.Println(status)
			if (over > 0 || soon > 0) && key != lastAlert {
				msg := fmt.Sprintf("%d overdue, %d due in %dh", over, soon, within)
				notify.Send("LeafNode", msg)
				notify.Beep()
				lastAlert = key
			}
			time.Sleep(time.Duration(every) * time.Minute)
		}
	},
}

func init() {
	daemonCmd.Flags().Int("every", 15, "check interval in minutes")
	daemonCmd.Flags().Int("within", 24, "due-soon window in hours")
	rootCmd.AddCommand(daemonCmd)
}
