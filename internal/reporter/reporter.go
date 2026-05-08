package reporter

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"strconv"

	"go-automation-platform/internal/models"
)

func GenerateJSONReport(
	filename string,
	results []models.APIResult,
) error {

	file, err := os.Create(filename)
	if err != nil {
		return err
	}

	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	return encoder.Encode(results)
}

func GenerateCSVReport(
	filename string,
	results []models.APIResult,
) error {

	file, err := os.Create(filename)
	if err != nil {
		return err
	}

	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Header
	writer.Write([]string{
		"Name",
		"Success",
		"StatusCode",
		"ExpectedStatus",
		"Error",
	})

	// Rows
	for _, result := range results {

		writer.Write([]string{
			result.Name,
			strconv.FormatBool(result.Success),
			strconv.Itoa(result.StatusCode),
			strconv.Itoa(result.ExpectedStatus),
			result.Error,
		})
	}

	return nil
}
