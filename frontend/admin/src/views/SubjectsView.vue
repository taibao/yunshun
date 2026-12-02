<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  createCatalog,
  createSubject,
  deleteCatalog,
  deleteSubject,
  getSubjectStats,
  listSubjectCatalogs,
  listSubjects,
  sortCatalog,
  updateCatalog,
  updateSubject
} from '@/api/subjects'
import { useAuthStore } from '@/stores/auth'
import type { Catalog, Subject, SubjectStats } from '@/types/content'
import { messageOf } from '@/utils/error'

const auth = useAuthStore()
const canAdd = computed(() => auth.hasPermission('subject:add'))
const canEdit = computed(() => auth.hasPermission('subject:edit'))
const canDelete = computed(() => auth.hasPermission('subject:delete'))

const loading = ref(false)
const subjects = ref<Subject[]>([])
const catalogsMap = ref<Record<string, Catalog[]>>({})
const stats = ref<SubjectStats>({ totalSubjects: 0, withCatalogs: 0, totalCatalogs: 0, totalQuestions: 0 })
const keyword = ref('')
const page = ref(1)
const pageSize = ref(8)
const total = ref(0)

const subjectDialog = ref(false)
const subjectMode = ref<'create' | 'edit'>('create')
const subjectSaving = ref(false)
const subjectForm = reactive({
  id: '',
  name: '',
  icon: '',
  description: '',
  color: '#667eea',
  sort: 1
})

const catalogDialog = ref(false)
const catalogMode = ref<'create' | 'edit'>('create')
const catalogSaving = ref(false)
const catalogSubjectId = ref('')
const catalogForm = reactive({ id: '', name: '', icon: '', sort: 1 })

const palette = ['#667eea', '#764ba2', '#ff758c', '#fa709a', '#43e97b', '#20c997', '#4facfe', '#a18cd1', '#f093fb', '#f6d365']
const colorRegexp = /^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/

async function loadAll(): Promise<void> {
  loading.value = true
  try {
    const [statsResult, subjectResult] = await Promise.all([
      getSubjectStats(),
      listSubjects({ keyword: keyword.value.trim() || undefined, page: page.value, pageSize: pageSize.value })
    ])
    stats.value = statsResult
    subjects.value = subjectResult.items
    total.value = subjectResult.total

    const catalogResults = await Promise.all(
      subjectResult.items.map((subject) => listSubjectCatalogs(subject.id, { page: 1, pageSize: 100 }))
    )
    const map: Record<string, Catalog[]> = {}
    subjectResult.items.forEach((subject, index) => {
      map[subject.id] = catalogResults[index].items
    })
    catalogsMap.value = map
  } catch (error) {
    ElMessage.error(messageOf(error, '加载学科数据失败'))
  } finally {
    loading.value = false
  }
}

function search(): void {
  page.value = 1
  loadAll()
}

function resetQuery(): void {
  keyword.value = ''
  page.value = 1
  loadAll()
}

function openCreateSubject(): void {
  subjectMode.value = 'create'
  const maxSort = subjects.value.reduce((max, item) => Math.max(max, item.sort), 0)
  Object.assign(subjectForm, {
    id: '',
    name: '',
    icon: '',
    description: '',
    color: palette[0],
    sort: maxSort + 1
  })
  subjectDialog.value = true
}

function openEditSubject(subject: Subject): void {
  subjectMode.value = 'edit'
  Object.assign(subjectForm, {
    id: subject.id,
    name: subject.name,
    icon: subject.icon ?? '',
    description: subject.description ?? '',
    color: subject.color ?? palette[0],
    sort: subject.sort
  })
  subjectDialog.value = true
}

async function submitSubject(): Promise<void> {
  if (!subjectForm.name.trim()) {
    ElMessage.warning('请输入学科名称')
    return
  }
  if (subjectForm.color && !colorRegexp.test(subjectForm.color)) {
    ElMessage.warning('主题色需为 #RGB 或 #RRGGBB 格式')
    return
  }
  subjectSaving.value = true
  try {
    const payload = {
      name: subjectForm.name.trim(),
      icon: subjectForm.icon.trim() || null,
      description: subjectForm.description.trim() || null,
      color: subjectForm.color || null,
      sort: subjectForm.sort
    }
    if (subjectMode.value === 'create') {
      await createSubject(payload)
      ElMessage.success('学科已创建')
    } else {
      await updateSubject(subjectForm.id, payload)
      ElMessage.success('学科已更新')
    }
    subjectDialog.value = false
    await loadAll()
  } catch (error) {
    ElMessage.error(messageOf(error))
  } finally {
    subjectSaving.value = false
  }
}

