package usecase

import (
	"banking-service/internal/domain"
	"banking-service/internal/repository"
	"time"

	"github.com/google/uuid"
)

// AccountUseCase бизнес-логика для работы с аккаунтами
type AccountUseCase struct {
	accountRepo repository.AccountRepository
}

// NewAccountUseCase создает новый use case для аккаунтов
func NewAccountUseCase(accountRepo repository.AccountRepository) *AccountUseCase {
	return &AccountUseCase{
		accountRepo: accountRepo,
	}
}

// CreateAccount создает новый банковский счет
func (uc *AccountUseCase) CreateAccount(ownerName, currency string, initialBalance float64) (*domain.Account, error) {
	if ownerName == "" {
		return nil, domain.ErrInvalidAccount
	}
	if currency == "" {
		currency = "RUB" // По умолчанию
	}
	if initialBalance < 0 {
		return nil, domain.ErrInvalidAmount
	}

	now := time.Now()
	account := &domain.Account{
		ID:        uuid.New(),
		OwnerName: ownerName,
		Balance:   initialBalance,
		Currency:  currency,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if !account.IsValid() {
		return nil, domain.ErrInvalidAccount
	}

	if err := uc.accountRepo.Create(account); err != nil {
		return nil, err
	}

	return account, nil
}

// GetAccount получает счет по ID
func (uc *AccountUseCase) GetAccount(id uuid.UUID) (*domain.Account, error) {
	return uc.accountRepo.GetByID(id)
}

// GetAllAccounts получает все счета
func (uc *AccountUseCase) GetAllAccounts() ([]*domain.Account, error) {
	return uc.accountRepo.GetAll()
}

// GetBalance получает баланс счета
func (uc *AccountUseCase) GetBalance(id uuid.UUID) (float64, error) {
	account, err := uc.accountRepo.GetByID(id)
	if err != nil {
		return 0, err
	}
	return account.Balance, nil
}


