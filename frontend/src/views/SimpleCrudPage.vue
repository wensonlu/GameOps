<template>
  <div class="page">
    <SearchBar :model="query" @search="load" @reset="reset">
      <el-form-item v-for="field in config.search" :key="field.prop" :label="field.label">
        <el-input v-if="field.type !== 'select'" v-model="query[field.prop]" clearable :placeholder="field.label" />
        <el-select v-else v-model="query[field.prop]" clearable :placeholder="field.label" style="width: 160px">
          <el-option v-for="option in field.options" :key="option.value" :label="option.label" :value="option.value" />
        </el-select>
      </el-form-item>
      <template #actions>
        <el-button v-if="config.form" type="success" :icon="Plus" @click="openForm()">新增</el-button>
      </template>
    </SearchBar>

    <DataTable v-model:page-num="page.pageNum" v-model:page-size="page.pageSize" :data="rows" :total="total" :loading="loading" @change="load">
      <el-table-column v-for="col in config.columns" :key="col.prop" :prop="col.prop" :label="col.label" :min-width="col.width || 120" />
      <el-table-column v-if="config.actions?.length" label="操作" width="260" fixed="right">
        <template #default="{ row }">
          <el-button v-for="action in config.actions" :key="action.name" size="small" :type="action.type || 'primary'" @click="runAction(action, row)">
            {{ action.name }}
          </el-button>
        </template>
      </el-table-column>
    </DataTable>

    <FormDialog v-model="dialogVisible" :title="editing.id ? '编辑' : '新增'" :loading="saving" @confirm="save">
      <el-form :model="editing" label-width="100px">
        <el-form-item v-for="field in config.form || []" :key="field.prop" :label="field.label">
          <el-input-number v-if="field.type === 'number'" v-model="editing[field.prop]" :min="field.min ?? 0" style="width: 100%" />
          <el-input v-else-if="field.type !== 'select'" v-model="editing[field.prop]" :type="field.type === 'textarea' ? 'textarea' : 'text'" />
          <el-select v-else v-model="editing[field.prop]" style="width: 100%">
            <el-option v-for="option in field.options" :key="option.value" :label="option.label" :value="option.value" />
          </el-select>
        </el-form-item>
      </el-form>
    </FormDialog>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import SearchBar from '../components/SearchBar.vue'
import DataTable from '../components/DataTable.vue'
import FormDialog from '../components/FormDialog.vue'
import {
  adminList, announcements, channels, mails, menuList, playerAccounts, playerLogs, playerRoles,
  rechargeOrders, refundOrder, roleList, saveAdmin, saveAnnouncement, saveChannel, saveMenu,
  saveRole, saveServer, sendItem, sendMail, servers, updatePlayerStatus
} from '../api/modules'

const route = useRoute()
const loading = ref(false)
const saving = ref(false)
const rows = ref([])
const total = ref(0)
const page = reactive({ pageNum: 1, pageSize: 10 })
const query = reactive({})
const dialogVisible = ref(false)
const editing = reactive({})

