<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  batchUsers,
  createUser,
  getUser,
  getUserLogs,
  listUsers,
  resetUserPassword,
  updateUser,
  updateUserStatus
} from '@/api/users'
import { getRoleOptions } from '@/api/roles'
import { useAuthStore } from '@/stores/auth'
import type { AdminUser, OperationLogItem, RoleOption } from '@/types/account'
import { messageOf } from '@/utils/error'

const auth = useAuthStore()

const loading = ref(false)
const rows = ref<AdminUser[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const query = reactive({ keyword: '', roleId: '', status: '' })
const roleOptions = ref<RoleOption[]>([])
const selected = ref<AdminUser[]>([])

const canAdd = computed(() => auth.hasPermission('user:add'))
const canEdit = computed(() => auth.hasPermission('user:edit'))
const canDisable = computed(() => auth.hasPermission('user:disable'))
const canDelete = computed(() => auth.isSuper)
const canViewLogs = computed(() => auth.hasPermission('system:log_view'))

const dialogVisible = ref(false)
const dialogMode = ref<'create' | 'edit'>('create')
const saving = ref(false)
const form = reactive({
  id: '',
  username: '',
  phone: '',
  email: '',
  department: '',
  roleId: '',
  password: ''
})

const drawerVisible = ref(false)
const detail = ref<AdminUser | null>(null)
const detailLogs = ref<OperationLogItem[]>([])
const detailLoading = ref(false)

async function loadUsers(): Promise<void> {
  loading.value = true
  try {
    const result = await listUsers({
      keyword: query.keyword.trim() || undefined,
      roleId: query.roleId || undefined,
      status: query.status || undefined,
      page: page.value,
      pageSize: pageSize.value
    })
    rows.value = result.items
    total.value = result.total
  } catch (error) {
    ElMessage.error(messageOf(error, '加载用户失败'))
  } finally {
    loading.value = false
  }
}

async function loadRoleOptions(): Promise<void> {
  try {
    const result = await getRoleOptions()
    roleOptions.value = result.items
  } catch (error) {
    ElMessage.error(messageOf(error, '加载角色选项失败'))
  }
}

function search(): void {
  page.value = 1
  loadUsers()
}

function resetQuery(): void {
  Object.assign(query, { keyword: '', roleId: '', status: '' })
  page.value = 1
  loadUsers()
}

function openCreate(): void {
  dialogMode.value = 'create'
  Object.assign(form, {
    id: '',
    username: '',
    phone: '',
    email: '',
    department: '',
    roleId: roleOptions.value[0]?.id ?? '',
    password: ''
  })
  dialogVisible.value = true
}

function openEdit(user: AdminUser): void {
  dialogMode.value = 'edit'
  Object.assign(form, {
    id: user.id,
    username: user.username,
    phone: user.phone ?? '',
    email: user.email ?? '',
    department: user.department ?? '',
    roleId: user.roleId,
    password: ''
  })
  dialogVisible.value = true
}

async function submitUser(): Promise<void> {
  if (!form.username.trim() || !form.phone.trim() || !form.roleId) {
    ElMessage.warning('用户名、手机号与角色为必填项')
    return
  }
  if (dialogMode.value === 'create' && !form.password) {
    ElMessage.warning('请设置初始密码')
    return
  }
  saving.value = true
  try {
    const payload = {
      username: form.username.trim(),
      phone: form.phone.trim(),
      email: form.email.trim() || null,
      department: form.department.trim() || null,
      roleId: form.roleId,
      password: form.password || undefined
    }
    if (dialogMode.value === 'create') {
      await createUser({ ...payload, password: form.password })
      ElMessage.success('用户已创建')
    } else {
      await updateUser(form.id, payload)
      ElMessage.success('用户已更新')
    }
    dialogVisible.value = false
    await loadUsers()
  } catch (error) {
    ElMessage.error(messageOf(error))
  } finally {
    saving.value = false
  }
}

async function toggleStatus(user: AdminUser): Promise<void> {
  const next = user.status === 'active' ? 'disabled' : 'active'
  if (next === 'disabled') {
    try {
      await ElMessageBox.confirm(`确定禁用用户「${user.username}」吗？禁用后无法登录。`, '提示', {
        type: 'warning'
      })
    } catch {
      return
    }
  }
  try {
    await updateUserStatus(user.id, next)
    ElMessage.success(next === 'disabled' ? '已禁用' : '已启用')
    await loadUsers()
  } catch (error) {
    ElMessage.error(messageOf(error))
  }
}

async function resetPassword(user: AdminUser): Promise<void> {
  try {
    await ElMessageBox.confirm(`确定将「${user.username}」的密码重置为 123456 吗？`, '提示', {
      type: 'warning'
    })
  } catch {
    return
  }
  try {
    await resetUserPassword(user.id)
    ElMessage.success('密码已重置为 123456')
  } catch (error) {
    ElMessage.error(messageOf(error))
  }
}

async function openDetail(user: AdminUser): Promise<void> {
  drawerVisible.value = true
  detailLoading.value = true
  detailLogs.value = []
  try {
    detail.value = await getUser(user.id)
    if (canViewLogs.value) {
      const result = await getUserLogs(user.id, 10)
      detailLogs.value = result.items
    }
  } catch (error) {
    ElMessage.error(messageOf(error, '加载用户详情失败'))
  } finally {
    detailLoading.value = false
  }
}

async function handleBatch(action: 'enable' | 'disable' | 'delete'): Promise<void> {
  if (selected.value.length === 0) {
    ElMessage.warning('请先选择用户')
    return
  }
  const label = { enable: '启用', disable: '禁用', delete: '删除' }[action]
  try {
    await ElMessageBox.confirm(`确定批量${label} ${selected.value.length} 个用户吗？`, '提示', {
      type: 'warning'
    })
  } catch {
    return
  }
  try {
    const result = await batchUsers(selected.value.map((item) => item.id), action)
    if (result.failedItems.length > 0) {
      ElMessage.warning(`成功 ${result.successCount} 个，失败 ${result.failedItems.length} 个`)
    } else {
      ElMessage.success(`已${label} ${result.successCount} 个用户`)
    }
    await loadUsers()
  } catch (error) {
    ElMessage.error(messageOf(error))
  }
}

function handleSelectionChange(value: AdminUser[]): void {
  selected.value = value
}

function statusType(status: string): 'success' | 'danger' {
  return status === 'active' ? 'success' : 'danger'
}

function statusLabel(status: string): string {
  return status === 'active' ? '启用' : '禁用'
}

onMounted(async () => {
  await loadRoleOptions()
  await loadUsers()
})
</script>

<template>
  <div class="admin-page">
    <h1 class="admin-page__title">用户管理</h1>

    <el-card class="filter-card" shadow="never">
      <div class="filters">
        <el-input v-model="query.keyword" placeholder="用户名 / 手机号" clearable style="width: 200px" @keyup.enter="search" />
        <el-select v-model="query.roleId" placeholder="全部角色" clearable style="width: 160px">
          <el-option v-for="role in roleOptions" :key="role.id" :label="role.name" :value="role.id" />
        </el-select>
        <el-select v-model="query.status" placeholder="全部状态" clearable style="width: 120px">
          <el-option label="启用" value="active" />
          <el-option label="禁用" value="disabled" />
        </el-select>
        <el-button type="primary" @click="search">查询</el-button>
        <el-button @click="resetQuery">重置</el-button>
        <div class="spacer" />
        <el-button v-if="canAdd" type="primary" plain @click="openCreate">新增用户</el-button>
      </div>
    </el-card>

    <div class="batch-bar">
      <span>已选 {{ selected.length }} 项</span>
      <el-button v-if="canDisable" size="small" :disabled="selected.length === 0" @click="handleBatch('enable')">
        批量启用
      </el-button>
      <el-button v-if="canDisable" size="small" :disabled="selected.length === 0" @click="handleBatch('disable')">
        批量禁用
      </el-button>
      <el-button v-if="canDelete" size="small" type="danger" :disabled="selected.length === 0" @click="handleBatch('delete')">
        批量删除
      </el-button>
    </div>

    <el-table
      v-loading="loading"
      :data="rows"
      border
      row-key="id"
      @selection-change="handleSelectionChange"
    >
      <el-table-column type="selection" width="48" />
      <el-table-column prop="username" label="用户名" min-width="140" />
      <el-table-column prop="roleName" label="角色" min-width="120" />
      <el-table-column label="手机号" min-width="130">
        <template #default="{ row }">{{ row.phone || '-' }}</template>
      </el-table-column>
      <el-table-column label="部门" min-width="110">
        <template #default="{ row }">{{ row.department || '-' }}</template>
      </el-table-column>
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <el-tag :type="statusType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="最后登录" min-width="170">
        <template #default="{ row }">{{ row.lastLoginAt || '从未登录' }}</template>
      </el-table-column>
      <el-table-column label="操作" width="280" fixed="right">
        <template #default="{ row }">
          <el-button size="small" text @click="openDetail(row)">详情</el-button>
          <el-button v-if="canEdit" size="small" text @click="openEdit(row)">编辑</el-button>
          <el-button v-if="canEdit" size="small" text @click="resetPassword(row)">重置密码</el-button>
          <el-button v-if="canDisable" size="small" text @click="toggleStatus(row)">
            {{ row.status === 'active' ? '禁用' : '启用' }}
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-pagination
      v-model:current-page="page"
      v-model:page-size="pageSize"
      class="pagination"
      :total="total"
      :page-sizes="[10, 20, 50]"
      layout="total, sizes, prev, pager, next"
      @current-change="loadUsers"
      @size-change="search"
    />

    <el-dialog v-model="dialogVisible" :title="dialogMode === 'create' ? '新增用户' : '编辑用户'" width="520px">
      <el-form label-width="80px">
        <el-form-item label="用户名" required>
          <el-input v-model="form.username" maxlength="50" />
        </el-form-item>
        <el-form-item label="手机号" required>
          <el-input v-model="form.phone" maxlength="11" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="form.email" maxlength="100" />
        </el-form-item>
        <el-form-item label="部门">
          <el-input v-model="form.department" maxlength="50" />
        </el-form-item>
        <el-form-item label="角色" required>
          <el-select v-model="form.roleId" style="width: 100%">
            <el-option v-for="role in roleOptions" :key="role.id" :label="role.name" :value="role.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="dialogMode === 'create' ? '密码' : '新密码'" :required="dialogMode === 'create'">
          <el-input
            v-model="form.password"
            type="password"
            show-password
            :placeholder="dialogMode === 'create' ? '6–20 位' : '留空则不修改'"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="submitUser">保存</el-button>
      </template>
    </el-dialog>

    <el-drawer v-model="drawerVisible" title="用户详情" size="520px">
      <el-skeleton v-if="detailLoading" :rows="5" animated />
      <template v-else-if="detail">
        <el-descriptions :column="1" border>
          <el-descriptions-item label="用户名">{{ detail.username }}</el-descriptions-item>
          <el-descriptions-item label="角色">{{ detail.roleName }}</el-descriptions-item>
          <el-descriptions-item label="手机号">{{ detail.phone || '-' }}</el-descriptions-item>
          <el-descriptions-item label="邮箱">{{ detail.email || '-' }}</el-descriptions-item>
          <el-descriptions-item label="部门">{{ detail.department || '-' }}</el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="statusType(detail.status)" size="small">{{ statusLabel(detail.status) }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="最后登录">{{ detail.lastLoginAt || '从未登录' }}</el-descriptions-item>
          <el-descriptions-item label="创建时间">{{ detail.createdAt }}</el-descriptions-item>
        </el-descriptions>

        <template v-if="canViewLogs">
          <h3 class="section-title">最近操作</h3>
          <el-empty v-if="detailLogs.length === 0" description="暂无操作记录" :image-size="60" />
          <el-timeline v-else>
            <el-timeline-item v-for="log in detailLogs" :key="log.id" :timestamp="log.createdAt">
              <div class="log-action">{{ log.action }}</div>
              <div class="log-target">{{ log.target || '-' }}</div>
            </el-timeline-item>
          </el-timeline>
        </template>
        <el-alert v-else type="info" :closable="false" class="log-hint" title="需要日志查看权限才能查看最近操作" />
      </template>
    </el-drawer>
  </div>
</template>

<style scoped>
.filter-card {
  margin-bottom: 12px;
}

.filters {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.spacer {
  flex: 1;
}

.batch-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 12px;
  color: var(--text-secondary);
  font-size: 13px;
}

.pagination {
  margin-top: 16px;
  justify-content: flex-end;
}

.section-title {
  margin: 20px 0 12px;
  font-size: 15px;
}

.log-action {
  font-weight: 500;
}

.log-target {
  color: var(--text-secondary);
  font-size: 12px;
}

.log-hint {
  margin-top: 20px;
}
</style>
