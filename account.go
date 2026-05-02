package domain

import (
	"time"

	"github.com/google/uuid"
)

// Account представляет банковский счет
type Account struct {
	ID        uuid.UUID `json:"id"`
	OwnerName string    `json:"owner_name"`
	Balance   float64   `json:"balance"`
	Currency  string    `json:"currency"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// IsValid проверяет валидность счета
func (a *Account) IsValid() bool {
	return a.OwnerName != "" && a.Currency != "" && a.Balance >= 0
}


