package http

import (
	"banking-service/internal/delivery/http/handler"
	"banking-service/internal/usecase"

	"github.com/gin-gonic/gin"
)

// SetupRouter настраивает HTTP роутер
func SetupRouter(
	accountUseCase *usecase.AccountUseCase,
	transactionUseCase *usecase.TransactionUseCase,
) *gin.Engine {
	router := gin.Default()

	// Middleware для CORS
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Инициализация handlers
	accountHandler := handler.NewAccountHandler(accountUseCase)
	transactionHandler := handler.NewTransactionHandler(transactionUseCase)

	// API routes
	api := router.Group("/api")
	{
		// Account routes
		accounts := api.Group("/accounts")
		{
			accounts.POST("", accountHandler.CreateAccount)
			accounts.GET("", accountHandler.GetAllAccounts)
			accounts.GET("/:id", accountHandler.GetAccount)
			accounts.GET("/:id/balance", accountHandler.GetBalance)

			// Transaction routes
			accounts.POST("/:id/deposit", transactionHandler.Deposit)
			accounts.POST("/:id/withdraw", transactionHandler.Withdraw)
			accounts.POST("/:id/transfer", transactionHandler.Transfer)
			accounts.GET("/:id/transactions", transactionHandler.GetTransactionHistory)
		}
	}

	return router
}


