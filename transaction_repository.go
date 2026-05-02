package inmemory

import (
	"sync"

	"banking-service/internal/domain"
	"banking-service/internal/repository"

	"github.com/google/uuid"
)

// transactionRepository in-memory реализация TransactionRepository
type transactionRepository struct {
	transactions map[uuid.UUID]*domain.Transaction
	mu           sync.RWMutex
}

// NewTransactionRepository создает новый in-memory репозиторий транзакций
func NewTransactionRepository() repository.TransactionRepository {
	return &transactionRepository{
		transactions: make(map[uuid.UUID]*domain.Transaction),
	}
}

func (r *transactionRepository) Create(transaction *domain.Transaction) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.transactions[transaction.ID] = transaction
	return nil
}

func (r *transactionRepository) GetByID(id uuid.UUID) (*domain.Transaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	transaction, exists := r.transactions[id]
	if !exists {
		return nil, domain.ErrTransactionNotFound
	}

	return transaction, nil
}

func (r *transactionRepository) GetByAccountID(accountID uuid.UUID) ([]*domain.Transaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var transactions []*domain.Transaction
	for _, transaction := range r.transactions {
		if transaction.ToAccountID == accountID ||
			(transaction.FromAccountID != nil && *transaction.FromAccountID == accountID) {
			transactions = append(transactions, transaction)
		}
	}

	return transactions, nil
}

func (r *transactionRepository) GetAll() ([]*domain.Transaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	transactions := make([]*domain.Transaction, 0, len(r.transactions))
	for _, transaction := range r.transactions {
		transactions = append(transactions, transaction)
	}

	return transactions, nil
}


