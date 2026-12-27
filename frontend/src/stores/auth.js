import { defineStore } from 'pinia'
import { api } from '../api'

export const useAuthStore = defineStore('auth', {
  state: () => ({ user: null, loaded: false }),
  actions: {
    // Hanya untuk tampilan; pemeriksaan izin sebenarnya ada di backend.
    can(permission) { return this.user?.permissions.includes(permission) ?? false },
    async load() {
      try {
        this.user = await api('/me')
      } catch (e) {
        if (e.status !== 401) throw e
        this.user = null
      }
      this.loaded = true
    },
    async login(username, password) {
      this.user = await api('/login', { method: 'POST', body: { username, password } })
      this.loaded = true
    },
    async logout() {
      await api('/logout', { method: 'POST' })
      this.user = null
    },
  },
})
