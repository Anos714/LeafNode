package cmd

import (
	"fmt"
	"os"

	"leafnode/core/store"
	"leafnode/internal/ui"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	dataPath string
	storeDB  *store.Store
)

var rootCmd = &cobra.Command{
	Use:     "leaf",
	Short:   "LeafNode - insane terminal todo",
	Version: "1.0.0",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		path := viper.GetString("data-path")
		if path == "" {
			path = store.DefaultPath()
		}
		if p, _ := cmd.Flags().GetString("data-path"); p != "" {
			path = p
		}
		dataPath = path
		ui.SetTheme(viper.GetString("theme"))
		if t, _ := cmd.Flags().GetString("theme"); t != "" {
			ui.SetTheme(t)
		}
		s, err := store.Open(path)
		if err != nil {
			return err
		}
		storeDB = s
		return nil
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		if storeDB != nil {
			storeDB.Close()
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	home, _ := os.UserHomeDir()
	viper.SetDefault("data-path", store.DefaultPath())
	viper.SetDefault("theme", "default")
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(home + "/.config/leafnode")
	viper.AddConfigPath(".")
	_ = viper.ReadInConfig()

	rootCmd.PersistentFlags().String("data-path", "", "path to data.db")
	rootCmd.PersistentFlags().String("theme", "", "theme: default|dracula|nord|light")
}
