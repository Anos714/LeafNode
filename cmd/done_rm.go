package cmd

import (
	"fmt"
	"strconv"
	"time"

	"github.com/spf13/cobra"
)

var doneCmd = &cobra.Command{
	Use:   "done [id]",
	Short: "Mark task done",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.ParseUint(args[0], 10, 64)
		if err != nil {
			return err
		}
		t, err := storeDB.Get(id)
		if err != nil {
			return err
		}
		_ = storeDB.SavePrev(t)
		t.Done = true
		t.UpdatedAt = time.Now()
		if err := storeDB.Update(t); err != nil {
			return err
		}
		fmt.Printf("done #%d %s\n", t.ID, t.Title)
		if t.Recur != "" {
			next := t.NextDue()
			nt := t
			nt.ID = 0
			nt.Done = false
			nt.Due = next
			nt.CreatedAt = time.Now()
			nt.UpdatedAt = time.Now()
			if saved, err := storeDB.Add(nt); err == nil && next != nil {
				fmt.Printf("↻ next #%d due %s (%s)\n", saved.ID, next.Format("02 Jan 15:04"), t.Recur)
			}
		}
		return nil
	},
}

var rmCmd = &cobra.Command{
	Use:   "rm [id]",
	Short: "Move task to trash (use --hard to delete forever)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.ParseUint(args[0], 10, 64)
		if err != nil {
			return err
		}
		hard, _ := cmd.Flags().GetBool("hard")
		if hard {
			if err := storeDB.Delete(id); err != nil {
				return err
			}
			fmt.Printf("hard deleted #%d\n", id)
			return nil
		}
		if err := storeDB.Trash(id); err != nil {
			return err
		}
		fmt.Printf("trashed #%d (undo with `leaf undo`)\n", id)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(doneCmd)
	rmCmd.Flags().Bool("hard", false, "delete forever")
	rootCmd.AddCommand(rmCmd)
}
