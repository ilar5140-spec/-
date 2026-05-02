import React, { useState, useEffect } from 'react'
import { transactionsAPI } from '../api/client'
import './TransactionHistory.css'

function TransactionHistory({ accountId, onTransactionUpdate }) {
  const [transactions, setTransactions] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)

  useEffect(() => {
    loadTransactions()
  }, [accountId])

  const loadTransactions = async () => {
    try {
      setLoading(true)
      setError(null)
      const response = await transactionsAPI.getHistory(accountId)
      // Сортируем по дате (новые сначала)
      const sorted = response.data.sort(
        (a, b) => new Date(b.created_at) - new Date(a.created_at)
      )
      setTransactions(sorted)
    } catch (err) {
      setError(err.response?.data?.error || 'Ошибка загрузки истории')
    } finally {
      setLoading(false)
    }
  }

  const getTransactionTypeLabel = (type) => {
    switch (type) {
      case 'deposit':
        return 'Пополнение'
      case 'withdrawal':
        return 'Снятие'
      case 'transfer':
        return 'Перевод'
      default:
        return type
    }
  }

  const getTransactionTypeClass = (type) => {
    switch (type) {
      case 'deposit':
        return 'type-deposit'
      case 'withdrawal':
        return 'type-withdrawal'
      case 'transfer':
        return 'type-transfer'
      default:
        return ''
    }
  }

  const formatAmount = (amount, currency) => {
    return `${amount.toLocaleString('ru-RU', {
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    })} ${currency}`
  }

  if (loading) {
    return (
      <div className="card">
        <div className="loading">Загрузка истории транзакций...</div>
      </div>
    )
  }

  if (error) {
    return (
      <div className="card">
        <div className="error">{error}</div>
        <button onClick={loadTransactions} className="btn-primary">
          Попробовать снова
        </button>
      </div>
    )
  }

  if (transactions.length === 0) {
    return (
      <div className="card">
        <div className="card-header">
          <h2>История транзакций</h2>
          <button onClick={loadTransactions} className="btn-secondary">
            Обновить
          </button>
        </div>
        <div className="empty-state">
          <p>Нет транзакций</p>
          <p className="hint">История транзакций пуста</p>
        </div>
      </div>
    )
  }

  return (
    <div className="card">
      <div className="card-header">
        <h2>История транзакций</h2>
        <button onClick={loadTransactions} className="btn-secondary">
          Обновить
        </button>
      </div>
      <div className="transactions-list">
        {transactions.map((transaction) => (
          <div key={transaction.id} className="transaction-item">
            <div className="transaction-header">
              <span className={`transaction-type ${getTransactionTypeClass(transaction.type)}`}>
                {getTransactionTypeLabel(transaction.type)}
              </span>
              <span className="transaction-date">
                {new Date(transaction.created_at).toLocaleString('ru-RU')}
              </span>
            </div>
            <div className="transaction-body">
              <div className="transaction-amount">
                {transaction.type === 'withdrawal' ? '-' : '+'}
                {formatAmount(transaction.amount, transaction.currency)}
              </div>
              {transaction.description && (
                <div className="transaction-description">
                  {transaction.description}
                </div>
              )}
              {transaction.type === 'transfer' && (
                <div className="transaction-details">
                  {transaction.from_account_id && (
                    <div className="detail-item">
                      <span className="detail-label">От:</span>
                      <span className="detail-value">{transaction.from_account_id.slice(0, 8)}...</span>
                    </div>
                  )}
                  <div className="detail-item">
                    <span className="detail-label">К:</span>
                    <span className="detail-value">{transaction.to_account_id.slice(0, 8)}...</span>
                  </div>
                </div>
              )}
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}

export default TransactionHistory

