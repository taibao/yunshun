<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox, ElTree } from 'element-plus'
import {
  createRole,
  deleteRole,
  getPermissionTree,
  listRoles,
  setRolePermissions,
  updateRole
} from '@/api/roles'
import type { PermissionGroup, Role } from '@/types/account'
import { messageOf } from '@/utils/error'

const loading = ref(false)
const roles = ref<Role[]>([])
const groups = ref<PermissionGroup[]>([])

const formVisible = ref(false)
const formMode = ref<'create' | 'edit'>('create')
const saving = ref(false)
const form = reactive({ id: '', name: '', code: '', description: '' })

const permVisible = ref(false)
const permSaving = ref(false)
const currentRole = ref<Role | null>(null)
const permTreeRef = ref<InstanceType<typeof ElTree> | null>(null)

interface TreeNode {
  id: string
  label: string
  children?: TreeNode[]
}

const treeData = computed<TreeNode[]>(() =>
  groups.value.map((group) => ({
    id: `group:${group.groupKey}`,
    label: group.groupName,
    children: group.items.map((item) => ({ id: item.id, label: item.name }))
  }))
)

async function loadAll(): Promise<void> {
  loading.value = true
  try {
    const [roleResult, permissionResult] = await Promise.all([listRoles(), getPermissionTree()])
    roles.value = roleResult.items
    groups.value = permissionResult.groups
  } catch (error) {
    ElMessage.error(messageOf(error, '加载角色失败'))
  } finally {
    loading.value = false
  }
}

function openCreate(): void {
  formMode.value = 'create'
  Object.assign(form, { id: '', name: '', code: '', description: '' })
  formVisible.value = true
}

function openEdit(role: Role): void {
  formMode.value = 'edit'
  Object.assign(form, {
    id: role.id,
    name: role.name,
    code: role.code,
    description: role.description ?? ''
  })
  formVisible.value = true
}

async function submitRole(): Promise<void> {
  if (!form.name.trim()) {
    ElMessage.warning('请输入角色名称')
    return
  }
  if (formMode.value === 'create' && !/^[a-z][a-z0-9_]{1,49}$/.test(form.code.trim())) {
    ElMessage.warning('编码需以小写字母开头，仅含小写字母、数字、下划线，长度 2–50')
    return
  }
  saving.value = true
  try {
    if (formMode.value === 'create') {
      await createRole({ name: form.name.trim(), code: form.code.trim(), description: form.description || null })
      ElMessage.success('角色已创建')
    } else {
      await updateRole(form.id, { name: form.name.trim(), description: form.description || null })
      ElMessage.success('角色已更新')
    }
    formVisible.value = false
    await loadAll()
  } catch (error) {
    ElMessage.error(messageOf(error))
  } finally {
    saving.value = false
  }
}

async function openPermissions(role: Role): Promise<void> {
  currentRole.value = role
  permVisible.value = true
  await nextTick()
  permTreeRef.value?.setCheckedKeys(role.permissionIds)
}

async function submitPermissions(): Promise<void> {
  if (!currentRole.value) return
  permSaving.value = true
  try {
    const keys = (permTreeRef.value?.getCheckedKeys(true) ?? []) as Array<string | number>
    const permissionIds = keys.map(String).filter((key) => !key.startsWith('group:'))
    await setRolePermissions(currentRole.value.id, permissionIds)
    ElMessage.success('权限已保存')
    permVisible.value = false
    await loadAll()
  } catch (error) {
    ElMessage.error(messageOf(error))
  } finally {
    permSaving.value = false
  }
}

async function removeRole(role: Role): Promise<void> {
  try {
    await ElMessageBox.confirm(`确定删除角色「${role.name}」吗？`, '提示', { type: 'warning' })
  } catch {
    return
  }
  try {
    await deleteRole(role.id)
    ElMessage.success('角色已删除')
    await loadAll()
  } catch (error) {
    ElMessage.error(messageOf(error))
  }
}

function roleTagType(role: Role): 'danger' | 'warning' | 'info' {
  if (role.isSuper) return 'danger'
  if (role.isBuiltin) return 'warning'
  return 'info'
}