async function removeSubject(subject: Subject): Promise<void> {
  try {
    await ElMessageBox.confirm(`确定删除学科「${subject.name}」吗？`, '提示', { type: 'warning' })
  } catch {
    return
  }
  try {
    await deleteSubject(subject.id)
    ElMessage.success('学科已删除')
    await loadAll()
  } catch (error) {
    ElMessage.error(messageOf(error))
  }
}

function subjectPayload(subject: Subject, sort: number) {
  return {
    name: subject.name,
    icon: subject.icon,
    description: subject.description,
    color: subject.color,
    sort
  }
}

async function moveSubject(subject: Subject, direction: -1 | 1): Promise<void> {
  const ordered = subjects.value
  const index = ordered.findIndex((item) => item.id === subject.id)
  const targetIndex = index + direction
  if (index < 0 || targetIndex < 0 || targetIndex >= ordered.length) return

  const other = ordered[targetIndex]
  let currentSort = subject.sort
  let otherSort = other.sort
  if (currentSort === otherSort) {
    currentSort = targetIndex + 1
    otherSort = index + 1
  } else {
    ;[currentSort, otherSort] = [otherSort, currentSort]
  }

  try {
    await updateSubject(subject.id, subjectPayload(subject, currentSort))
    await updateSubject(other.id, subjectPayload(other, otherSort))
    await loadAll()
  } catch (error) {
    ElMessage.error(messageOf(error, '调整排序失败'))
  }
}

function isFirstSubject(id: string): boolean {
  return subjects.value[0]?.id === id
}

function isLastSubject(id: string): boolean {
  return subjects.value.at(-1)?.id === id
}

function openCreateCatalog(subject: Subject): void {
  catalogMode.value = 'create'
  catalogSubjectId.value = subject.id
  const list = catalogsMap.value[subject.id] ?? []
  const maxSort = list.reduce((max, item) => Math.max(max, item.sort), 0)
  Object.assign(catalogForm, { id: '', name: '', icon: '', sort: maxSort + 1 })
  catalogDialog.value = true
}

function openEditCatalog(catalog: Catalog): void {
  catalogMode.value = 'edit'
  catalogSubjectId.value = catalog.subjectId
  Object.assign(catalogForm, {
    id: catalog.id,
    name: catalog.name,
    icon: catalog.icon ?? '',
    sort: catalog.sort
  })
  catalogDialog.value = true
}

async function submitCatalog(): Promise<void> {
  if (!catalogForm.name.trim()) {
    ElMessage.warning('请输入阶段名称')
    return
  }
  catalogSaving.value = true
  try {
    const payload = {
      name: catalogForm.name.trim(),
      icon: catalogForm.icon.trim() || null,
      sort: catalogForm.sort
    }
    if (catalogMode.value === 'create') {
      await createCatalog(catalogSubjectId.value, payload)
      ElMessage.success('阶段已添加')
    } else {
      await updateCatalog(catalogForm.id, payload)
      ElMessage.success('阶段已更新')
    }
    catalogDialog.value = false
    await loadAll()
  } catch (error) {
    ElMessage.error(messageOf(error))
  } finally {
    catalogSaving.value = false
  }
}

async function removeCatalog(catalog: Catalog): Promise<void> {
  try {
    await ElMessageBox.confirm(`确定删除阶段「${catalog.name}」吗？`, '提示', { type: 'warning' })
  } catch {
    return
  }
  try {
    await deleteCatalog(catalog.id)
    ElMessage.success('阶段已删除')
    await loadAll()
  } catch (error) {
    ElMessage.error(messageOf(error))
  }
}

async function moveCatalog(catalog: Catalog, direction: 'up' | 'down'): Promise<void> {
  try {
    const result = await sortCatalog(catalog.id, direction)
    catalogsMap.value = { ...catalogsMap.value, [catalog.subjectId]: result.catalogs }
  } catch (error) {
    ElMessage.warning(messageOf(error, '无法移动'))
  }
}

onMounted(loadAll)
</script>

