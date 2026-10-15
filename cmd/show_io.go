package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"leafnode/core/model"
	"leafnode/internal/ui"

	"github.com/spf13/cobra"
)

var showCmd = &cobra.Command{
	Use:   "show [id]",
	Short: "Show task detail",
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
		fmt.Println(ui.FormatTask(t))
		fmt.Printf("created: %s  updated: %s\n", t.CreatedAt.Format("02 Jan 2006 15:04"), t.UpdatedAt.Format("02 Jan 2006 15:04"))
		if t.Project != "" {
			fmt.Printf("project: %s\n", t.Project)
		}
		if t.Notes != "" {
			fmt.Printf("notes: %s\n", t.Notes)
		}
		fmt.Printf("status: done=%v trashed=%v\n", t.Done, t.Trashed)
		return nil
	},
}

var exportCmd = &cobra.Command{
	Use:   "export [file]",
	Short: "Export tasks to JSON or Markdown (--md)",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		asMD, _ := cmd.Flags().GetBool("md")
		tasks, err := storeDB.List(true)
		if err != nil {
			return err
		}
		var out string
		if asMD {
			var b strings.Builder
			b.WriteString("# LeafNode export\n\n")
			for _, t := range tasks {
				box := "[ ]"
				if t.Done {
					box = "[x]"
				}
				line := fmt.Sprintf("- %s #%d %s", box, t.ID, t.Title)
				if len(t.Tags) > 0 {
					line += " #" + strings.Join(t.Tags, " #")
				}
				if t.Due != nil {
					line += " (due " + t.Due.Format("2006-01-02") + ")"
				}
				b.WriteString(line + "\n")
			}
			out = b.String()
		} else {
			buf, err := json.MarshalIndent(tasks, "", "  ")
			if err != nil {
				return err
			}
			out = string(buf)
		}
		if len(args) == 1 {
			return os.WriteFile(args[0], []byte(out), 0o644)
		}
		fmt.Println(out)
		return nil
	},
}

var importCmd = &cobra.Command{
	Use:   "import [file.json]",
	Short: "Import tasks from JSON export",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		buf, err := os.ReadFile(args[0])
		if err != nil {
			return err
		}
		var tasks []model.Task
		if err := json.Unmarshal(buf, &tasks); err != nil {
			return err
		}
		n := 0
		for _, t := range tasks {
			t.ID = 0
			if _, err := storeDB.Add(t); err == nil {
				n++
			}
		}
		fmt.Printf("imported %d tasks\n", n)
		return nil
	},
}

func init() {
	exportCmd.Flags().Bool("md", false, "markdown output")
	rootCmd.AddCommand(showCmd)
	rootCmd.AddCommand(exportCmd)
	rootCmd.AddCommand(importCmd)
}
