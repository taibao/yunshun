<script setup lang="ts">
defineProps<{
  title: string
  description?: string
}>()
</script>

<template>
  <section class="page">
    <header class="page-head">
      <h1>{{ title }}</h1>
      <p v-if="description">{{ description }}</p>
    </header>
    <div class="placeholder-card">
      <p>页面骨架已就绪，业务交互待接入后端 API。</p>
      <p class="hint">参考原型：prototype/portal/{{ $route.path === '/' ? 'index' : $route.path.slice(1) }}.html</p>
    </div>
  </section>
</template>

<style scoped>
.page-head h1 {
  font-size: 24px;
  font-weight: 600;
}

.page-head p {
  margin-top: 8px;
  color: var(--text-secondary);
}

.placeholder-card {
  margin-top: 24px;
  padding: 48px 24px;
  text-align: center;
  color: var(--text-regular);
  background: var(--bg-white);
  border: 1px dashed var(--border-color);
  border-radius: var(--radius-lg);
}

.hint {
  margin-top: 8px;
  font-size: 12px;
  color: var(--text-secondary);
}
</style>
