import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import PortalLayout from '@/layouts/PortalLayout.vue'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    component: PortalLayout,
    children: [
      { path: '', name: 'home', component: () => import('@/views/HomeView.vue'), meta: { title: '首页' } },
      { path: 'profile', name: 'profile', component: () => import('@/views/ProfileView.vue'), meta: { title: '个人中心', requiresAuth: true } },
      { path: 'questions', name: 'questions', component: () => import('@/views/QuestionsView.vue'), meta: { title: '题库' } },
      { path: 'practice', name: 'practice', component: () => import('@/views/PracticeView.vue'), meta: { title: '刷题练习' } },
      { path: 'wrong-book', name: 'wrong-book', component: () => import('@/views/WrongBookView.vue'), meta: { title: '错题本', requiresAuth: true } },
      { path: 'routes', name: 'routes', component: () => import('@/views/RoutesView.vue'), meta: { title: '学习路线' } },
      { path: 'ai-config', name: 'ai-config', component: () => import('@/views/AiConfigView.vue'), meta: { title: 'AI 面试配置', requiresAuth: true } },
      { path: 'ai-interview', name: 'ai-interview', component: () => import('@/views/AiInterviewView.vue'), meta: { title: 'AI 模拟面试', requiresAuth: true } },
      { path: 'interview-report', name: 'interview-report', component: () => import('@/views/InterviewReportView.vue'), meta: { title: '面试报告', requiresAuth: true } },
      { path: 'interview-history', name: 'interview-history', component: () => import('@/views/InterviewHistoryView.vue'), meta: { title: '面试历史', requiresAuth: true } }
    ]
  },
  { path: '/login', name: 'login', component: () => import('@/views/LoginView.vue'), meta: { title: '登录', public: true } },
  { path: '/register', name: 'register', component: () => import('@/views/RegisterView.vue'), meta: { title: '注册', public: true } },
  { path: '/forgot-password', name: 'forgot-password', component: () => import('@/views/ForgotPasswordView.vue'), meta: { title: '找回密码', public: true } },
  { path: '/:pathMatch(.*)*', redirect: '/' }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 鉴权守卫：后端认证接口落地前默认关闭，可通过 VITE_AUTH_GUARD=true 开启。
const guardEnabled = import.meta.env.VITE_AUTH_GUARD === 'true'

router.beforeEach((to) => {
  document.title = to.meta.title ? `${to.meta.title} · 云枢智学` : '云枢智学'
  if (!guardEnabled) return true
  const token = localStorage.getItem('yunshu.portal.token')
  if (to.meta.requiresAuth && !token) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  return true
})

export default router
