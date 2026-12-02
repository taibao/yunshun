<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ApiError } from '@yunshu/shared'
import { portalApi } from '@/api'

const router = useRouter()
const form = reactive({ phone: '', code: '', password: '' })
const errorMessage = ref('')
const submitting = ref(false)

async function sendCode(): Promise<void> {
  errorMessage.value = ''
  try {
    await portalApi.post('/auth/sms-code', { phone: form.phone, scene: 'register' })
  } catch (error) {
    errorMessage.value = error instanceof ApiError ? error.message : '验证码发送失败'
  }
}

async function submit(): Promise<void> {
  errorMessage.value = ''
  submitting.value = true
  try {
    await portalApi.post('/auth/register', { phone: form.phone.trim(), code: form.code.trim(), password: form.password })
    await router.replace('/login')
  } catch (error) {
    errorMessage.value = error instanceof ApiError ? error.message : '注册失败，请稍后重试'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="auth-page">
    <form class="auth-card" @submit.prevent="submit">
      <h1>注册账号</h1>
      <label>
        <span>手机号</span>
        <input v-model="form.phone" type="tel" placeholder="请输入手机号" required />
      </label>
      <label>
        <span>验证码</span>
        <div class="code-row">
          <input v-model="form.code" inputmode="numeric" placeholder="6 位验证码" required />
          <button type="button" class="code-btn" @click="sendCode">获取验证码</button>
        </div>
      </label>
      <label>
        <span>密码</span>
        <input v-model="form.password" type="password" placeholder="6–20 位" required />
      </label>
      <p v-if="errorMessage" class="error">{{ errorMessage }}</p>
      <button class="submit" type="submit" :disabled="submitting">{{ submitting ? '提交中…' : '注册' }}</button>
      <div class="links">
        <RouterLink to="/login">已有账号，去登录</RouterLink>
      </div>
    </form>
  </div>
</template>

<style scoped>
.auth-page {
  min-height: 100vh;
  display: grid;
  place-items: center;
  background: var(--brand-gradient);
  padding: 24px;
}

.auth-card {
  width: min(400px, 100%);
  padding: 36px 32px;
  border-radius: var(--radius-lg);
  background: var(--bg-white);
  box-shadow: var(--shadow-lg);
}

h1 {
  font-size: 22px;
  margin-bottom: 24px;
  text-align: center;
}

label {
  display: block;
  margin-bottom: 16px;
}

label span {
  display: block;
  margin-bottom: 6px;
  color: var(--text-regular);
}

input {
  width: 100%;
  padding: 10px 12px;
  border: 1px solid var(--border-color);
  border-radius: var(--radius-sm);
  font-size: 14px;
}

.code-row {
  display: flex;
  gap: 8px;
}

.code-btn {
  flex: none;
  padding: 0 12px;
  border: 1px solid var(--primary-color);
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--primary-color);
  cursor: pointer;
}

.error {
  color: var(--danger-color);
  margin-bottom: 12px;
}

.submit {
  width: 100%;
  padding: 10px;
  border: none;
  border-radius: var(--radius-sm);
  background: var(--primary-color);
  color: #fff;
  font-size: 15px;
  cursor: pointer;
}

.links {
  margin-top: 16px;
  text-align: center;
  font-size: 13px;
}
</style>
