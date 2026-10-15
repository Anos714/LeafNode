package cmd

import (
	"fmt"

	"leafnode/internal/ui"

	"github.com/spf13/cobra"
)

var (
	listAll bool
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List tasks",
	RunE: func(cmd *cobra.Command, args []string) error {
		tasks, err := storeDB.List(listAll)
		if err != nil {
			return err
		}
		if len(tasks) == 0 {
			fmt.Println("No tasks. leaf add \"something awesome\"")
			return nil
		}
		for _, t := range tasks {
			fmt.Println(ui.FormatTask(t))
		}
		return nil
	},
}

func init() {
	listCmd.Flags().BoolVarP(&listAll, "all", "a", false, "show done too")
	rootCmd.AddCommand(listCmd)
}
