package cmd

import (
	"fmt"

	"go-automation-platform/internal/api"
	"go-automation-platform/internal/config"

	"github.com/spf13/cobra"
)

var apiFile string

var apiCmd = &cobra.Command{
	Use:   "api",
	Short: "Run API automation tests",

	Run: func(cmd *cobra.Command, args []string) {

		tests, err := config.LoadAPITests(apiFile)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		for _, test := range tests {

			result := api.RunAPITest(test)

			fmt.Println("--------------------------------")
			fmt.Println("Test:", result.Name)
			fmt.Println("Success:", result.Success)
			fmt.Println("Status Code:", result.StatusCode)
			fmt.Println("Expected:", result.ExpectedStatus)

			if result.Error != "" {
				fmt.Println("Error:", result.Error)
			}
		}
	},
}

func init() {

	apiCmd.Flags().StringVarP(
		&apiFile,
		"file",
		"f",
		"configs/api_tests.yaml",
		"API test config file",
	)

	rootCmd.AddCommand(apiCmd)
}
