<template>
  <div class="page">
    <div class="stat-grid">
      <div v-for="item in statsItems" :key="item.label" class="stat-tile">
        <div class="stat-label">{{ item.label }}</div>
        <div class="stat-value">{{ item.value }}</div>
      </div>
    </div>
    <div class="content-panel">
      <div class="chart-title">7日新增</div>
      <div class="line-chart">
        <div v-for="point in stats.sevenDayNew || []" :key="point.date" class="bar-wrap">
          <div class="bar" :style="{ height: `${Math.max(8, point.value * 4)}px` }"></div>
          <span>{{ point.date }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive } from 'vue'
import { dashboardStats } from '../api/modules'

const stats = reactive({})
const statsItems = computed(() => [
  { label: '总注册用户', value: stats.totalUsers || 0 },
  { label: '今日新增', value: stats.todayNew || 0 },
  { label: '今日充值', value: `¥${Number(stats.todayRecharge || 0).toFixed(2)}` },
  { label: '在线玩家', value: stats.onlinePlayers || 0 }
])

onMounted(async () => {
  Object.assign(stats, await dashboardStats())
})
</script>

<style scoped>
.chart-title {
  font-weight: 700;
  margin-bottom: 14px;
}

.line-chart {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  align-items: end;
  min-height: 220px;
  gap: 12px;
}

.bar-wrap {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  min-height: 190px;
}

.bar {
  width: 48px;
  max-height: 170px;
  border-radius: 6px 6px 2px 2px;
  background: linear-gradient(180deg, #2563eb, #10b981);
}

.bar-wrap span {
  color: var(--muted);
  font-size: 12px;
}
</style>
