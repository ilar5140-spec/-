package domain

import (
	"time"

	"github.com/google/uuid"
)

// TransactionType тип транзакции
type TransactionType string

const (
	TransactionTypeDeposit    TransactionType = "deposit"    // Пополнение
	TransactionTypeWithdrawal TransactionType = "withdrawal" // Снятие
	TransactionTypeTransfer   TransactionType = "transfer"   // Перевод
)

// Transaction представляет банковскую транзакцию
type Transaction struct {
	ID              uuid.UUID       `json:"id"`
	FromAccountID   *uuid.UUID      `json:"from_account_id,omitempty"` // nil для пополнения
	ToAccountID     uuid.UUID       `json:"to_account_id"`
	Type            TransactionType `json:"type"`
	Amount          float64         `json:"amount"`
	Currency        string          `json:"currency"`
	Description     string          `json:"description,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
}

// IsValid проверяет валидность транзакции
func (t *Transaction) IsValid() bool {
	if t.Amount <= 0 {
		return false
	}
	if t.ToAccountID == uuid.Nil {
		return false
	}
	if t.Type == TransactionTypeTransfer && t.FromAccountID == nil {
		return false
	}
	return true
}


