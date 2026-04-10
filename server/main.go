package main

import (
	"expense-tracker/config"
	"expense-tracker/controllers"
	"expense-tracker/repository"
	"expense-tracker/routes"
	"expense-tracker/usecase"
	"os"
)

func main() {
	db := config.ConnectDB()
	transactionRepo := repository.NewTransactionRepository(db)
	transactionUsecase := usecase.NewTransactionUsecase(transactionRepo)
	transactionController := controllers.NewTransactionController(transactionUsecase)

	r := routes.SetupRouter(transactionController)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)
}

