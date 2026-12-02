<script setup lang="ts">
import { onMounted } from 'vue'
import { RouterLink, RouterView } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()

// 刷新后只保留 Token；进入前台时重新拉取学员资料。
onMounted(async () => {
  if (!auth.isLoggedIn || auth.user) return
  try {
    await auth.fetchMe()
  } catch {
    auth.logout()
  }
})

const navItems = [
  { to: '/', label: '首页' },
  { to: '/questions', label: '题库' },
  { to: '/practice', label: '刷题' },
  { to: '/wrong-book', label: '错题本' },
  { to: '/routes', label: '学习路线' },
  { to: '/ai-config', label: 'AI 面试' }
]
</script>

<template>
  <div class="portal-shell">
    <header class="portal-header">
      <RouterLink to="/" class="brand">
        <span class="brand-mark" />
        <span class="brand-name">云枢智学</span>
      </RouterLink>
      <nav class="portal-nav">
        <RouterLink v-for="item in navItems" :key="item.to" :to="item.to" class="nav-link">
          {{ item.label }}
        </RouterLink>
      </nav>
      <div class="portal-actions">
        <RouterLink v-if="!auth.isLoggedIn" to="/login" class="nav-link">登录</RouterLink>
        <RouterLink v-else to="/profile" class="nav-link">个人中心</RouterLink>
      </div>
    </header>

    <main>
      <RouterView />
    </main>

    <footer class="portal-footer">© 云枢智学 · 工程骨架</footer>
  </div>
</template>

<style scoped>
.portal-shell {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.portal-header {
  display: flex;
  align-items: center;
  gap: 32px;
  padding: 0 24px;
  height: 64px;
  background: var(--bg-white);
  box-shadow: var(--shadow-sm);
  position: sticky;
  top: 0;
  z-index: 10;
}

.brand {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--text-primary);
  font-size: 18px;
  font-weight: 600;
}

.brand-mark {
  width: 22px;
  height: 22px;
  border-radius: 6px;
  background: var(--brand-mark-gradient);
}

.portal-nav {
  display: flex;
  gap: 20px;
  flex: 1;
}

.nav-link {
  color: var(--text-regular);
  padding: 4px 0;
}

.nav-link.router-link-active {
  color: var(--primary-color);
  font-weight: 500;
}

.portal-actions {
  display: flex;
  gap: 16px;
}

main {
  flex: 1;
}

.portal-footer {
  padding: 20px;
  text-align: center;
  color: var(--text-secondary);
  font-size: 12px;
}
</style>