const configs = {
  admins: {
    search: [{ prop: 'username', label: '账号' }],
    columns: [{ prop: 'id', label: 'ID', width: 80 }, { prop: 'username', label: '账号' }, { prop: 'nickname', label: '昵称' }, { prop: 'mobile', label: '手机号' }, { prop: 'status', label: '状态' }],
    form: [{ prop: 'username', label: '账号' }, { prop: 'password', label: '密码' }, { prop: 'nickname', label: '昵称' }, { prop: 'mobile', label: '手机号' }, { prop: 'status', label: '状态', type: 'number', min: 1 }],
    list: adminList,
    save: saveAdmin
  },
  roles: {
    search: [{ prop: 'keyword', label: '关键词' }],
    columns: [{ prop: 'id', label: 'ID' }, { prop: 'roleName', label: '角色名' }, { prop: 'roleCode', label: '编码' }, { prop: 'remark', label: '备注' }, { prop: 'status', label: '状态' }],
    form: [{ prop: 'roleName', label: '角色名' }, { prop: 'roleCode', label: '编码' }, { prop: 'remark', label: '备注' }, { prop: 'status', label: '状态', type: 'number', min: 1 }],
    list: roleList,
    save: saveRole
  },
  menus: {
    search: [],
    columns: [{ prop: 'id', label: 'ID' }, { prop: 'name', label: '名称' }, { prop: 'path', label: '路径' }, { prop: 'permission', label: '权限' }, { prop: 'type', label: '类型' }],
    form: [{ prop: 'parentId', label: '父级ID', type: 'number' }, { prop: 'name', label: '名称' }, { prop: 'path', label: '路径' }, { prop: 'component', label: '组件' }, { prop: 'permission', label: '权限' }, { prop: 'type', label: '类型', type: 'number', min: 1 }],
    list: async () => {
      const list = flatten(await menuList())
      return { list, total: list.length }
    },
    save: saveMenu
  },
  profile: {
    search: [],
    columns: [{ prop: 'label', label: '项目' }, { prop: 'value', label: '内容' }],
    list: async () => ({ list: [{ label: '默认账号', value: 'admin' }, { label: '操作日志', value: '已由后端中间件自动记录' }], total: 2 })
  },
  playerAccounts: {
    search: [{ prop: 'uid', label: 'UID' }, { prop: 'mobile', label: '手机号' }, { prop: 'channelCode', label: '渠道' }],
    columns: [{ prop: 'uid', label: 'UID' }, { prop: 'mobile', label: '手机号' }, { prop: 'channelCode', label: '渠道' }, { prop: 'status', label: '账号状态' }, { prop: 'muteStatus', label: '禁言状态' }],
    list: playerAccounts,
    actions: [
      { name: '封禁', type: 'danger', handler: (row) => updatePlayerStatus({ uid: row.uid, status: 2, reason: 'GM封禁' }) },
      { name: '解封', handler: (row) => updatePlayerStatus({ uid: row.uid, status: 1, reason: 'GM解封' }) },
      { name: '禁言', type: 'warning', handler: (row) => updatePlayerStatus({ uid: row.uid, muteStatus: 2, reason: 'GM禁言' }) }
    ]
  },
  playerRoles: {
    search: [{ prop: 'uid', label: 'UID' }, { prop: 'serverId', label: '区服ID' }, { prop: 'minLevel', label: '最低等级' }],
    columns: [{ prop: 'uid', label: 'UID' }, { prop: 'roleName', label: '角色名' }, { prop: 'serverId', label: '区服' }, { prop: 'level', label: '等级' }, { prop: 'vipLevel', label: 'VIP' }, { prop: 'power', label: '战力' }],
    list: playerRoles
  },
  playerLogs: {
    search: [{ prop: 'uid', label: 'UID' }],
    columns: [{ prop: 'uid', label: 'UID' }, { prop: 'adminId', label: '管理员' }, { prop: 'action', label: '动作' }, { prop: 'reason', label: '原因' }, { prop: 'createdAt', label: '时间' }],
    list: playerLogs
  },
  recharges: {
    search: [{ prop: 'orderNo', label: '订单号' }, { prop: 'uid', label: 'UID' }, { prop: 'channelCode', label: '渠道' }],
    columns: [{ prop: 'orderNo', label: '订单号' }, { prop: 'uid', label: 'UID' }, { prop: 'channelCode', label: '渠道' }, { prop: 'amount', label: '金额' }, { prop: 'payStatus', label: '状态' }],
    list: rechargeOrders,
    actions: [{ name: '退款', type: 'danger', handler: (row) => refundOrder({ orderNo: row.orderNo, reason: '运营退款' }) }]
  },
  itemSend: {
    search: [],
    columns: [{ prop: 'label', label: '工具' }, { prop: 'value', label: '说明' }],
    form: [{ prop: 'uid', label: 'UID', type: 'number', min: 1 }, { prop: 'itemId', label: '道具ID', type: 'number', min: 1 }, { prop: 'itemName', label: '道具名' }, { prop: 'amount', label: '数量', type: 'number', min: 1 }, { prop: 'reason', label: '原因' }],
    list: async () => ({ list: [{ label: '单玩家道具发放', value: '点击新增填写 UID 和道具信息' }], total: 1 }),
    save: sendItem
  },
  mails: {
    search: [{ prop: 'uid', label: 'UID' }],
    columns: [{ prop: 'id', label: 'ID' }, { prop: 'uid', label: 'UID' }, { prop: 'serverId', label: '区服' }, { prop: 'title', label: '标题' }, { prop: 'sendType', label: '类型' }],
    form: [{ prop: 'uid', label: 'UID', type: 'number' }, { prop: 'serverId', label: '区服ID', type: 'number' }, { prop: 'title', label: '标题' }, { prop: 'content', label: '正文', type: 'textarea' }],
    list: mails,
    save: sendMail
  },
  announcements: {
    search: [],
    columns: [{ prop: 'id', label: 'ID' }, { prop: 'title', label: '标题' }, { prop: 'status', label: '状态' }, { prop: 'popup', label: '弹窗' }],
    form: [{ prop: 'title', label: '标题' }, { prop: 'content', label: '内容', type: 'textarea' }, { prop: 'popup', label: '弹窗', type: 'number', min: 1 }, { prop: 'status', label: '状态', type: 'number', min: 1 }],
    list: announcements,
    save: saveAnnouncement
  },
  servers: {
    search: [],
    columns: [{ prop: 'id', label: 'ID' }, { prop: 'serverName', label: '区服名' }, { prop: 'serverNo', label: '编号' }, { prop: 'status', label: '状态' }],
    form: [{ prop: 'serverName', label: '区服名' }, { prop: 'serverNo', label: '编号' }, { prop: 'status', label: '状态', type: 'number', min: 1 }],
    list: servers,
    save: saveServer
  },
  channels: {
    search: [],
    columns: [{ prop: 'id', label: 'ID' }, { prop: 'channelName', label: '渠道名' }, { prop: 'channelCode', label: '标识' }, { prop: 'status', label: '状态' }],
    form: [{ prop: 'channelName', label: '渠道名' }, { prop: 'channelCode', label: '标识' }, { prop: 'status', label: '状态', type: 'number', min: 1 }],
    list: channels,
    save: saveChannel
  }
}

