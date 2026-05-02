package handler

import (
	"banking-service/internal/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// TransactionHandler обработчик HTTP запросов для транзакций
type TransactionHandler struct {
	transactionUseCase *usecase.TransactionUseCase
}

// NewTransactionHandler создает новый обработчик транзакций
func NewTransactionHandler(transactionUseCase *usecase.TransactionUseCase) *TransactionHandler {
	return &TransactionHandler{
		transactionUseCase: transactionUseCase,
	}
}

// DepositRequest запрос на пополнение
type DepositRequest struct {
	Amount      float64 `json:"amount" binding:"required,gt=0"`
	Description string  `json:"description"`
}

// WithdrawRequest запрос на снятие
type WithdrawRequest struct {
	Amount      float64 `json:"amount" binding:"required,gt=0"`
	Description string  `json:"description"`
}

// TransferRequest запрос на перевод
type TransferRequest struct {
	ToAccountID uuid.UUID `json:"to_account_id" binding:"required"`
	Amount      float64   `json:"amount" binding:"required,gt=0"`
	Description string    `json:"description"`
}

// Deposit пополняет счет
// @Summary Пополнить счет
// @Description Пополняет указанный счет на указанную сумму
// @Tags transactions
// @Accept json
// @Produce json
// @Param id path string true "ID счета"
// @Param request body DepositRequest true "Данные пополнения"
// @Success 200 {object} domain.Transaction
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/accounts/{id}/deposit [post]
func (h *TransactionHandler) Deposit(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid account ID"})
		return
	}

	var req DepositRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	transaction, err := h.transactionUseCase.Deposit(id, req.Amount, req.Description)
	if err != nil {
		statusCode := http.StatusBadRequest
		if err.Error() == "account not found" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, transaction)
}

// Withdraw снимает средства со счета
// @Summary Снять средства
// @Description Снимает указанную сумму со счета
// @Tags transactions
// @Accept json
// @Produce json
// @Param id path string true "ID счета"
// @Param request body WithdrawRequest true "Данные снятия"
// @Success 200 {object} domain.Transaction
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/accounts/{id}/withdraw [post]
func (h *TransactionHandler) Withdraw(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid account ID"})
		return
	}

	var req WithdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	transaction, err := h.transactionUseCase.Withdraw(id, req.Amount, req.Description)
	if err != nil {
		statusCode := http.StatusBadRequest
		if err.Error() == "account not found" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, transaction)
}

// Transfer переводит средства между счетами
// @Summary Перевести средства
// @Description Переводит средства с одного счета на другой
// @Tags transactions
// @Accept json
// @Produce json
// @Param id path string true "ID счета отправителя"
// @Param request body TransferRequest true "Данные перевода"
// @Success 200 {object} domain.Transaction
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/accounts/{id}/transfer [post]
func (h *TransactionHandler) Transfer(c *gin.Context) {
	fromID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid account ID"})
		return
	}

	var req TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	transaction, err := h.transactionUseCase.Transfer(fromID, req.ToAccountID, req.Amount, req.Description)
	if err != nil {
		statusCode := http.StatusBadRequest
		if err.Error() == "account not found" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, transaction)
}

// GetTransactionHistory получает историю транзакций
// @Summary Получить историю транзакций
// @Description Получает историю всех транзакций по счету
// @Tags transactions
// @Produce json
// @Param id path string true "ID счета"
// @Success 200 {array} domain.Transaction
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/accounts/{id}/transactions [get]
func (h *TransactionHandler) GetTransactionHistory(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid account ID"})
		return
	}

	transactions, err := h.transactionUseCase.GetTransactionHistory(id)
	if err != nil {
		statusCode := http.StatusBadRequest
		if err.Error() == "account not found" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, transactions)
}