onMounted(loadAll)
</script>

<template>
  <div class="admin-page">
    <div class="page-head">
      <h1 class="admin-page__title">角色管理</h1>
      <el-button type="primary" @click="openCreate">新增角色</el-button>
    </div>

    <el-skeleton v-if="loading" :rows="4" animated />

    <el-empty v-else-if="roles.length === 0" description="暂无角色" />

    <div v-else class="role-grid">
      <el-card v-for="role in roles" :key="role.id" class="role-card" shadow="hover">
        <div class="role-head">
          <div>
            <span class="role-name">{{ role.name }}</span>
            <el-tag v-if="role.isSuper" size="small" type="danger" class="role-tag">超级管理员</el-tag>
            <el-tag v-else-if="role.isBuiltin" size="small" type="warning" class="role-tag">内置</el-tag>
            <el-tag v-else size="small" type="info" class="role-tag">自定义</el-tag>
          </div>
          <el-tag :type="roleTagType(role)" effect="plain" size="small">{{ role.code }}</el-tag>
        </div>

        <p class="role-desc">{{ role.description || '暂无描述' }}</p>
        <p class="role-count">用户数：{{ role.userCount }}</p>

        <div class="perm-tags">
          <el-tag v-for="tag in role.permissionTags.slice(0, 6)" :key="tag" size="small" effect="plain">
            {{ tag }}
          </el-tag>
          <el-tag v-if="role.permissionTags.length > 6" size="small" type="info" effect="plain">
            +{{ role.permissionTags.length - 6 }}
          </el-tag>
          <span v-if="role.permissionTags.length === 0" class="empty-perm">暂无权限</span>
        </div>

        <div class="role-actions">
          <el-button size="small" :disabled="role.isSuper" @click="openEdit(role)">编辑</el-button>
          <el-button size="small" type="primary" plain :disabled="role.isSuper" @click="openPermissions(role)">
            权限
          </el-button>
          <el-button size="small" type="danger" plain :disabled="role.isBuiltin" @click="removeRole(role)">
            删除
          </el-button>
        </div>
      </el-card>
    </div>

    <el-dialog v-model="formVisible" :title="formMode === 'create' ? '新增角色' : '编辑角色'" width="480px">
      <el-form label-width="80px">
        <el-form-item label="名称" required>
          <el-input v-model="form.name" maxlength="50" show-word-limit placeholder="如：内容运营" />
        </el-form-item>
        <el-form-item label="编码" required>
          <el-input v-model="form.code" :disabled="formMode === 'edit'" placeholder="如：content_operator" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="3" maxlength="255" show-word-limit />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="formVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="submitRole">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="permVisible" :title="`配置权限 · ${currentRole?.name ?? ''}`" width="640px">
      <el-alert
        v-if="currentRole?.isSuper"
        type="warning"
        :closable="false"
        show-icon
        title="超级管理员默认拥有全部权限，不可修改"
        class="dialog-alert"
      />
      <el-tree
        ref="permTreeRef"
        :data="treeData"
        show-checkbox
        node-key="id"
        default-expand-all
        :props="{ label: 'label', children: 'children' }"
      />
      <template #footer>
        <el-button @click="permVisible = false">取消</el-button>
        <el-button type="primary" :loading="permSaving" :disabled="currentRole?.isSuper" @click="submitPermissions">
          保存权限
        </el-button>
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

.role-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 16px;
}

.role-card {
  border-radius: var(--radius-md);
}

.role-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.role-name {
  font-size: 16px;
  font-weight: 600;
  margin-right: 8px;
}

.role-tag {
  margin-right: 4px;
}

.role-desc {
  margin: 10px 0 6px;
  color: var(--text-regular);
  min-height: 22px;
}

.role-count {
  color: var(--text-secondary);
  font-size: 12px;
}

.perm-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin: 10px 0 14px;
  min-height: 24px;
}

.empty-perm {
  color: var(--text-placeholder);
  font-size: 12px;
}

.role-actions {
  display: flex;
  gap: 8px;
}

.dialog-alert {
  margin-bottom: 12px;
}
</style>