const config = computed(() => configs[route.meta?.metaType] || configs.profile)

watch(() => route.fullPath, () => {
  page.pageNum = 1
  reset()
})

onMounted(load)

async function load() {
  loading.value = true
  try {
    const data = await config.value.list({ ...query, ...page })
    rows.value = data.list || data
    total.value = data.total || rows.value.length
  } finally {
    loading.value = false
  }
}

function reset() {
  Object.keys(query).forEach((key) => { query[key] = '' })
  load()
}

function openForm(row = {}) {
  Object.keys(editing).forEach((key) => delete editing[key])
  Object.assign(editing, row)
  dialogVisible.value = true
}

async function save() {
  if (!config.value.save) return
  saving.value = true
  try {
    await ElMessageBox.confirm('确认提交本次修改？', '二次确认', { type: 'warning' })
    await config.value.save({ ...editing })
    ElMessage.success('操作成功')
    dialogVisible.value = false
    load()
  } finally {
    saving.value = false
  }
}

async function runAction(action, row) {
  await ElMessageBox.confirm(`确认执行「${action.name}」？`, '二次确认', { type: 'warning' })
  await action.handler(row)
  ElMessage.success('操作成功')
  load()
}

function flatten(nodes, result = []) {
  for (const node of nodes || []) {
    result.push(node)
    flatten(node.children || [], result)
  }
  return result
}
</script>
