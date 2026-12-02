<script setup lang="ts">
import { RouterLink } from 'vue-router'
</script>

<template>
  <section class="page home">
    <div class="hero">
      <h1>云枢智学</h1>
      <p>AI 驱动的学习平台 · 题库、刷题、学习路线与模拟面试</p>
      <div class="hero-actions">
        <RouterLink to="/questions" class="btn primary">开始学习</RouterLink>
        <RouterLink to="/ai-config" class="btn">AI 模拟面试</RouterLink>
      </div>
    </div>

    <div class="cards">
      <article class="card">
        <h3>题库刷题</h3>
        <p>按阶段、难度筛选题目，支持顺序与随机练习。</p>
      </article>
      <article class="card">
        <h3>学习路线</h3>
        <p>按路线顺序学习课程，记录每一门课程的完成进度。</p>
      </article>
      <article class="card">
        <h3>AI 面试</h3>
        <p>选择方向与难度，逐题作答并获得评分与改进报告。</p>
      </article>
    </div>
  </section>
</template>

<style scoped>
.hero {
  padding: 56px 32px;
  border-radius: var(--radius-lg);
  color: #fff;
  background: var(--brand-gradient);
  text-align: center;
}

.hero h1 {
  font-size: 32px;
  letter-spacing: 2px;
}

.hero p {
  margin-top: 12px;
  opacity: 0.9;
}

.hero-actions {
  margin-top: 28px;
  display: flex;
  gap: 12px;
  justify-content: center;
}

.btn {
  display: inline-block;
  padding: 10px 24px;
  border-radius: var(--radius-round);
  background: rgba(255, 255, 255, 0.16);
  color: #fff;
  border: 1px solid rgba(255, 255, 255, 0.5);
}

.btn.primary {
  background: #fff;
  color: var(--primary-dark);
  border-color: #fff;
}

.cards {
  margin-top: 24px;
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 16px;
}

.card {
  padding: 24px;
  background: var(--bg-white);
  border-radius: var(--radius-md);
  box-shadow: var(--shadow-sm);
}

.card h3 {
  font-size: 16px;
}

.card p {
  margin-top: 8px;
  color: var(--text-secondary);
}
</style>
