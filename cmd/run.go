package cmd

import (
	"fmt"

	"go-automation-platform/internal/config"
	"go-automation-platform/internal/worker"

	"github.com/spf13/cobra"
)

var file string
var parallel bool

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Run CLI commands from config",

	Run: func(cmd *cobra.Command, args []string) {

		commands, err := config.LoadCommands(file)

		if err != nil {
			fmt.Println("Error loading config:", err)
			return
		}

		// Sequential mode
		if !parallel {

			fmt.Println("Running sequentially...")

			for _, c := range commands {
				fmt.Println(c.Name)
			}

			return
		}

		// Parallel mode
		fmt.Println("Running in parallel mode...")

		results := worker.StartWorkerPool(3, commands)

		for _, r := range results {
			fmt.Println("--------------------------------")
			fmt.Println("Name:", r.Name)
			fmt.Println("Success:", r.Success)
			fmt.Println("Output:", r.Output)

			if r.Error != "" {
				fmt.Println("Error:", r.Error)
			}
		}
	},
}

func init() {

	runCmd.Flags().StringVarP(
		&file,
		"file",
		"f",
		"configs/commands.yaml",
		"Config file",
	)

	runCmd.Flags().BoolVarP(
		&parallel,
		"parallel",
		"p",
		false,
		"Run commands in parallel",
	)

	rootCmd.AddCommand(runCmd)
}
