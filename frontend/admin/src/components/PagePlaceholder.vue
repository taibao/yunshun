<script setup lang="ts">
defineProps<{
  title: string
  description?: string
}>()
</script>

<template>
  <div class="admin-page">
    <h1 class="admin-page__title">{{ title }}</h1>
    <div class="admin-card">
      <p>{{ description ?? '页面骨架已就绪，业务交互待接入后端 API。' }}</p>
      <el-alert
        class="notice"
        type="info"
        :closable="false"
        show-icon
        title="工程骨架阶段"
        description="路由、布局、权限指令与请求封装已就绪；表格、表单与接口调用将随模块实现补充。"
      />
    </div>
  </div>
</template>

<style scoped>
.notice {
  margin-top: 16px;
}
</style>
