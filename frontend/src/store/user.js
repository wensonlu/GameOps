import { defineStore } from 'pinia'
import { currentUser, login as loginApi } from '../api/auth'

export const useUserStore = defineStore('user', {
  state: () => ({
    token: localStorage.getItem('gameops_token') || '',
    user: null,
    permissions: JSON.parse(localStorage.getItem('gameops_permissions') || '[]')
  }),
  getters: {
    isLogin: (state) => Boolean(state.token),
    hasPermission: (state) => (permission) => !permission || state.permissions.includes(permission)
  },
  actions: {
    async login(payload) {
      const data = await loginApi(payload)
      this.token = data.token
      this.user = data
      this.permissions = data.permissions || []
      localStorage.setItem('gameops_token', data.token)
      localStorage.setItem('gameops_permissions', JSON.stringify(this.permissions))
    },
    async loadCurrent() {
      if (!this.token) return
      const data = await currentUser()
      this.user = data
      this.permissions = data.permissions || []
      localStorage.setItem('gameops_permissions', JSON.stringify(this.permissions))
    },
    logout() {
      this.token = ''
      this.user = null
      this.permissions = []
      localStorage.removeItem('gameops_token')
      localStorage.removeItem('gameops_permissions')
    }
  }
})
