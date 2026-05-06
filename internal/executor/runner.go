package executor

import (
	"context"
	"os/exec"
	"time"

	"go-automation-platform/internal/models"
)

func RunCommand(cmd models.Command) models.Result {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cmd.Timeout)*time.Second)
	defer cancel()

	command := exec.CommandContext(ctx, cmd.Command, cmd.Args...)

	output, err := command.CombinedOutput()

	result := models.Result{
		Name:   cmd.Name,
		Output: string(output),
	}

	if err != nil {
		result.Success = false
		result.Error = err.Error()
	} else {
		result.Success = true
	}

	return result
}