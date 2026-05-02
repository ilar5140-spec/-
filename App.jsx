import React, { useState } from 'react'
import './App.css'
import AccountList from './components/AccountList'
import AccountForm from './components/AccountForm'
import AccountDetails from './components/AccountDetails'
import TransactionForm from './components/TransactionForm'
import TransactionHistory from './components/TransactionHistory'

function App() {
  const [selectedAccount, setSelectedAccount] = useState(null)
  const [view, setView] = useState('accounts') // 'accounts', 'create', 'details', 'transactions'

  const handleAccountSelect = (account) => {
    setSelectedAccount(account)
    setView('details')
  }

  const handleBackToAccounts = () => {
    setSelectedAccount(null)
    setView('accounts')
  }

  return (
    <div className="app">
      <header className="app-header">
        <h1>🏦 Банковский сервис</h1>
        <nav className="nav">
          <button 
            onClick={handleBackToAccounts}
            className={view === 'accounts' ? 'active' : ''}
          >
            Все счета
          </button>
          <button 
            onClick={() => setView('create')}
            className={view === 'create' ? 'active' : ''}
          >
            Создать счет
          </button>
        </nav>
      </header>

      <main className="app-main">
        {view === 'accounts' && (
          <AccountList onAccountSelect={handleAccountSelect} />
        )}
        
        {view === 'create' && (
          <AccountForm 
            onSuccess={() => {
              setView('accounts')
            }}
            onCancel={handleBackToAccounts}
          />
        )}

        {view === 'details' && selectedAccount && (
          <AccountDetails 
            account={selectedAccount}
            onBack={handleBackToAccounts}
            onRefresh={(account) => {
              setSelectedAccount(account)
            }}
          />
        )}
      </main>
    </div>
  )
}

export default App

