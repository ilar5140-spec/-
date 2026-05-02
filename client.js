import axios from 'axios'

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8081/api'

const client = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
})

// Accounts API
export const accountsAPI = {
  getAll: () => client.get('/accounts'),
  getById: (id) => client.get(`/accounts/${id}`),
  getBalance: (id) => client.get(`/accounts/${id}/balance`),
  create: (data) => client.post('/accounts', data),
}

// Transactions API
export const transactionsAPI = {
  deposit: (accountId, data) => 
    client.post(`/accounts/${accountId}/deposit`, data),
  withdraw: (accountId, data) => 
    client.post(`/accounts/${accountId}/withdraw`, data),
  transfer: (accountId, data) => 
    client.post(`/accounts/${accountId}/transfer`, data),
  getHistory: (accountId) => 
    client.get(`/accounts/${accountId}/transactions`),
}

export default client

