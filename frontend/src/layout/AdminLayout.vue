<template>
  <el-container class="admin-shell">
    <el-aside width="232px" class="aside">
      <div class="brand">
        <el-icon><Operation /></el-icon>
        <span>GameOps</span>
      </div>
      <el-menu :default-active="$route.path" router class="side-menu" background-color="transparent" text-color="#d0d5dd" active-text-color="#ffffff">
        <template v-for="item in visibleMenus" :key="item.path">
          <el-sub-menu v-if="item.children?.length" :index="item.path">
            <template #title>
              <el-icon><component :is="item.icon" /></el-icon>
              <span>{{ item.title }}</span>
            </template>
            <el-menu-item v-for="child in item.children" :key="child.path" :index="child.path">
              <el-icon><component :is="child.icon" /></el-icon>
              <span>{{ child.title }}</span>
            </el-menu-item>
          </el-sub-menu>
          <el-menu-item v-else :index="item.path">
            <el-icon><component :is="item.icon" /></el-icon>
            <span>{{ item.title }}</span>
          </el-menu-item>
        </template>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header class="topbar">
        <div>
          <div class="page-title">{{ $route.meta?.title || '后台' }}</div>
          <div class="page-subtitle">游戏运营管理后台 MVP</div>
        </div>
        <div class="top-actions">
          <el-switch v-model="dark" inline-prompt active-text="暗" inactive-text="亮" @change="toggleTheme" />
          <el-dropdown>
            <el-button>
              <el-icon><User /></el-icon>
              {{ userName }}
            </el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item @click="logout">退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>
      <el-main class="main">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { menuRoutes } from '../router'
import { useUserStore } from '../store/user'

const router = useRouter()
const store = useUserStore()
const dark = ref(document.documentElement.classList.contains('dark'))

const visibleMenus = computed(() => {
  const filter = (items) => items
    .filter((item) => store.hasPermission(item.permission))
    .map((item) => ({ ...item, children: item.children ? filter(item.children) : undefined }))
    .filter((item) => !item.children || item.children.length > 0)
  return filter(menuRoutes)
})

const userName = computed(() => store.user?.nickname || store.user?.username || 'admin')

function toggleTheme(value) {
  document.documentElement.classList.toggle('dark', value)
}

function logout() {
  store.logout()
  router.replace('/login')
}
</script>

<style scoped>
.admin-shell {
  min-height: 100vh;
}

.aside {
  background: var(--nav);
}

.brand {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 58px;
  padding: 0 18px;
  color: white;
  font-size: 18px;
  font-weight: 700;
}

.side-menu {
  border-right: 0;
}

.topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 58px;
  background: var(--panel);
  border-bottom: 1px solid var(--border);
}

.page-title {
  font-size: 16px;
  font-weight: 700;
}

.page-subtitle {
  color: var(--muted);
  font-size: 12px;
  margin-top: 2px;
}

.top-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

.main {
  min-width: 0;
  padding: 16px;
}
</style>
