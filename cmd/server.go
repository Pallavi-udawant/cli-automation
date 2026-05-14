package cmd

import (
	"go-automation-platform/internal/handlers"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Start API server",

	Run: func(cmd *cobra.Command, args []string) {

		router := gin.Default()

		router.POST("/users", handlers.CreateUser)
		router.GET("/users", handlers.GetUsers)
		router.GET("/users/:id", handlers.GetUserByID)
		router.PUT("/users/:id", handlers.UpdateUser)
		router.DELETE("/users/:id", handlers.DeleteUser)

		router.Run(":8080")
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)
}
