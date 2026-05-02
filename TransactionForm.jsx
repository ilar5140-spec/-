import React, { useState } from 'react'
import { transactionsAPI, accountsAPI } from '../api/client'
import './TransactionForm.css'

function TransactionForm({ account, onSuccess }) {
  const [operation, setOperation] = useState('deposit')
  const [formData, setFormData] = useState({
    amount: '',
    description: '',
    to_account_id: '',
  })
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState(null)
  const [accounts, setAccounts] = useState([])

  React.useEffect(() => {
    if (operation === 'transfer') {
      loadAccounts()
    }
  }, [operation])

  const loadAccounts = async () => {
    try {
      const response = await accountsAPI.getAll()
      // Исключаем текущий счет из списка
      const filtered = response.data.filter((acc) => acc.id !== account.id)
      setAccounts(filtered)
    } catch (err) {
      console.error('Ошибка загрузки счетов:', err)
    }
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setLoading(true)
    setError(null)

    try {
      let response
      const amount = parseFloat(formData.amount)

      if (operation === 'deposit') {
        response = await transactionsAPI.deposit(account.id, {
          amount,
          description: formData.description,
        })
      } else if (operation === 'withdraw') {
        response = await transactionsAPI.withdraw(account.id, {
          amount,
          description: formData.description,
        })
      } else if (operation === 'transfer') {
        if (!formData.to_account_id) {
          setError('Выберите счет получателя')
          setLoading(false)
          return
        }
        response = await transactionsAPI.transfer(account.id, {
          to_account_id: formData.to_account_id,
          amount,
          description: formData.description,
        })
      }

      // Очищаем форму
      setFormData({
        amount: '',
        description: '',
        to_account_id: '',
      })
      setError(null)
      onSuccess()
    } catch (err) {
      setError(err.response?.data?.error || 'Ошибка выполнения операции')
    } finally {
      setLoading(false)
    }
  }

  const handleChange = (e) => {
    const { name, value } = e.target
    setFormData((prev) => ({
      ...prev,
      [name]: value,
    }))
  }

  return (
    <div className="card">
      <div className="card-header">
        <h2>Выполнить операцию</h2>
      </div>

      <div className="operation-tabs">
        <button
          type="button"
          className={`op-tab ${operation === 'deposit' ? 'active' : ''}`}
          onClick={() => {
            setOperation('deposit')
            setError(null)
          }}
        >
          Пополнить
        </button>
        <button
          type="button"
          className={`op-tab ${operation === 'withdraw' ? 'active' : ''}`}
          onClick={() => {
            setOperation('withdraw')
            setError(null)
          }}
        >
          Снять
        </button>
        <button
          type="button"
          className={`op-tab ${operation === 'transfer' ? 'active' : ''}`}
          onClick={() => {
            setOperation('transfer')
            setError(null)
          }}
        >
          Перевести
        </button>
      </div>

      <form onSubmit={handleSubmit} className="transaction-form">
        {error && <div className="error-message">{error}</div>}

        {operation === 'transfer' && (
          <div className="form-group">
            <label htmlFor="to_account_id">Счет получателя *</label>
            <select
              id="to_account_id"
              name="to_account_id"
              value={formData.to_account_id}
              onChange={handleChange}
              required
            >
              <option value="">Выберите счет</option>
              {accounts.map((acc) => (
                <option key={acc.id} value={acc.id}>
                  {acc.owner_name} ({acc.balance} {acc.currency}) - {acc.id.slice(0, 8)}...
                </option>
              ))}
            </select>
          </div>
        )}

        <div className="form-group">
          <label htmlFor="amount">Сумма *</label>
          <input
            type="number"
            id="amount"
            name="amount"
            value={formData.amount}
            onChange={handleChange}
            required
            min="0.01"
            step="0.01"
            placeholder="0.00"
          />
        </div>

        <div className="form-group">
          <label htmlFor="description">Описание</label>
          <textarea
            id="description"
            name="description"
            value={formData.description}
            onChange={handleChange}
            rows="3"
            placeholder="Описание операции (необязательно)"
          />
        </div>

        <div className="form-actions">
          <button type="submit" className="btn-primary" disabled={loading}>
            {loading
              ? 'Выполнение...'
              : operation === 'deposit'
              ? 'Пополнить'
              : operation === 'withdraw'
              ? 'Снять'
              : 'Перевести'}
          </button>
        </div>
      </form>
    </div>
  )
}

export default TransactionForm

