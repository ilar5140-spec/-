import React, { useState } from 'react'
import { accountsAPI } from '../api/client'
import './AccountForm.css'

function AccountForm({ onSuccess, onCancel }) {
  const [formData, setFormData] = useState({
    owner_name: '',
    currency: 'RUB',
    initial_balance: 0,
  })
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState(null)

  const handleSubmit = async (e) => {
    e.preventDefault()
    setLoading(true)
    setError(null)

    try {
      await accountsAPI.create(formData)
      onSuccess()
    } catch (err) {
      setError(err.response?.data?.error || 'Ошибка создания счета')
    } finally {
      setLoading(false)
    }
  }

  const handleChange = (e) => {
    const { name, value } = e.target
    setFormData((prev) => ({
      ...prev,
      [name]: name === 'initial_balance' ? parseFloat(value) || 0 : value,
    }))
  }

  return (
    <div className="card">
      <div className="card-header">
        <h2>Создать новый счет</h2>
      </div>
      <form onSubmit={handleSubmit} className="account-form">
        {error && <div className="error-message">{error}</div>}

        <div className="form-group">
          <label htmlFor="owner_name">Имя владельца *</label>
          <input
            type="text"
            id="owner_name"
            name="owner_name"
            value={formData.owner_name}
            onChange={handleChange}
            required
            placeholder="Иван Иванов"
          />
        </div>

        <div className="form-group">
          <label htmlFor="currency">Валюта</label>
          <select
            id="currency"
            name="currency"
            value={formData.currency}
            onChange={handleChange}
          >
            <option value="RUB">RUB (Российский рубль)</option>
            <option value="USD">USD (Доллар США)</option>
            <option value="EUR">EUR (Евро)</option>
          </select>
        </div>

        <div className="form-group">
          <label htmlFor="initial_balance">Начальный баланс</label>
          <input
            type="number"
            id="initial_balance"
            name="initial_balance"
            value={formData.initial_balance}
            onChange={handleChange}
            min="0"
            step="0.01"
            placeholder="0.00"
          />
        </div>

        <div className="form-actions">
          <button type="button" onClick={onCancel} className="btn-secondary">
            Отмена
          </button>
          <button type="submit" className="btn-primary" disabled={loading}>
            {loading ? 'Создание...' : 'Создать счет'}
          </button>
        </div>
      </form>
    </div>
  )
}

export default AccountForm

