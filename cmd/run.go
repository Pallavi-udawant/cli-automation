package cmd

import (
	"fmt"

	"go-automation-platform/internal/config"
	"go-automation-platform/internal/worker"

	"go-automation-platform/internal/env"

	"github.com/spf13/cobra"
)

var file string
var parallel bool
var workers int
var retries int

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

		if workers == 3 {
			workers = env.GetInt("WORKER_COUNT", 3)
		}

		results := worker.StartWorkerPool(
			workers,
			retries,
			commands,
		)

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

	runCmd.Flags().IntVarP(
		&workers,
		"workers",
		"w",
		3,
		"Number of workers",
	)

	runCmd.Flags().IntVarP(
		&retries,
		"retry",
		"r",
		3,
		"Retry attempts",
	)
	rootCmd.AddCommand(runCmd)
}
