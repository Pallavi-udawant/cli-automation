package retry

import (
	"time"

	"go-automation-platform/internal/models"
)

type Operation func() models.Result

func Execute(
	maxRetries int,
	initialDelay time.Duration,
	operation Operation,
) models.Result {

	var result models.Result

	delay := initialDelay

	for attempt := 1; attempt <= maxRetries; attempt++ {

		result = operation()

		// Success
		if result.Success {
			return result
		}

		// Last attempt
		if attempt == maxRetries {
			return result
		}

		time.Sleep(delay)

		// Exponential backoff
		delay = delay * 2
	}

	return result
}
