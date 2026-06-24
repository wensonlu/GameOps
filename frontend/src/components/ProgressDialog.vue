<template>
  <el-dialog :model-value="modelValue" title="任务进度" width="520px" @close="close">
    <div v-if="progress" class="progress-body">
      <el-progress :percentage="Number(progress.percent || 0)" :status="progress.failed > 0 ? 'warning' : undefined" />
      <div class="metrics">
        <div><span>总数</span><strong>{{ progress.total }}</strong></div>
        <div><span>成功</span><strong>{{ progress.success }}</strong></div>
        <div><span>失败</span><strong>{{ progress.failed }}</strong></div>
        <div><span>已处理</span><strong>{{ progress.processed }}</strong></div>
      </div>
      <div class="hint">更新时间：{{ progress.updatedAt || '-' }}</div>
    </div>
    <template #footer>
      <el-button @click="$emit('showFailures')">失败明细</el-button>
      <el-button type="primary" @click="close">关闭</el-button>
    </template>
  </el-dialog>
</template>

<script setup>
import { onBeforeUnmount, watch } from 'vue'

const props = defineProps({
  modelValue: { type: Boolean, default: false },
  progress: { type: Object, default: null },
  poll: { type: Function, required: true }
})
const emit = defineEmits(['update:modelValue', 'showFailures'])

let timer = null

watch(() => props.modelValue, (visible) => {
  if (visible) {
    props.poll()
    timer = window.setInterval(props.poll, 2000)
  } else {
    stop()
  }
})

function stop() {
  if (timer) {
    window.clearInterval(timer)
    timer = null
  }
}

function close() {
  stop()
  emit('update:modelValue', false)
}

onBeforeUnmount(stop)
</script>

<style scoped>
.progress-body {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.metrics {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 10px;
}

.metrics div {
  padding: 10px;
  border: 1px solid var(--border);
  border-radius: 8px;
}

.metrics span {
  display: block;
  color: var(--muted);
  font-size: 12px;
}

.metrics strong {
  display: block;
  margin-top: 6px;
  font-size: 18px;
}

.hint {
  color: var(--muted);
  font-size: 12px;
}
</style>
