package api

import (
	"io"
	"net/http"

	"go-automation-platform/internal/models"
)

func RunAPITest(test models.APITest) models.APIResult {

	client := http.Client{}

	req, err := http.NewRequest(
		test.Method,
		test.URL,
		nil,
	)

	if err != nil {
		return models.APIResult{
			Name:    test.Name,
			Success: false,
			Error:   err.Error(),
		}
	}

	resp, err := client.Do(req)

	if err != nil {
		return models.APIResult{
			Name:    test.Name,
			Success: false,
			Error:   err.Error(),
		}
	}

	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	result := models.APIResult{
		Name:           test.Name,
		StatusCode:     resp.StatusCode,
		ExpectedStatus: test.ExpectedStatus,
		ResponseBody:   string(body),
	}

	if resp.StatusCode == test.ExpectedStatus {
		result.Success = true
	} else {
		result.Success = false
	}

	return result
}
