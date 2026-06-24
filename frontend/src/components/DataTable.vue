<template>
  <div class="table-wrap">
    <el-table v-loading="loading" :data="data" stripe border style="width: 100%">
      <slot />
    </el-table>
    <div class="pager">
      <el-pagination
        layout="total, sizes, prev, pager, next, jumper"
        :total="total"
        :current-page="pageNum"
        :page-size="pageSize"
        :page-sizes="[10, 20, 50, 100]"
        @current-change="$emit('update:pageNum', $event); $emit('change')"
        @size-change="$emit('update:pageSize', $event); $emit('change')"
      />
    </div>
  </div>
</template>

<script setup>
defineProps({
  data: { type: Array, default: () => [] },
  total: { type: Number, default: 0 },
  pageNum: { type: Number, default: 1 },
  pageSize: { type: Number, default: 10 },
  loading: { type: Boolean, default: false }
})
defineEmits(['update:pageNum', 'update:pageSize', 'change'])
</script>

<style scoped>
.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 14px;
}
</style>
