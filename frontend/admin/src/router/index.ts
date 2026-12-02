import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { useAuthStore } from '@/stores/auth'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    component: AdminLayout,
    redirect: '/dashboard',
    children: [
      { path: 'dashboard', name: 'dashboard', component: () => import('@/views/DashboardView.vue'), meta: { title: '数据看板', permission: 'dashboard:view' } },
      { path: 'subjects', name: 'subjects', component: () => import('@/views/SubjectsView.vue'), meta: { title: '学科管理', permission: 'subject:view' } },
      { path: 'courses', name: 'courses', component: () => import('@/views/CoursesView.vue'), meta: { title: 'B站课程库', permission: 'course:view' } },
      { path: 'questions', name: 'questions', component: () => import('@/views/QuestionsView.vue'), meta: { title: '题库管理', permission: 'question:view' } },
      { path: 'question-bank', name: 'question-bank', component: () => import('@/views/QuestionBankView.vue'), meta: { title: '面试题库管理', permission: 'interviewbank:view' } },
      { path: 'routes', name: 'routes', component: () => import('@/views/RoutesView.vue'), meta: { title: '学习路线管理', permission: 'route:view' } },
      { path: 'students', name: 'students', component: () => import('@/views/StudentsView.vue'), meta: { title: '学员管理', permission: 'student:view' } },
      { path: 'users', name: 'users', component: () => import('@/views/UsersView.vue'), meta: { title: '用户管理', permission: 'user:view' } },
      { path: 'roles', name: 'roles', component: () => import('@/views/RolesView.vue'), meta: { title: '角色管理', superOnly: true } },
      { path: 'logs', name: 'logs', component: () => import('@/views/LogsView.vue'), meta: { title: '操作日志', permission: 'system:log_view' } },
      { path: 'settings', name: 'settings', component: () => import('@/views/SettingsView.vue'), meta: { title: '系统设置', permission: 'system:setting' } }
    ]
  },
  { path: '/login', name: 'login', component: () => import('@/views/LoginView.vue'), meta: { title: '后台登录', public: true } },
  { path: '/:pathMatch(.*)*', redirect: '/dashboard' }
]

const router = createRouter({
  // 生产环境由 Nginx 挂在 /admin/ 下，Vite 通过 base 注入该前缀。
  history: createWebHistory(import.meta.env.BASE_URL),
  routes
})

// 后端认证接口落地前默认关闭；可通过 VITE_AUTH_GUARD=true 开启。
const guardEnabled = import.meta.env.VITE_AUTH_GUARD === 'true'

router.beforeEach((to) => {
  document.title = to.meta.title ? `${to.meta.title} · 云枢智学管理后台` : '云枢智学管理后台'
  if (!guardEnabled) return true

  const auth = useAuthStore()
  if (!to.meta.public && !auth.isLoggedIn) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  if (to.meta.public && auth.isLoggedIn) {
    return { path: '/dashboard' }
  }
  if (to.meta.superOnly && !auth.isSuper) {
    return { path: '/dashboard' }
  }
  if (to.meta.permission && !auth.hasPermission(to.meta.permission as string)) {
    return { path: '/dashboard' }
  }
  return true
})

export default router
