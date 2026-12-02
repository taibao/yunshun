<script setup lang="ts">
import { computed, onMounted, ref, type Component } from 'vue'
import { useRoute, useRouter, RouterView } from 'vue-router'
import { ElMessageBox } from 'element-plus'
import {
  ChatLineSquare,
  Collection,
  DataLine,
  Document,
  EditPen,
  Guide,
  Key,
  Setting,
  User,
  UserFilled,
  VideoPlay
} from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const collapsed = ref(false)
const restoring = ref(false)

interface MenuItem {
  path: string
  title: string
  icon: Component
  permission?: string
  superOnly?: boolean
}

interface MenuGroup {
  key: string
  title: string
  icon: Component
  children: MenuItem[]
}

// 后台菜单按业务域分组；展开/收起由 Element Plus 子菜单管理。
const menuGroups: MenuGroup[] = [
  {
    key: 'overview',
    title: '概览',
    icon: DataLine,
    children: [
      { path: '/dashboard', title: '数据看板', icon: DataLine, permission: 'dashboard:view' }
    ]
  },
  {
    key: 'content',
    title: '内容管理',
    icon: Collection,
    children: [
      { path: '/subjects', title: '学科管理', icon: Collection, permission: 'subject:view' },
      { path: '/courses', title: 'B站课程库', icon: VideoPlay, permission: 'course:view' },
      { path: '/questions', title: '题库管理', icon: EditPen, permission: 'question:view' },
      { path: '/question-bank', title: '面试题库管理', icon: ChatLineSquare, permission: 'interviewbank:view' },
      { path: '/routes', title: '学习路线管理', icon: Guide, permission: 'route:view' }
    ]
  },
  {
    key: 'people',
    title: '用户与权限',
    icon: UserFilled,
    children: [
      { path: '/students', title: '学员管理', icon: User, permission: 'student:view' },
      { path: '/users', title: '用户管理', icon: UserFilled, permission: 'user:view' },
      { path: '/roles', title: '角色管理', icon: Key, superOnly: true }
    ]
  },
  {
    key: 'system',
    title: '系统管理',
    icon: Setting,
    children: [
      { path: '/logs', title: '操作日志', icon: Document, permission: 'system:log_view' },
      { path: '/settings', title: '系统设置', icon: Setting, permission: 'system:setting' }
    ]
  }
]

const openGroups = menuGroups.map((group) => group.key)

function isVisible(item: MenuItem): boolean {
  // 未登录或正在恢复会话时展示全部菜单，仅作导航；接口权限由服务端校验。
  if (!auth.isLoggedIn || restoring.value) return true
  if (item.superOnly) return auth.isSuper
  if (item.permission) return auth.hasPermission(item.permission)
  return true
}

const visibleGroups = computed(() =>
  menuGroups
    .map((group) => ({ ...group, children: group.children.filter(isVisible) }))
    .filter((group) => group.children.length > 0)
)

// 刷新页面后 Token 仍在 localStorage，但用户与权限只保存在内存中；进入后台时重新拉取。
onMounted(async () => {
  if (!auth.isLoggedIn || auth.admin) return
  restoring.value = true
  try {
    await auth.fetchMe()
  } catch {
    auth.logout()
    if (import.meta.env.VITE_AUTH_GUARD === 'true') {
      await router.replace('/login')
    }
  } finally {
    restoring.value = false
  }
})

async function handleLogout(): Promise<void> {
  try {
    await ElMessageBox.confirm('确定要退出管理后台吗？', '提示', { type: 'warning' })
  } catch {
    return
  }
  auth.logout()
  await router.replace('/login')
}
</script>

<template>
  <el-container class="admin-shell">
    <el-aside :width="collapsed ? '64px' : '220px'" class="admin-aside">
      <div class="brand">
        <span class="brand-mark" />
        <span v-if="!collapsed" class="brand-name">云枢智学</span>
      </div>
      <el-menu
        :default-active="route.path"
        :default-openeds="openGroups"
        :collapse="collapsed"
        :unique-opened="false"
        router
        class="admin-menu"
      >
        <template v-for="group in visibleGroups" :key="group.key">
          <el-sub-menu v-if="group.children.length > 1" :index="group.key">
            <template #title>
              <el-icon><component :is="group.icon" /></el-icon>
              <span>{{ group.title }}</span>
            </template>
            <el-menu-item v-for="item in group.children" :key="item.path" :index="item.path">
              <el-icon><component :is="item.icon" /></el-icon>
              <span>{{ item.title }}</span>
            </el-menu-item>
          </el-sub-menu>

          <el-menu-item v-else :index="group.children[0].path">
            <el-icon><component :is="group.children[0].icon" /></el-icon>
            <span>{{ group.children[0].title }}</span>
          </el-menu-item>
        </template>
      </el-menu>
    </el-aside>

    <el-container>
      <el-header class="admin-header">
        <el-button text @click="collapsed = !collapsed">{{ collapsed ? '展开' : '收起' }}</el-button>
        <div class="header-right">
          <span class="welcome">你好，{{ auth.admin?.username ?? '管理员' }}</span>
          <el-button text @click="handleLogout">退出登录</el-button>
        </div>
      </el-header>
      <el-main class="admin-main">
        <RouterView />
      </el-main>
    </el-container>
  </el-container>
</template>

<style scoped>
.admin-shell {
  min-height: 100vh;
}

.admin-aside {
  background: var(--bg-dark);
  color: #fff;
  transition: width 0.2s ease;
  overflow: hidden;
}

.brand {
  height: 60px;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 18px;
  color: #fff;
  font-size: 16px;
  font-weight: 600;
}

.brand-mark {
  width: 22px;
  height: 22px;
  border-radius: 6px;
  background: var(--brand-mark-gradient);
  flex: none;
}

.admin-menu {
  border-right: none;
  background: transparent;
}

.admin-menu :deep(.el-menu-item),
.admin-menu :deep(.el-sub-menu__title) {
  color: rgba(255, 255, 255, 0.72);
}

.admin-menu :deep(.el-menu-item:hover),
.admin-menu :deep(.el-sub-menu__title:hover) {
  color: #fff;
  background: rgba(255, 255, 255, 0.08);
}

.admin-menu :deep(.el-menu-item.is-active) {
  color: #fff;
  background: rgba(255, 255, 255, 0.12);
}

.admin-menu :deep(.el-sub-menu .el-menu) {
  background: transparent;
}

.admin-menu :deep(.el-sub-menu__title .el-icon),
.admin-menu :deep(.el-menu-item .el-icon) {
  margin-right: 8px;
}

.admin-header {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: var(--bg-white);
  box-shadow: var(--shadow-sm);
}

.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.welcome {
  color: var(--text-regular);
  font-size: 13px;
}

.admin-main {
  padding: 0;
  background: var(--bg-color);
}
</style>
