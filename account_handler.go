package handler

import (
	"banking-service/internal/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// AccountHandler обработчик HTTP запросов для аккаунтов
type AccountHandler struct {
	accountUseCase *usecase.AccountUseCase
}

// NewAccountHandler создает новый обработчик аккаунтов
func NewAccountHandler(accountUseCase *usecase.AccountUseCase) *AccountHandler {
	return &AccountHandler{
		accountUseCase: accountUseCase,
	}
}

// CreateAccountRequest запрос на создание счета
type CreateAccountRequest struct {
	OwnerName       string  `json:"owner_name" binding:"required"`
	Currency        string  `json:"currency"`
	InitialBalance  float64 `json:"initial_balance"`
}

// CreateAccount создает новый счет
// @Summary Создать новый счет
// @Description Создает новый банковский счет
// @Tags accounts
// @Accept json
// @Produce json
// @Param request body CreateAccountRequest true "Данные счета"
// @Success 201 {object} domain.Account
// @Failure 400 {object} ErrorResponse
// @Router /api/accounts [post]
func (h *AccountHandler) CreateAccount(c *gin.Context) {
	var req CreateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	account, err := h.accountUseCase.CreateAccount(req.OwnerName, req.Currency, req.InitialBalance)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, account)
}

// GetAccount получает счет по ID
// @Summary Получить счет
// @Description Получает информацию о счете по ID
// @Tags accounts
// @Produce json
// @Param id path string true "ID счета"
// @Success 200 {object} domain.Account
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/accounts/{id} [get]
func (h *AccountHandler) GetAccount(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid account ID"})
		return
	}

	account, err := h.accountUseCase.GetAccount(id)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, account)
}

// GetAllAccounts получает все счета
// @Summary Получить все счета
// @Description Получает список всех счетов
// @Tags accounts
// @Produce json
// @Success 200 {array} domain.Account
// @Router /api/accounts [get]
func (h *AccountHandler) GetAllAccounts(c *gin.Context) {
	accounts, err := h.accountUseCase.GetAllAccounts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, accounts)
}

// GetBalance получает баланс счета
// @Summary Получить баланс
// @Description Получает баланс счета по ID
// @Tags accounts
// @Produce json
// @Param id path string true "ID счета"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/accounts/{id}/balance [get]
func (h *AccountHandler) GetBalance(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid account ID"})
		return
	}

	balance, err := h.accountUseCase.GetBalance(id)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"balance": balance})
}


