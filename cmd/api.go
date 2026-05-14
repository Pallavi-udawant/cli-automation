package cmd

import (
	"fmt"

	"go-automation-platform/internal/api"
	"go-automation-platform/internal/config"
	"go-automation-platform/internal/models"

	"go-automation-platform/internal/reporter"

	"go-automation-platform/internal/logger"

	"github.com/spf13/cobra"
)

var apiFile string

var apiCmd = &cobra.Command{
	Use:   "api",
	Short: "Run API automation tests",

	Run: func(cmd *cobra.Command, args []string) {
		logger.InfoLogger.Println("Starting API automation tests")
		tests, err := config.LoadAPITests(apiFile)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		var results []models.APIResult

		for _, test := range tests {
			logger.InfoLogger.Println("Running test:", test.Name)
			result := api.RunAPITest(test)
			if !result.Success {
				logger.ErrorLogger.Println(
					"Test failed:",
					result.Name,
				)
			}
			results = append(results, result)

			fmt.Println("--------------------------------")
			fmt.Println("Test:", result.Name)
			fmt.Println("Success:", result.Success)
			fmt.Println("Status Code:", result.StatusCode)
			fmt.Println("Expected:", result.ExpectedStatus)

			if result.Error != "" {
				fmt.Println("Error:", result.Error)
			}
		}

		// Generate Reports
		err = reporter.GenerateJSONReport(
			"reports/api_report.json",
			results,
		)

		if err != nil {
			fmt.Println("JSON report error:", err)
		}

		err = reporter.GenerateCSVReport(
			"reports/api_report.csv",
			results,
		)

		if err != nil {
			fmt.Println("CSV report error:", err)
		}

		fmt.Println("\nReports generated successfully!")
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
