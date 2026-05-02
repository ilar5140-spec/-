package main

import (
	"banking-service/internal/delivery/http"
	"banking-service/internal/repository/inmemory"
	"banking-service/internal/usecase"
	"log"
	"os"

  "github.com/gin-gonic/gin"
)

func main() {
	// Инициализация репозиториев
	accountRepo := inmemory.NewAccountRepository()
	transactionRepo := inmemory.NewTransactionRepository()

	// Инициализация use cases
	accountUseCase := usecase.NewAccountUseCase(accountRepo)
	transactionUseCase := usecase.NewTransactionUseCase(transactionRepo, accountRepo)

	// Настройка роутера
	router := http.SetupRouter(accountUseCase, transactionUseCase)

	// Получаем порт из переменной окружения или используем по умолчанию
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	// Устанавливаем режим Gin
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	log.Printf("Server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}


