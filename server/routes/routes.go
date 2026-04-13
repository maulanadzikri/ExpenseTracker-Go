package routes

import (
	"expense-tracker/controllers"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter(
	transactionController *controllers.TransactionController,
) *gin.Engine {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	api := r.Group("/api")
	{
		api.POST("/transactions", transactionController.Create)
		api.GET("/transactions", transactionController.GetAll)
		api.GET("/transactions/summary", transactionController.GetSummary)
		api.DELETE("/transactions/:id", transactionController.Delete)
		api.PUT("/transactions/:id", transactionController.Update)
	}

	return r
}
