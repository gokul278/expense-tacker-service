package main

import (
	"expense-tracker/controller"
	"expense-tracker/internal"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Connect to Database
	internal.ConnectDB()

	r := gin.Default()

	// CORS Middleware (basic)
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Public routes
	auth := r.Group("/auth")
	{
		auth.POST("/register", controller.Register)
		auth.POST("/login", controller.Login)
	}

	// Protected routes
	api := r.Group("/api")
	api.Use(controller.AuthMiddleware())
	{
		api.POST("/expenses", controller.CreateExpense)
		api.GET("/expenses", controller.GetExpenses)
		api.PUT("/expenses/:id", controller.UpdateExpense)
		api.DELETE("/expenses/:id", controller.DeleteExpense)

		api.POST("/budget", controller.SetBudget)
		api.GET("/budget", controller.GetBudget)

		// Vault routes
		api.GET("/vault/balance", controller.GetVaultBalance)
		api.POST("/vault/update", controller.UpdateVaultBalance)
		api.GET("/vault/history", controller.GetVaultHistory)
		api.PUT("/vault/history/:id", controller.UpdateVaultTransaction)
		api.DELETE("/vault/history/:id", controller.DeleteVaultTransaction)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)
}
