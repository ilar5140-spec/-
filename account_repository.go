package inmemory

import (
	"sync"

	"banking-service/internal/domain"
	"banking-service/internal/repository"

	"github.com/google/uuid"
)

// accountRepository in-memory реализация AccountRepository
type accountRepository struct {
	accounts map[uuid.UUID]*domain.Account
	mu       sync.RWMutex
}

// NewAccountRepository создает новый in-memory репозиторий аккаунтов
func NewAccountRepository() repository.AccountRepository {
	return &accountRepository{
		accounts: make(map[uuid.UUID]*domain.Account),
	}
}

func (r *accountRepository) Create(account *domain.Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.accounts[account.ID]; exists {
		return domain.ErrAccountAlreadyExists
	}

	r.accounts[account.ID] = account
	return nil
}

func (r *accountRepository) GetByID(id uuid.UUID) (*domain.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	account, exists := r.accounts[id]
	if !exists {
		return nil, domain.ErrAccountNotFound
	}

	return account, nil
}

func (r *accountRepository) Update(account *domain.Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.accounts[account.ID]; !exists {
		return domain.ErrAccountNotFound
	}

	r.accounts[account.ID] = account
	return nil
}

func (r *accountRepository) GetAll() ([]*domain.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	accounts := make([]*domain.Account, 0, len(r.accounts))
	for _, account := range r.accounts {
		accounts = append(accounts, account)
	}

	return accounts, nil
}


