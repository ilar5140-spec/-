package domain

import "errors"

// Ошибки домена
var (
	ErrAccountNotFound      = errors.New("account not found")
	ErrTransactionNotFound  = errors.New("transaction not found")
	ErrInsufficientFunds    = errors.New("insufficient funds")
	ErrInvalidAmount         = errors.New("invalid amount")
	ErrInvalidAccount        = errors.New("invalid account")
	ErrInvalidTransaction    = errors.New("invalid transaction")
	ErrSameAccountTransfer   = errors.New("cannot transfer to the same account")
	ErrAccountAlreadyExists  = errors.New("account already exists")
)


