import React, { useState, useEffect } from 'react'
import { accountsAPI } from '../api/client'
import './AccountList.css'

function AccountList({ onAccountSelect }) {
  const [accounts, setAccounts] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)

  useEffect(() => {
    loadAccounts()
  }, [])

  const loadAccounts = async () => {
    try {
      setLoading(true)
      setError(null)
      const response = await accountsAPI.getAll()
      setAccounts(response.data)
    } catch (err) {
      setError(err.response?.data?.error || 'Ошибка загрузки счетов')
    } finally {
      setLoading(false)
    }
  }

  if (loading) {
    return (
      <div className="card">
        <div className="loading">Загрузка счетов...</div>
      </div>
    )
  }

  if (error) {
    return (
      <div className="card">
        <div className="error">{error}</div>
        <button onClick={loadAccounts} className="btn-primary">
          Попробовать снова
        </button>
      </div>
    )
  }

  if (accounts.length === 0) {
    return (
      <div className="card">
        <div className="empty-state">
          <p>Нет созданных счетов</p>
          <p className="hint">Создайте первый счет, чтобы начать работу</p>
        </div>
      </div>
    )
  }

  return (
    <div className="card">
      <div className="card-header">
        <h2>Список счетов</h2>
        <button onClick={loadAccounts} className="btn-secondary">
          Обновить
        </button>
      </div>
      <div className="accounts-grid">
        {accounts.map((account) => (
          <div
            key={account.id}
            className="account-card"
            onClick={() => onAccountSelect(account)}
          >
            <div className="account-header">
              <h3>{account.owner_name}</h3>
              <span className="account-id">{account.id.slice(0, 8)}...</span>
            </div>
            <div className="account-balance">
              <span className="balance-amount">
                {account.balance.toLocaleString('ru-RU', {
                  minimumFractionDigits: 2,
                  maximumFractionDigits: 2,
                })}
              </span>
              <span className="balance-currency">{account.currency}</span>
            </div>
            <div className="account-footer">
              <span className="account-date">
                Создан: {new Date(account.created_at).toLocaleDateString('ru-RU')}
              </span>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}

export default AccountList

