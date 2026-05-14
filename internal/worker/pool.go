package worker

import (
	"sync"
	"time"

	"go-automation-platform/internal/executor"
	"go-automation-platform/internal/models"
	"go-automation-platform/internal/retry"
)

func StartWorkerPool(
	numWorkers int,
	retryCount int,
	commands []models.Command,
) []models.Result {

	jobs := make(chan models.Command)
	results := make(chan models.Result)

	var wg sync.WaitGroup

	for i := 1; i <= numWorkers; i++ {

		wg.Add(1)

		go func(workerID int) {
			defer wg.Done()

			for job := range jobs {

				result := retry.Execute(
					3,
					1*time.Second,
					func() models.Result {
						return executor.RunCommand(job)
					},
				)

				results <- result
			}

		}(i)
	}

	go func() {
		for _, cmd := range commands {
			jobs <- cmd
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	var finalResults []models.Result

	for result := range results {
		finalResults = append(finalResults, result)
	}

	return finalResults
}
