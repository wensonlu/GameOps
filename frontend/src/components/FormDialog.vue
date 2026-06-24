<template>
  <el-dialog :model-value="modelValue" :title="title" width="680px" destroy-on-close @close="$emit('update:modelValue', false)">
    <slot />
    <template #footer>
      <el-button @click="$emit('update:modelValue', false)">取消</el-button>
      <el-button type="primary" :loading="loading" @click="$emit('confirm')">确认</el-button>
    </template>
  </el-dialog>
</template>

<script setup>
defineProps({
  modelValue: { type: Boolean, default: false },
  title: { type: String, default: '' },
  loading: { type: Boolean, default: false }
})
defineEmits(['update:modelValue', 'confirm'])
</script>