<template>
  <div class="admin-page">
    <div class="page-head">
      <h1 class="admin-page__title">学科管理</h1>
      <el-button v-if="canAdd" type="primary" @click="openCreateSubject">新增学科</el-button>
    </div>

    <div class="stat-grid">
      <el-card shadow="never" class="stat-card">
        <div class="stat-value">{{ stats.totalSubjects }}</div>
        <div class="stat-label">学科总数</div>
      </el-card>
      <el-card shadow="never" class="stat-card">
        <div class="stat-value">{{ stats.withCatalogs }}</div>
        <div class="stat-label">有阶段的学科</div>
      </el-card>
      <el-card shadow="never" class="stat-card">
        <div class="stat-value">{{ stats.totalCatalogs }}</div>
        <div class="stat-label">阶段总数</div>
      </el-card>
      <el-card shadow="never" class="stat-card">
        <div class="stat-value">{{ stats.totalQuestions }}</div>
        <div class="stat-label">题目总数</div>
      </el-card>
    </div>

    <el-card shadow="never" class="filter-card">
      <div class="filters">
        <el-input
          v-model="keyword"
          placeholder="搜索学科名称"
          clearable
          style="width: 240px"
          @keyup.enter="search"
        />
        <el-button type="primary" @click="search">查询</el-button>
        <el-button @click="resetQuery">重置</el-button>
      </div>
    </el-card>

    <el-skeleton v-if="loading" :rows="6" animated />

    <el-empty v-else-if="subjects.length === 0" description="暂无学科，点击右上角新增" />

    <div v-else class="subject-grid">
      <el-card
        v-for="subject in subjects"
        :key="subject.id"
        class="subject-card"
        shadow="hover"
        :style="{ borderTopColor: subject.color || '#667eea' }"
      >
        <div class="subject-head">
          <div class="subject-ident">
            <span
              class="subject-icon"
              :style="{ background: (subject.color || '#667eea') + '22' }"
            >{{ subject.icon || '📘' }}</span>
            <div>
              <div class="subject-name">{{ subject.name }}</div>
              <div class="subject-meta">排序 {{ subject.sort }}</div>
            </div>
          </div>
          <div class="subject-actions">
            <el-button link :disabled="isFirstSubject(subject.id)" @click="moveSubject(subject, -1)">↑</el-button>
            <el-button link :disabled="isLastSubject(subject.id)" @click="moveSubject(subject, 1)">↓</el-button>
            <el-button v-if="canEdit" link @click="openEditSubject(subject)">编辑</el-button>
            <el-button v-if="canDelete" link type="danger" @click="removeSubject(subject)">删除</el-button>
          </div>
        </div>

        <div class="subject-stats">
          <span><b>{{ subject.catalogCount }}</b> 阶段</span>
          <span><b>{{ subject.questionCount }}</b> 题目</span>
          <span><b>{{ subject.courseCount }}</b> 课程</span>
          <span><b>{{ subject.routeCount }}</b> 路线</span>
        </div>

        <p class="subject-desc">{{ subject.description || '暂无描述' }}</p>

        <el-divider class="subject-divider" />

        <div class="catalog-section">
          <div class="catalog-head">
            <span>阶段</span>
            <el-button v-if="canAdd" link type="primary" @click="openCreateCatalog(subject)">+ 添加阶段</el-button>
          </div>

          <el-empty
            v-if="(catalogsMap[subject.id] ?? []).length === 0"
            description="暂无阶段"
            :image-size="48"
          />
          <div v-else class="catalog-list">
            <div
              v-for="(catalog, index) in catalogsMap[subject.id]"
              :key="catalog.id"
              class="catalog-row"
            >
              <span class="catalog-icon">{{ catalog.icon || '📁' }}</span>
              <div class="catalog-main">
                <div class="catalog-name">
                  {{ catalog.name }}
                  <el-tag size="small" effect="plain">#{{ catalog.sort }}</el-tag>
                </div>
                <div class="catalog-count">{{ catalog.questionCount }} 道题目</div>
              </div>
              <div class="catalog-actions">
                <el-button link :disabled="index === 0" @click="moveCatalog(catalog, 'up')">↑</el-button>
                <el-button
                  link
                  :disabled="index === (catalogsMap[subject.id] ?? []).length - 1"
                  @click="moveCatalog(catalog, 'down')"
                >↓</el-button>
                <el-button v-if="canEdit" link @click="openEditCatalog(catalog)">编辑</el-button>
                <el-button v-if="canDelete" link type="danger" @click="removeCatalog(catalog)">删除</el-button>
              </div>
            </div>
          </div>
        </div>
      </el-card>
    </div>

    <el-pagination
      v-model:current-page="page"
      v-model:page-size="pageSize"
      class="pagination"
      :total="total"
      :page-sizes="[8, 16, 24]"
      layout="total, sizes, prev, pager, next"
      @current-change="loadAll"
      @size-change="search"
    />

    <el-dialog v-model="subjectDialog" :title="subjectMode === 'create' ? '新增学科' : '编辑学科'" width="520px">
      <el-form label-width="90px">
        <el-form-item label="学科名称" required>
          <el-input v-model="subjectForm.name" maxlength="100" show-word-limit placeholder="如：AI应用与智能体开发" />
        </el-form-item>
        <el-form-item label="学科图标">
          <el-input v-model="subjectForm.icon" maxlength="10" placeholder="输入一个 Emoji，如 🤖" style="width: 200px" />
        </el-form-item>
        <el-form-item label="学科描述">
          <el-input v-model="subjectForm.description" type="textarea" :rows="3" maxlength="500" show-word-limit />
        </el-form-item>
        <el-form-item label="主题颜色">
          <el-color-picker v-model="subjectForm.color" :predefine="palette" />
        </el-form-item>
        <el-form-item label="排序号">
          <el-input-number v-model="subjectForm.sort" :min="0" :max="9999" />
          <span class="form-hint">数字越小越靠前</span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="subjectDialog = false">取消</el-button>
        <el-button type="primary" :loading="subjectSaving" @click="submitSubject">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="catalogDialog" :title="catalogMode === 'create' ? '添加阶段' : '编辑阶段'" width="440px">
      <el-form label-width="80px">
        <el-form-item label="阶段名称" required>
          <el-input v-model="catalogForm.name" maxlength="100" placeholder="如：Java基础" />
        </el-form-item>
        <el-form-item label="图标">
          <el-input v-model="catalogForm.icon" maxlength="10" placeholder="输入一个 Emoji，如 ☕" style="width: 180px" />
        </el-form-item>
        <el-form-item label="排序号">
          <el-input-number v-model="catalogForm.sort" :min="0" :max="9999" />
          <span class="form-hint">数字越小越靠前</span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="catalogDialog = false">取消</el-button>
        <el-button type="primary" :loading="catalogSaving" @click="submitCatalog">保存</el-button>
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

