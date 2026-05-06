package cmd

import (
	"fmt"

	"go-automation-platform/internal/config"
	"go-automation-platform/internal/executor"

	"github.com/spf13/cobra"
)

var file string

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Run CLI commands from config",
	Run: func(cmd *cobra.Command, args []string) {

		commands, err := config.LoadCommands(file)
		if err != nil {
			fmt.Println("Error loading config:", err)
			return
		}

		for _, c := range commands {
			result := executor.RunCommand(c)
			fmt.Println(result)
		}
	},
}

func init() {
	runCmd.Flags().StringVarP(&file, "file", "f", "configs/commands.yaml", "Config file")
	rootCmd.AddCommand(runCmd)
}