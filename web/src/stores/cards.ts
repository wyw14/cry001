import { defineStore } from 'pinia'
import { api } from '../services/api'
import type { Card, Page } from '../types'

export const useCardsStore = defineStore('cards', {
  state: () => ({ items: [] as Card[], loading: false, query: '' }),
  actions: {
    async search(workspaceID: string) {
      this.loading = true
      try {
        const { data } = await api.get<Page<Card>>(`/workspaces/${workspaceID}/cards`, { params: { q: this.query, page: 1, page_size: 50 } })
        this.items = data.items
      } finally { this.loading = false }
    },
    async create(workspaceID: string, card: Pick<Card, 'title'|'body'|'type'|'visibility'|'priority'|'tags'>) {
      const { data } = await api.post(`/workspaces/${workspaceID}/cards`, card, { headers: { 'Idempotency-Key': crypto.randomUUID() } })
      this.items.unshift(data)
    }
  }
})