.stat-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
  margin-bottom: 16px;
}

.stat-card {
  text-align: center;
}

.stat-value {
  font-size: 26px;
  font-weight: 600;
  color: var(--primary-color);
}

.stat-label {
  margin-top: 4px;
  color: var(--text-secondary);
  font-size: 13px;
}

.filter-card {
  margin-bottom: 16px;
}

.filters {
  display: flex;
  align-items: center;
  gap: 10px;
}

.subject-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(420px, 1fr));
  gap: 16px;
}

.subject-card {
  border-top: 3px solid var(--primary-color);
}

.subject-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.subject-ident {
  display: flex;
  align-items: center;
  gap: 12px;
}

.subject-icon {
  width: 44px;
  height: 44px;
  border-radius: var(--radius-md);
  display: grid;
  place-items: center;
  font-size: 22px;
  flex: none;
}

.subject-name {
  font-size: 16px;
  font-weight: 600;
}

.subject-meta {
  margin-top: 2px;
  color: var(--text-secondary);
  font-size: 12px;
}

.subject-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
}

.subject-stats {
  display: flex;
  gap: 18px;
  margin-top: 12px;
  color: var(--text-regular);
  font-size: 13px;
}

.subject-stats b {
  color: var(--text-primary);
}

.subject-desc {
  margin-top: 10px;
  color: var(--text-secondary);
  font-size: 13px;
  min-height: 21px;
}

.subject-divider {
  margin: 12px 0;
}

.catalog-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-weight: 500;
  margin-bottom: 8px;
}

.catalog-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.catalog-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 10px;
  border-radius: var(--radius-sm);
  background: var(--bg-color);
}

.catalog-icon {
  font-size: 18px;
}

.catalog-main {
  flex: 1;
  min-width: 0;
}

.catalog-name {
  font-size: 13px;
  color: var(--text-primary);
  display: flex;
  align-items: center;
  gap: 6px;
}

.catalog-count {
  margin-top: 2px;
  color: var(--text-secondary);
  font-size: 12px;
}

.catalog-actions {
  display: flex;
  align-items: center;
  flex: none;
}

.pagination {
  margin-top: 16px;
  justify-content: flex-end;
}

.form-hint {
  margin-left: 10px;
  color: var(--text-secondary);
  font-size: 12px;
}
</style>
