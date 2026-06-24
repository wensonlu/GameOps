<template>
  <div class="toolbar">
    <el-form :inline="true" :model="model" class="search-form">
      <slot />
    </el-form>
    <div class="actions">
      <el-button :icon="Refresh" @click="$emit('reset')">重置</el-button>
      <el-button type="primary" :icon="Search" @click="$emit('search')">搜索</el-button>
      <slot name="actions" />
    </div>
  </div>
</template>

<script setup>
import { Refresh, Search } from '@element-plus/icons-vue'

defineProps({
  model: { type: Object, required: true }
})
defineEmits(['search', 'reset'])
</script>

<style scoped>
.search-form {
  flex: 1;
}

.actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
</style>
