package cmd

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"leafnode/internal/forms"
	"leafnode/internal/ui"

	"github.com/spf13/cobra"
)

var editCmd = &cobra.Command{
	Use:   "edit [id] [new title]",
	Short: "Edit task title / priority",
	Args:  cobra.MinimumNArgs(1),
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
		if inter, _ := cmd.Flags().GetBool("interactive"); inter {
			nt, ok := forms.EditForm(t)
			if !ok {
				return fmt.Errorf("aborted")
			}
			nt.UpdatedAt = time.Now()
			if err := storeDB.Update(nt); err != nil {
				return err
			}
			fmt.Println(ui.FormatTask(nt))
			return nil
		}
		if len(args) > 1 {
			t.Title = strings.Join(args[1:], " ")
		}
		if p, _ := cmd.Flags().GetString("priority"); p != "" {
			t.Priority = strings.ToLower(p)
		}
		if pn, _ := cmd.Flags().GetString("project"); pn != "" {
			t.Project = pn
		}
		if rc, _ := cmd.Flags().GetString("recur"); rc != "" {
			if rc == "none" || rc == "off" {
				t.Recur = ""
			} else {
				t.Recur = strings.ToLower(rc)
			}
		}
		t.UpdatedAt = time.Now()
		if err := storeDB.Update(t); err != nil {
			return err
		}
		fmt.Println(ui.FormatTask(t))
		return nil
	},
}

var undoCmd = &cobra.Command{
	Use:   "undo",
	Short: "Undo last delete/done/edit",
	RunE: func(cmd *cobra.Command, args []string) error {
		msg, err := storeDB.Undo()
		if err != nil {
			return err
		}
		fmt.Println(msg)
		return nil
	},
}

var trashCmd = &cobra.Command{
	Use:   "trash",
	Short: "List trashed tasks",
	RunE: func(cmd *cobra.Command, args []string) error {
		tasks, err := storeDB.ListTrashed()
		if err != nil {
			return err
		}
		if len(tasks) == 0 {
			fmt.Println("Trash empty.")
			return nil
		}
		for _, t := range tasks {
			fmt.Println(ui.FormatTask(t))
		}
		return nil
	},
}

var restoreCmd = &cobra.Command{
	Use:   "restore [id]",
	Short: "Restore task from trash",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.ParseUint(args[0], 10, 64)
		if err != nil {
			return err
		}
		if err := storeDB.Restore(id); err != nil {
			return err
		}
		fmt.Printf("restored #%d\n", id)
		return nil
	},
}

func init() {
	editCmd.Flags().StringP("priority", "p", "", "p1-p4")
	editCmd.Flags().String("project", "", "project name")
	editCmd.Flags().String("recur", "", "daily|weekly|monthly|mon..sun|none")
	editCmd.Flags().BoolP("interactive", "i", false, "fancy form")
	rootCmd.AddCommand(editCmd)
	rootCmd.AddCommand(undoCmd)
	rootCmd.AddCommand(trashCmd)
	rootCmd.AddCommand(restoreCmd)
}
