import { createRouter, createWebHistory } from 'vue-router'
import { useUserStore } from '../store/user'
import Layout from '../layout/AdminLayout.vue'
import Login from '../views/Login.vue'
import Dashboard from '../views/Dashboard.vue'
import WelfareTaskList from '../views/welfare/WelfareTaskList.vue'
import SimpleCrudPage from '../views/SimpleCrudPage.vue'

export const menuRoutes = [
  { path: '/dashboard', title: '首页看板', icon: 'DataLine', permission: 'dashboard:view', component: Dashboard },
  {
    path: '/system',
    title: '系统权限',
    icon: 'Setting',
    permission: 'system:view',
    children: [
      { path: '/system/admins', title: '管理员账号', icon: 'User', permission: 'system:admin:view', metaType: 'admins' },
      { path: '/system/roles', title: '角色管理', icon: 'UserFilled', permission: 'system:role:view', metaType: 'roles' },
      { path: '/system/menus', title: '菜单管理', icon: 'Menu', permission: 'system:menu:view', metaType: 'menus' },
      { path: '/system/profile', title: '个人中心', icon: 'Avatar', permission: 'system:profile:view', metaType: 'profile' }
    ]
  },
  {
    path: '/player',
    title: '玩家管理',
    icon: 'User',
    permission: 'player:view',
    children: [
      { path: '/player/accounts', title: '玩家账号', icon: 'User', permission: 'player:account:view', metaType: 'playerAccounts' },
      { path: '/player/roles', title: '角色列表', icon: 'Avatar', permission: 'player:role:view', metaType: 'playerRoles' },
      { path: '/player/logs', title: '玩家日志', icon: 'Document', permission: 'player:log:view', metaType: 'playerLogs' }
    ]
  },
  {
    path: '/order',
    title: '充值财务',
    icon: 'Money',
    permission: 'order:view',
    children: [
      { path: '/order/recharges', title: '充值订单', icon: 'Tickets', permission: 'order:recharge:view', metaType: 'recharges' }
    ]
  },
  {
    path: '/gm',
    title: 'GM工具',
    icon: 'Tools',
    permission: 'gm:view',
    children: [
      { path: '/gm/items', title: '道具发放', icon: 'Present', permission: 'gm:item:view', metaType: 'itemSend' },
      { path: '/gm/mails', title: '游戏邮件', icon: 'Message', permission: 'gm:mail:view', metaType: 'mails' },
      { path: '/gm/announcements', title: '全服公告', icon: 'Bell', permission: 'gm:announcement:view', metaType: 'announcements' }
    ]
  },
  {
    path: '/server',
    title: '区服渠道',
    icon: 'Connection',
    permission: 'server:view',
    children: [
      { path: '/server/list', title: '游戏区服', icon: 'Connection', permission: 'server:list:view', metaType: 'servers' },
      { path: '/server/channels', title: '渠道配置', icon: 'Grid', permission: 'server:channel:view', metaType: 'channels' }
    ]
  },
  {
    path: '/welfare',
    title: '福利任务',
    icon: 'Gift',
    permission: 'welfare:view',
    children: [
      { path: '/welfare/tasks', title: '批量福利任务', icon: 'Gift', permission: 'welfare:task:view', component: WelfareTaskList }
    ]
  }
]

const childRoutes = []
for (const item of menuRoutes) {
  if (item.component) {
    childRoutes.push({ path: item.path, component: item.component, meta: item })
  }
  for (const child of item.children || []) {
    childRoutes.push({
      path: child.path,
      component: child.component || SimpleCrudPage,
      meta: child
    })
  }
}

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', component: Login },
    {
      path: '/',
      component: Layout,
      redirect: '/dashboard',
      children: childRoutes
    }
  ]
})

router.beforeEach(async (to, from, next) => {
  const store = useUserStore()
  if (to.path === '/login') {
    next()
    return
  }
  if (!store.isLogin) {
    next('/login')
    return
  }
  if (!store.user) {
    try {
      await store.loadCurrent()
    } catch {
      store.logout()
      next('/login')
      return
    }
  }
  const permission = to.meta?.permission
  if (permission && !store.hasPermission(permission)) {
    next('/dashboard')
    return
  }
  next()
})

export default router
