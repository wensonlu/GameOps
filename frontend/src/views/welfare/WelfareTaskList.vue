<template>
  <div class="page">
    <SearchBar :model="query" @search="load" @reset="reset">
      <el-form-item label="状态">
        <el-select v-model="query.status" clearable placeholder="全部" style="width: 150px">
          <el-option v-for="item in statusOptions" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
      </el-form-item>
      <el-form-item label="开始时间">
        <el-date-picker v-model="query.startAt" type="datetime" value-format="YYYY-MM-DD HH:mm:ss" placeholder="开始时间" />
      </el-form-item>
      <el-form-item label="结束时间">
        <el-date-picker v-model="query.endAt" type="datetime" value-format="YYYY-MM-DD HH:mm:ss" placeholder="结束时间" />
      </el-form-item>
      <template #actions>
        <el-button type="primary" :icon="Plus" @click="openCreate">创建任务</el-button>
      </template>
    </SearchBar>

    <DataTable v-model:page-num="page.pageNum" v-model:page-size="page.pageSize" :data="rows" :total="total" :loading="loading" @change="load">
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="taskName" label="任务名称" min-width="180" />
      <el-table-column label="范围" width="120">
        <template #default="{ row }">{{ scopeLabel(row) }}</template>
      </el-table-column>
      <el-table-column prop="mailTitle" label="邮件标题" min-width="160" />
      <el-table-column prop="executeAt" label="执行时间" min-width="180" />
      <el-table-column label="状态" width="110">
        <template #default="{ row }">
          <el-tag :type="statusTag(row.status)">{{ statusText(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="进度" width="160">
        <template #default="{ row }">
          {{ row.successCount }}/{{ row.totalCount }} 成功，失败 {{ row.failCount }}
        </template>
      </el-table-column>
      <el-table-column label="道具" min-width="180">
        <template #default="{ row }">
          <el-tag v-for="item in row.items || []" :key="item.id" size="small" style="margin-right: 4px">
            {{ item.itemName }} x{{ item.amount }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="300" fixed="right">
        <template #default="{ row }">
          <el-button size="small" :icon="TrendCharts" @click="showProgress(row)">进度</el-button>
          <el-button size="small" :icon="Document" @click="showFailures(row)">失败</el-button>
          <el-button size="small" type="warning" :disabled="row.status !== 1" @click="cancelTask(row)">取消</el-button>
          <el-button size="small" type="success" :disabled="row.failCount === 0" @click="retryTask(row)">补发</el-button>
        </template>
      </el-table-column>
    </DataTable>

    <FormDialog v-model="createVisible" title="创建批量福利任务" :loading="saving" @confirm="submitCreate">
      <el-form :model="form" label-width="110px">
        <div class="form-grid">
          <el-form-item label="任务名称">
            <el-input v-model="form.taskName" />
          </el-form-item>
          <el-form-item label="发放范围">
            <el-select v-model="form.scopeType" style="width: 100%">
              <el-option label="全服" :value="1" />
              <el-option label="指定渠道" :value="2" />
              <el-option label="指定区服" :value="3" />
              <el-option label="等级筛选" :value="4" />
            </el-select>
          </el-form-item>
          <el-form-item v-if="form.scopeType === 2" label="渠道标识">
            <el-input v-model="form.channelCode" placeholder="official/android/ios" />
          </el-form-item>
          <el-form-item v-if="form.scopeType === 3" label="区服ID">
            <el-input-number v-model="form.serverId" :min="1" style="width: 100%" />
          </el-form-item>
          <el-form-item v-if="form.scopeType === 4" label="最低等级">
            <el-input-number v-model="form.minLevel" :min="1" style="width: 100%" />
          </el-form-item>
          <el-form-item label="执行模式">
            <el-segmented v-model="form.execMode" :options="execOptions" />
          </el-form-item>
          <el-form-item v-if="form.execMode === 2" label="执行时间">
            <el-date-picker v-model="form.executeAt" type="datetime" value-format="YYYY-MM-DD HH:mm:ss" style="width: 100%" />
          </el-form-item>
          <el-form-item label="发放上限">
            <el-input-number v-model="form.limitCount" :min="0" style="width: 100%" />
          </el-form-item>
          <el-form-item class="full-row" label="邮件标题">
            <el-input v-model="form.mailTitle" />
          </el-form-item>
          <el-form-item class="full-row" label="邮件正文">
            <el-input v-model="form.mailContent" type="textarea" :rows="4" />
          </el-form-item>
          <el-form-item class="full-row" label="发放道具">
            <div style="width: 100%">
              <div v-for="(item, index) in form.items" :key="index" class="item-row">
                <el-input-number v-model="item.itemId" :min="1" placeholder="道具ID" />
                <el-input v-model="item.itemName" placeholder="道具名" />
                <el-input-number v-model="item.amount" :min="1" placeholder="数量" />
                <el-button :icon="Delete" circle @click="removeItem(index)" />
              </div>
              <el-button :icon="Plus" @click="addItem">添加道具</el-button>
            </div>
          </el-form-item>
        </div>
      </el-form>
    </FormDialog>

    <ProgressDialog v-model="progressVisible" :progress="progress" :poll="pollProgress" @show-failures="openFailureDialog" />

    <el-dialog v-model="failureVisible" title="失败玩家明细" width="760px">
      <DataTable v-model:page-num="failPage.pageNum" v-model:page-size="failPage.pageSize" :data="failures" :total="failTotal" :loading="failLoading" @change="loadFailures">
        <el-table-column prop="uid" label="UID" width="140" />
        <el-table-column prop="roleId" label="角色ID" width="120" />
        <el-table-column prop="reason" label="失败原因" min-width="260" />
        <el-table-column prop="retryCount" label="重试次数" width="100" />
        <el-table-column prop="status" label="状态" width="100" />
      </DataTable>
      <template #footer>
        <el-button @click="exportFailures">导出失败UID</el-button>
        <el-button type="primary" @click="failureVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Delete, Document, Plus, TrendCharts } from '@element-plus/icons-vue'
import SearchBar from '../../components/SearchBar.vue'
import DataTable from '../../components/DataTable.vue'
import FormDialog from '../../components/FormDialog.vue'
import ProgressDialog from '../../components/ProgressDialog.vue'
import {
  cancelWelfareTask,
  createWelfareTask,
  retryWelfareTask,
  welfareFailures,
  welfareProgress,
  welfareTasks
} from '../../api/modules'

const statusOptions = [
  { label: '待执行', value: 1 },
  { label: '执行中', value: 2 },
  { label: '执行完成', value: 3 },
  { label: '执行失败', value: 4 },
  { label: '已取消', value: 5 },
  { label: '已中断', value: 6 }
]
const execOptions = [
  { label: '立即执行', value: 1 },
  { label: '定时执行', value: 2 }
]

const query = reactive({ status: '', startAt: '', endAt: '' })
const page = reactive({ pageNum: 1, pageSize: 10 })
const rows = ref([])
const total = ref(0)
const loading = ref(false)

const createVisible = ref(false)
const saving = ref(false)
const form = reactive(defaultForm())

const progressVisible = ref(false)
const currentTask = ref(null)
const progress = ref(null)

const failureVisible = ref(false)
const failLoading = ref(false)
const failures = ref([])
const failTotal = ref(0)
const failPage = reactive({ pageNum: 1, pageSize: 10 })

onMounted(load)

async function load() {
  loading.value = true
  try {
    const data = await welfareTasks({ ...query, ...page })
    rows.value = data.list || []
    total.value = data.total || 0
  } finally {
    loading.value = false
  }
}

function reset() {
  Object.assign(query, { status: '', startAt: '', endAt: '' })
  page.pageNum = 1
  load()
}

function openCreate() {
  Object.assign(form, defaultForm())
  createVisible.value = true
}

async function submitCreate() {
  await ElMessageBox.confirm('确认创建福利发放任务？', '二次确认', { type: 'warning' })
  saving.value = true
  try {
    await createWelfareTask({ ...form, items: form.items.map((item) => ({ ...item })) })
    ElMessage.success('任务已创建，调度器会自动执行')
    createVisible.value = false
    load()
  } finally {
    saving.value = false
  }
}

async function cancelTask(row) {
  await ElMessageBox.confirm('确认取消该待执行任务？', '二次确认', { type: 'warning' })
  await cancelWelfareTask(row.id)
  ElMessage.success('已取消')
  load()
}

async function retryTask(row) {
  await ElMessageBox.confirm('确认对失败玩家创建补发任务？', '二次确认', { type: 'warning' })
  await retryWelfareTask(row.id)
  ElMessage.success('补发任务已创建')
  load()
}

function showProgress(row) {
  currentTask.value = row
  progress.value = null
  progressVisible.value = true
}

async function pollProgress() {
  if (!currentTask.value) return
  progress.value = await welfareProgress(currentTask.value.id)
  if ([3, 4, 5, 6].includes(progress.value.status)) {
    load()
  }
}

function showFailures(row) {
  currentTask.value = row
  openFailureDialog()
}

function openFailureDialog() {
  failPage.pageNum = 1
  failureVisible.value = true
  loadFailures()
}

async function loadFailures() {
  if (!currentTask.value) return
  failLoading.value = true
  try {
    const data = await welfareFailures(currentTask.value.id, failPage)
    failures.value = data.list || []
    failTotal.value = data.total || 0
  } finally {
    failLoading.value = false
  }
}

function exportFailures() {
  const content = failures.value.map((item) => item.uid).join('\n')
  const blob = new Blob([content], { type: 'text/plain;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = `welfare_fail_${currentTask.value?.id || 'task'}.txt`
  link.click()
  URL.revokeObjectURL(url)
}

function addItem() {
  form.items.push({ itemId: 1, itemName: '', amount: 1 })
}

function removeItem(index) {
  if (form.items.length === 1) return
  form.items.splice(index, 1)
}

function defaultForm() {
  return {
    taskName: '',
    scopeType: 1,
    channelCode: '',
    serverId: 1,
    minLevel: 1,
    mailTitle: '',
    mailContent: '',
    execMode: 1,
    executeAt: '',
    limitCount: 0,
    items: [{ itemId: 1, itemName: '元宝', amount: 100 }]
  }
}

function statusText(status) {
  return statusOptions.find((item) => item.value === status)?.label || status
}

function statusTag(status) {
  return { 1: 'info', 2: 'warning', 3: 'success', 4: 'danger', 5: 'info', 6: 'danger' }[status] || 'info'
}

function scopeLabel(row) {
  if (row.scopeType === 2) return `渠道 ${row.channelCode}`
  if (row.scopeType === 3) return `区服 ${row.serverId}`
  if (row.scopeType === 4) return `等级 ≥ ${row.minLevel}`
  if (row.scopeType === 5) return '失败补发'
  return '全服'
}
</script>
