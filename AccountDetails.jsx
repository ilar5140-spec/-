import React, { useState, useEffect } from 'react'
import { accountsAPI } from '../api/client'
import TransactionForm from './TransactionForm'
import TransactionHistory from './TransactionHistory'
import './AccountDetails.css'

function AccountDetails({ account: initialAccount, onBack, onRefresh }) {
  const [account, setAccount] = useState(initialAccount)
  const [activeTab, setActiveTab] = useState('info')
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    setAccount(initialAccount)
  }, [initialAccount])

  const refreshAccount = async () => {
    try {
      setLoading(true)
      const response = await accountsAPI.getById(account.id)
      const updatedAccount = response.data
      setAccount(updatedAccount)
      onRefresh(updatedAccount)
    } catch (err) {
      console.error('Ошибка обновления счета:', err)
    } finally {
      setLoading(false)
    }
  }

  const handleTransactionSuccess = () => {
    refreshAccount()
  }

  return (
    <div className="account-details">
      <div className="card">
        <div className="card-header">
          <button onClick={onBack} className="btn-back">
            ← Назад
          </button>
          <button onClick={refreshAccount} className="btn-secondary" disabled={loading}>
            {loading ? 'Обновление...' : 'Обновить'}
          </button>
        </div>

        <div className="account-info">
          <div className="account-info-header">
            <h2>{account.owner_name}</h2>
            <span className="account-id-full">ID: {account.id}</span>
          </div>

          <div className="account-balance-large">
            <span className="balance-label">Баланс</span>
            <div className="balance-value">
              <span className="amount">
                {account.balance.toLocaleString('ru-RU', {
                  minimumFractionDigits: 2,
                  maximumFractionDigits: 2,
                })}
              </span>
              <span className="currency">{account.currency}</span>
            </div>
          </div>

          <div className="account-meta">
            <div className="meta-item">
              <span className="meta-label">Валюта:</span>
              <span className="meta-value">{account.currency}</span>
            </div>
            <div className="meta-item">
              <span className="meta-label">Создан:</span>
              <span className="meta-value">
                {new Date(account.created_at).toLocaleString('ru-RU')}
              </span>
            </div>
            <div className="meta-item">
              <span className="meta-label">Обновлен:</span>
              <span className="meta-value">
                {new Date(account.updated_at).toLocaleString('ru-RU')}
              </span>
            </div>
          </div>
        </div>
      </div>

      <div className="tabs">
        <button
          className={`tab ${activeTab === 'info' ? 'active' : ''}`}
          onClick={() => setActiveTab('info')}
        >
          Операции
        </button>
        <button
          className={`tab ${activeTab === 'history' ? 'active' : ''}`}
          onClick={() => setActiveTab('history')}
        >
          История
        </button>
      </div>

      {activeTab === 'info' && (
        <TransactionForm account={account} onSuccess={handleTransactionSuccess} />
      )}

      {activeTab === 'history' && (
        <TransactionHistory accountId={account.id} onTransactionUpdate={refreshAccount} />
      )}
    </div>
  )
}

export default AccountDetails

