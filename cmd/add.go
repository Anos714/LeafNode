package cmd

import (
	"fmt"
	"strings"

	"leafnode/internal/forms"
	"leafnode/core/parser"
	"leafnode/internal/ui"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add [title with #tag p1 +proj today/tomorrow]",
	Short: "Add a task",
	Args:  cobra.ArbitraryArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		inter, _ := cmd.Flags().GetBool("interactive")
		if inter || len(args) == 0 {
			t, ok := forms.AddForm()
			if !ok {
				return fmt.Errorf("aborted")
			}
			if p, _ := cmd.Flags().GetString("priority"); p != "" {
				t.Priority = strings.ToLower(p)
			}
			saved, err := storeDB.Add(t)
			if err != nil {
				return err
			}
			fmt.Println(ui.FormatTask(saved))
			return nil
		}
		input := strings.Join(args, " ")
		t := parser.Parse(input)
		// flags override parser
		if p, _ := cmd.Flags().GetString("priority"); p != "" {
			t.Priority = strings.ToLower(p)
		}
		saved, err := storeDB.Add(t)
		if err != nil {
			return err
		}
		fmt.Println(ui.FormatTask(saved))
		return nil
	},
}

func init() {
	addCmd.Flags().StringP("priority", "p", "", "p1-p4")
	addCmd.Flags().BoolP("interactive", "i", false, "fancy form")
	rootCmd.AddCommand(addCmd)
}
