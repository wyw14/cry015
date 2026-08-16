import { defineStore } from 'pinia'
import { api } from '../services/api'
import type { Parcel, Page } from '../types'

export const useParcelsStore = defineStore('parcels', {
  state: () => ({ items: [] as Parcel[], loading: false, query: '' }),
  actions: {
    async search(siteID: string) {
      this.loading = true
      try {
        const { data } = await api.get<Page<Parcel>>(`/sites/${siteID}/parcels`, { params: { q: this.query, page: 1, page_size: 50 } })
        this.items = data.items
      } finally { this.loading = false }
    },
    async create(siteID: string, parcel: Pick<Parcel, 'title'|'body'|'type'|'visibility'|'priority'|'tags'>) {
      const { data } = await api.post(`/sites/${siteID}/parcels`, parcel, { headers: { 'Idempotency-Key': crypto.randomUUID() } })
      this.items.unshift(data)
    }
  }
})
