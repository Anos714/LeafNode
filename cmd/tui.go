package cmd

import (
	"leafnode/internal/tui"

	"github.com/spf13/cobra"
)

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Interactive dashboard (j/k, x, d, /, q)",
	RunE: func(cmd *cobra.Command, args []string) error {
		// close bbolt during alt-screen? keep open, tui uses same handle
		return tui.Run(storeDB)
	},
}

func init() {
	rootCmd.AddCommand(tuiCmd)
}
