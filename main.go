package main

import (
	"fmt"

	"go-automation-platform/cmd"
	"go-automation-platform/internal/database"
	"go-automation-platform/internal/env"
	"go-automation-platform/internal/logger"
)

func main() {

	// Load .env
	err := env.LoadEnv()
	if err != nil {
		fmt.Println(".env file not found")
	}

	// Init logger
	err = logger.InitLogger()
	if err != nil {
		fmt.Println("Logger initialization failed:", err)
		return
	}
	err = database.ConnectDatabase()
	if err != nil {
		fmt.Println("Database connection failed:", err)
		return
	}

	logger.InfoLogger.Println("Application started")

	cmd.Execute()
}
