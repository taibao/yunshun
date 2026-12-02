<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { clearLogs, exportLogs, getLog, listLogs, type LogQuery } from '@/api/logs'
import { useAuthStore } from '@/stores/auth'
import type { OperationLogItem } from '@/types/account'
import { messageOf } from '@/utils/error'

const auth = useAuthStore()
const isSuper = computed(() => auth.isSuper)

const loading = ref(false)
const exporting = ref(false)
const rows = ref<OperationLogItem[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const dateRange = ref<[string, string] | null>(null)
const query = reactive({ keyword: '', module: '', action: '' })

const detailVisible = ref(false)
const detail = ref<OperationLogItem | null>(null)
const detailLoading = ref(false)

const moduleOptions = [
  { value: 'auth', label: '认证' },
  { value: 'adminuser', label: '用户/角色' },
  { value: 'setting', label: '系统设置' },
  { value: 'log', label: '操作日志' }
]

function filterParams(): LogQuery {
  return {
    keyword: query.keyword.trim() || undefined,
    module: query.module || undefined,
    action: query.action.trim() || undefined,
    startTime: dateRange.value?.[0],
    endTime: dateRange.value?.[1]
  }
}

function params(): LogQuery {
  return { ...filterParams(), page: page.value, pageSize: pageSize.value }
}

async function loadLogs(): Promise<void> {
  loading.value = true
  try {
    const result = await listLogs(params())
    rows.value = result.items
    total.value = result.total
  } catch (error) {
    ElMessage.error(messageOf(error, '加载日志失败'))
  } finally {
    loading.value = false
  }
}

function search(): void {
  page.value = 1
  loadLogs()
}

function resetQuery(): void {
  Object.assign(query, { keyword: '', module: '', action: '' })
  dateRange.value = null
  page.value = 1
  loadLogs()
}

async function openDetail(row: OperationLogItem): Promise<void> {
  detailVisible.value = true
  detailLoading.value = true
  try {
    detail.value = await getLog(row.id)
  } catch (error) {
    ElMessage.error(messageOf(error, '加载日志详情失败'))
  } finally {
    detailLoading.value = false
  }
}

async function handleExport(): Promise<void> {
  exporting.value = true
  try {
    const blob = await exportLogs(filterParams())
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    const stamp = new Date().toLocaleString('zh-CN', { hour12: false }).replace(/[/: ]/g, '')
    link.href = url
    link.download = `操作日志_${stamp}.xlsx`
    link.click()
    URL.revokeObjectURL(url)
    ElMessage.success('导出成功')
  } catch (error) {
    ElMessage.error(messageOf(error, '导出失败'))
  } finally {
    exporting.value = false
  }
}

async function handleClear(): Promise<void> {
  try {
    await ElMessageBox.confirm('确定清空所有操作日志吗？清空后将仅保留本次操作记录。', '高风险操作', {
      type: 'warning',
      confirmButtonText: '确认清空'
    })
  } catch {
    return
  }
  try {
    const result = await clearLogs()
    ElMessage.success(`已清空 ${result.deletedCount} 条日志`)
    page.value = 1
    await loadLogs()
  } catch (error) {
    ElMessage.error(messageOf(error, '清空失败'))
  }
}

function detailText(value: unknown): string {
  if (value === null || value === undefined) return '-'
  try {
    return JSON.stringify(value, null, 2)
  } catch {
    return String(value)
  }
}

onMounted(loadLogs)
</script>

<template>
  <div class="admin-page">
    <div class="page-head">
      <h1 class="admin-page__title">操作日志</h1>
      <div class="head-actions">
        <el-button :loading="exporting" @click="handleExport">导出 Excel</el-button>
        <el-button v-if="isSuper" type="danger" plain @click="handleClear">清空日志</el-button>
      </div>
    </div>

    <el-card class="filter-card" shadow="never">
      <div class="filters">
        <el-input v-model="query.keyword" placeholder="操作人 / 动作 / 对象" clearable style="width: 200px" @keyup.enter="search" />
        <el-select v-model="query.module" placeholder="全部模块" clearable style="width: 140px">
          <el-option v-for="item in moduleOptions" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
        <el-input v-model="query.action" placeholder="动作关键字" clearable style="width: 150px" @keyup.enter="search" />
        <el-date-picker
          v-model="dateRange"
          type="datetimerange"
          value-format="YYYY-MM-DD HH:mm:ss"
          start-placeholder="开始时间"
          end-placeholder="结束时间"
          style="width: 340px"
        />
        <el-button type="primary" @click="search">查询</el-button>
        <el-button @click="resetQuery">重置</el-button>
      </div>
    </el-card>

    <el-table v-loading="loading" :data="rows" border row-key="id">
      <el-table-column prop="operatorName" label="操作人" min-width="110" />
      <el-table-column label="模块" width="110">
        <template #default="{ row }">{{ row.module || '-' }}</template>
      </el-table-column>
      <el-table-column prop="action" label="动作" min-width="140" />
      <el-table-column label="操作对象" min-width="180" show-overflow-tooltip>
        <template #default="{ row }">{{ row.target || '-' }}</template>
      </el-table-column>
      <el-table-column label="IP" min-width="130">
        <template #default="{ row }">{{ row.ip || '-' }}</template>
      </el-table-column>
      <el-table-column prop="createdAt" label="操作时间" min-width="170" />
      <el-table-column label="操作" width="90" fixed="right">
        <template #default="{ row }">
          <el-button size="small" text @click="openDetail(row)">详情</el-button>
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
      @current-change="loadLogs"
      @size-change="search"
    />

    <el-dialog v-model="detailVisible" title="日志详情" width="620px">
      <el-skeleton v-if="detailLoading" :rows="4" animated />
      <template v-else-if="detail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="操作人">{{ detail.operatorName }}</el-descriptions-item>
          <el-descriptions-item label="模块">{{ detail.module || '-' }}</el-descriptions-item>
          <el-descriptions-item label="动作">{{ detail.action }}</el-descriptions-item>
          <el-descriptions-item label="对象">{{ detail.target || '-' }}</el-descriptions-item>
          <el-descriptions-item label="IP">{{ detail.ip || '-' }}</el-descriptions-item>
          <el-descriptions-item label="时间">{{ detail.createdAt }}</el-descriptions-item>
          <el-descriptions-item label="User-Agent" :span="2">{{ detail.userAgent || '-' }}</el-descriptions-item>
        </el-descriptions>
        <h3 class="detail-title">详情</h3>
        <pre class="detail-json">{{ detailText(detail.detail) }}</pre>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.page-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.page-head .admin-page__title {
  margin: 0;
}

.head-actions {
  display: flex;
  gap: 10px;
}

.filter-card {
  margin-bottom: 12px;
}

.filters {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.pagination {
  margin-top: 16px;
  justify-content: flex-end;
}

.detail-title {
  margin: 16px 0 8px;
  font-size: 14px;
}

.detail-json {
  max-height: 240px;
  overflow: auto;
  padding: 12px;
  border-radius: var(--radius-sm);
  background: var(--bg-color);
  font-size: 12px;
  line-height: 1.6;
}
</style>
