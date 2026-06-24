import request from './request'

export const dashboardStats = () => request.get('/dashboard/stats')

export const adminList = (params) => request.get('/system/admins', { params })
export const saveAdmin = (data) => request[data.id ? 'put' : 'post']('/system/admins', data)
export const resetAdminPassword = (id, password) => request.post(`/system/admins/${id}/reset-password`, { password })
export const roleList = (params) => request.get('/system/roles', { params })
export const saveRole = (data) => request[data.id ? 'put' : 'post']('/system/roles', data)
export const menuList = () => request.get('/system/menus')
export const saveMenu = (data) => request[data.id ? 'put' : 'post']('/system/menus', data)

export const playerAccounts = (params) => request.get('/players/accounts', { params })
export const updatePlayerStatus = (data) => request.post('/players/accounts/status', data)
export const playerRoles = (params) => request.get('/players/roles', { params })
export const playerAssets = (uid) => request.get(`/players/assets/${uid}`)
export const playerLogs = (params) => request.get('/players/logs', { params })

export const rechargeOrders = (params) => request.get('/orders/recharges', { params })
export const refundOrder = (data) => request.post('/orders/refund', data)
export const orderStats = () => request.get('/orders/stats')

export const sendItem = (data) => request.post('/gm/items/send', data)
export const mails = (params) => request.get('/gm/mails', { params })
export const sendMail = (data) => request.post('/gm/mails/send', data)
export const announcements = (params) => request.get('/gm/announcements', { params })
export const saveAnnouncement = (data) => request[data.id ? 'put' : 'post']('/gm/announcements', data)

export const servers = (params) => request.get('/servers', { params })
export const saveServer = (data) => request[data.id ? 'put' : 'post']('/servers', data)
export const channels = (params) => request.get('/channels', { params })
export const saveChannel = (data) => request[data.id ? 'put' : 'post']('/channels', data)

export const welfareTasks = (params) => request.get('/welfare/tasks', { params })
export const createWelfareTask = (data) => request.post('/welfare/tasks', data)
export const cancelWelfareTask = (id) => request.post(`/welfare/tasks/${id}/cancel`)
export const welfareProgress = (id) => request.get(`/welfare/tasks/${id}/progress`)
export const welfareFailures = (id, params) => request.get(`/welfare/tasks/${id}/failures`, { params })
export const retryWelfareTask = (id) => request.post(`/welfare/tasks/${id}/retry`)
