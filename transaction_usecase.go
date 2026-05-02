package usecase

import (
	"banking-service/internal/domain"
	"banking-service/internal/repository"
	"time"

	"github.com/google/uuid"
)

// TransactionUseCase бизнес-логика для работы с транзакциями
type TransactionUseCase struct {
	transactionRepo repository.TransactionRepository
	accountRepo     repository.AccountRepository
}

// NewTransactionUseCase создает новый use case для транзакций
func NewTransactionUseCase(
	transactionRepo repository.TransactionRepository,
	accountRepo repository.AccountRepository,
) *TransactionUseCase {
	return &TransactionUseCase{
		transactionRepo: transactionRepo,
		accountRepo:     accountRepo,
	}
}

// Deposit пополняет счет
func (uc *TransactionUseCase) Deposit(accountID uuid.UUID, amount float64, description string) (*domain.Transaction, error) {
	if amount <= 0 {
		return nil, domain.ErrInvalidAmount
	}

	account, err := uc.accountRepo.GetByID(accountID)
	if err != nil {
		return nil, err
	}

	transaction := &domain.Transaction{
		ID:          uuid.New(),
		ToAccountID: accountID,
		Type:        domain.TransactionTypeDeposit,
		Amount:      amount,
		Currency:    account.Currency,
		Description: description,
		CreatedAt:   time.Now(),
	}

	if !transaction.IsValid() {
		return nil, domain.ErrInvalidTransaction
	}

	// Обновляем баланс
	account.Balance += amount
	account.UpdatedAt = time.Now()

	if err := uc.accountRepo.Update(account); err != nil {
		return nil, err
	}

	if err := uc.transactionRepo.Create(transaction); err != nil {
		// Откатываем изменение баланса
		account.Balance -= amount
		uc.accountRepo.Update(account)
		return nil, err
	}

	return transaction, nil
}

// Withdraw снимает средства со счета
func (uc *TransactionUseCase) Withdraw(accountID uuid.UUID, amount float64, description string) (*domain.Transaction, error) {
	if amount <= 0 {
		return nil, domain.ErrInvalidAmount
	}

	account, err := uc.accountRepo.GetByID(accountID)
	if err != nil {
		return nil, err
	}

	if account.Balance < amount {
		return nil, domain.ErrInsufficientFunds
	}

	transaction := &domain.Transaction{
		ID:          uuid.New(),
		FromAccountID: &accountID,
		ToAccountID: accountID,
		Type:        domain.TransactionTypeWithdrawal,
		Amount:      amount,
		Currency:    account.Currency,
		Description: description,
		CreatedAt:   time.Now(),
	}

	if !transaction.IsValid() {
		return nil, domain.ErrInvalidTransaction
	}

	// Обновляем баланс
	account.Balance -= amount
	account.UpdatedAt = time.Now()

	if err := uc.accountRepo.Update(account); err != nil {
		return nil, err
	}

	if err := uc.transactionRepo.Create(transaction); err != nil {
		// Откатываем изменение баланса
		account.Balance += amount
		uc.accountRepo.Update(account)
		return nil, err
	}

	return transaction, nil
}

// Transfer переводит средства между счетами
func (uc *TransactionUseCase) Transfer(fromAccountID, toAccountID uuid.UUID, amount float64, description string) (*domain.Transaction, error) {
	if amount <= 0 {
		return nil, domain.ErrInvalidAmount
	}

	if fromAccountID == toAccountID {
		return nil, domain.ErrSameAccountTransfer
	}

	fromAccount, err := uc.accountRepo.GetByID(fromAccountID)
	if err != nil {
		return nil, err
	}

	toAccount, err := uc.accountRepo.GetByID(toAccountID)
	if err != nil {
		return nil, err
	}

	if fromAccount.Balance < amount {
		return nil, domain.ErrInsufficientFunds
	}

	if fromAccount.Currency != toAccount.Currency {
		// В будущем можно добавить конвертацию валют
		return nil, domain.ErrInvalidTransaction
	}

	transaction := &domain.Transaction{
		ID:            uuid.New(),
		FromAccountID: &fromAccountID,
		ToAccountID:   toAccountID,
		Type:          domain.TransactionTypeTransfer,
		Amount:        amount,
		Currency:      fromAccount.Currency,
		Description:   description,
		CreatedAt:     time.Now(),
	}

	if !transaction.IsValid() {
		return nil, domain.ErrInvalidTransaction
	}

	// Обновляем балансы
	fromAccount.Balance -= amount
	fromAccount.UpdatedAt = time.Now()
	toAccount.Balance += amount
	toAccount.UpdatedAt = time.Now()

	if err := uc.accountRepo.Update(fromAccount); err != nil {
		return nil, err
	}

	if err := uc.accountRepo.Update(toAccount); err != nil {
		// Откатываем изменение
		fromAccount.Balance += amount
		uc.accountRepo.Update(fromAccount)
		return nil, err
	}

	if err := uc.transactionRepo.Create(transaction); err != nil {
		// Откатываем изменения балансов
		fromAccount.Balance += amount
		toAccount.Balance -= amount
		uc.accountRepo.Update(fromAccount)
		uc.accountRepo.Update(toAccount)
		return nil, err
	}

	return transaction, nil
}

// GetTransactionHistory получает историю транзакций по счету
func (uc *TransactionUseCase) GetTransactionHistory(accountID uuid.UUID) ([]*domain.Transaction, error) {
	// Проверяем существование счета
	_, err := uc.accountRepo.GetByID(accountID)
	if err != nil {
		return nil, err
	}

	return uc.transactionRepo.GetByAccountID(accountID)
}

// GetTransaction получает транзакцию по ID
func (uc *TransactionUseCase) GetTransaction(id uuid.UUID) (*domain.Transaction, error) {
	return uc.transactionRepo.GetByID(id)
}


