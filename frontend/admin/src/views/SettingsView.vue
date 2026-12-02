<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, type UploadRequestOptions } from 'element-plus'
import {
  getSettings,
  testAIConnection,
  updateAISettings,
  updateBasicSettings,
  uploadSettingAsset
} from '@/api/settings'
import type { AITestResult } from '@/types/account'
import { messageOf } from '@/utils/error'

const activeTab = ref('basic')
const loading = ref(false)
const savingBasic = ref(false)
const savingAI = ref(false)
const testingAI = ref(false)
const uploading = reactive({ logo: false, avatar: false })
const testResult = ref<AITestResult | null>(null)

const basicForm = reactive({
  platformName: '',
  platformDescription: '',
  logoUrl: '',
  defaultAvatarUrl: ''
})

const aiForm = reactive({
  provider: 'deepseek',
  model: 'deepseek-chat',
  baseUrl: 'https://api.deepseek.com',
  apiKey: '',
  maxTokens: 4096,
  temperature: 0.7,
  enabled: false
})

const apiKeyMasked = ref<string | null>(null)
const hasApiKey = ref(false)

async function loadSettings(): Promise<void> {
  loading.value = true
  try {
    const settings = await getSettings()
    Object.assign(basicForm, settings.basic)
    Object.assign(aiForm, {
      provider: settings.ai.provider || 'deepseek',
      model: settings.ai.model || 'deepseek-chat',
      baseUrl: settings.ai.baseUrl || '',
      apiKey: '',
      maxTokens: settings.ai.maxTokens ?? 4096,
      temperature: settings.ai.temperature ?? 0.7,
      enabled: settings.ai.enabled
    })
    apiKeyMasked.value = settings.ai.apiKeyMasked
    hasApiKey.value = settings.ai.hasApiKey
  } catch (error) {
    ElMessage.error(messageOf(error, '加载系统设置失败'))
  } finally {
    loading.value = false
  }
}

async function saveBasic(): Promise<void> {
  if (!basicForm.platformName.trim()) {
    ElMessage.warning('请输入平台名称')
    return
  }
  savingBasic.value = true
  try {
    const result = await updateBasicSettings({ ...basicForm })
    Object.assign(basicForm, result)
    ElMessage.success('基本设置已保存')
  } catch (error) {
    ElMessage.error(messageOf(error))
  } finally {
    savingBasic.value = false
  }
}

async function saveAI(): Promise<void> {
  if (!aiForm.provider.trim() || !aiForm.model.trim()) {
    ElMessage.warning('厂商与模型不能为空')
    return
  }
  savingAI.value = true
  try {
    const result = await updateAISettings({
      provider: aiForm.provider.trim(),
      model: aiForm.model.trim(),
      baseUrl: aiForm.baseUrl.trim() || null,
      apiKey: aiForm.apiKey || undefined,
      maxTokens: aiForm.maxTokens,
      temperature: aiForm.temperature,
      enabled: aiForm.enabled
    })
    apiKeyMasked.value = result.apiKeyMasked
    hasApiKey.value = result.hasApiKey
    aiForm.apiKey = ''
    ElMessage.success('AI 配置已保存')
  } catch (error) {
    ElMessage.error(messageOf(error))
  } finally {
    savingAI.value = false
  }
}

async function testConnection(): Promise<void> {
  testingAI.value = true
  testResult.value = null
  try {
    testResult.value = await testAIConnection({
      provider: aiForm.provider.trim(),
      model: aiForm.model.trim(),
      baseUrl: aiForm.baseUrl.trim() || null,
      apiKey: aiForm.apiKey || undefined
    })
  } catch (error) {
    testResult.value = { success: false, latencyMs: 0, message: messageOf(error, '测试失败') }
  } finally {
    testingAI.value = false
  }
}

function uploadAsset(type: 'logo' | 'avatar', options: UploadRequestOptions): Promise<void> {
  const file = options.file
  uploading[type] = true
  return uploadSettingAsset(file, type)
    .then((result) => {
      if (type === 'logo') basicForm.logoUrl = result.url
      else basicForm.defaultAvatarUrl = result.url
      ElMessage.success('上传成功')
      options.onSuccess(result)
    })
    .catch((error) => {
      const message = messageOf(error, '上传失败')
      ElMessage.error(message)
      const uploadError = Object.assign(new Error(message), {
        status: 0,
        method: 'POST',
        url: '/api/admin/settings/assets'
      })
      options.onError(uploadError as Parameters<typeof options.onError>[0])
    })
    .finally(() => {
      uploading[type] = false
    })
}

const uploadLogo = (options: UploadRequestOptions): Promise<void> => uploadAsset('logo', options)
const uploadAvatar = (options: UploadRequestOptions): Promise<void> => uploadAsset('avatar', options)

function beforeUpload(file: File): boolean {
  const allowed = ['image/jpeg', 'image/png', 'image/webp']
  if (!allowed.includes(file.type)) {
    ElMessage.warning('仅支持 jpg/png/webp')
    return false
  }
  if (file.size > 2 * 1024 * 1024) {
    ElMessage.warning('图片不能超过 2MB')
    return false
  }
  return true
}

onMounted(loadSettings)
</script>

<template>
  <div class="admin-page">
    <h1 class="admin-page__title">系统设置</h1>

    <el-card v-loading="loading" shadow="never">
      <el-tabs v-model="activeTab">
        <el-tab-pane label="基本设置" name="basic">
          <el-form label-width="110px" class="settings-form">
            <el-form-item label="平台名称" required>
              <el-input v-model="basicForm.platformName" maxlength="50" show-word-limit />
            </el-form-item>
            <el-form-item label="平台描述">
              <el-input v-model="basicForm.platformDescription" type="textarea" :rows="3" maxlength="500" show-word-limit />
            </el-form-item>
            <el-form-item label="平台 Logo">
              <div class="asset-row">
                <el-image v-if="basicForm.logoUrl" :src="basicForm.logoUrl" class="asset-preview" fit="contain" />
                <el-upload :show-file-list="false" :http-request="uploadLogo" :before-upload="beforeUpload">
                  <el-button :loading="uploading.logo">上传 Logo</el-button>
                </el-upload>
                <el-input v-model="basicForm.logoUrl" placeholder="或直接填写 URL" style="width: 320px" />
              </div>
            </el-form-item>
            <el-form-item label="默认头像">
              <div class="asset-row">
                <el-image v-if="basicForm.defaultAvatarUrl" :src="basicForm.defaultAvatarUrl" class="asset-preview" fit="cover" />
                <el-upload :show-file-list="false" :http-request="uploadAvatar" :before-upload="beforeUpload">
                  <el-button :loading="uploading.avatar">上传头像</el-button>
                </el-upload>
                <el-input v-model="basicForm.defaultAvatarUrl" placeholder="或直接填写 URL" style="width: 320px" />
              </div>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" :loading="savingBasic" @click="saveBasic">保存</el-button>
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="AI 配置" name="ai">
          <el-form label-width="110px" class="settings-form">
            <el-form-item label="厂商" required>
              <el-select v-model="aiForm.provider" style="width: 220px">
                <el-option label="DeepSeek" value="deepseek" />
              </el-select>
            </el-form-item>
            <el-form-item label="模型" required>
              <el-input v-model="aiForm.model" placeholder="如 deepseek-chat" style="width: 300px" />
            </el-form-item>
            <el-form-item label="Base URL">
              <el-input v-model="aiForm.baseUrl" placeholder="https://api.deepseek.com" style="width: 360px" />
            </el-form-item>
            <el-form-item label="API Key">
              <el-input
                v-model="aiForm.apiKey"
                type="password"
                show-password
                autocomplete="new-password"
                style="width: 360px"
                :placeholder="hasApiKey ? `已配置 ${apiKeyMasked ?? ''}，留空保持不变` : '尚未配置'"
              />
            </el-form-item>
            <el-form-item label="最大 Token">
              <el-input-number v-model="aiForm.maxTokens" :min="1" :max="32768" :step="256" />
            </el-form-item>
            <el-form-item label="温度">
              <el-slider v-model="aiForm.temperature" :min="0" :max="2" :step="0.1" show-input style="width: 420px" />
            </el-form-item>
            <el-form-item label="启用 AI">
              <el-switch v-model="aiForm.enabled" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" :loading="savingAI" @click="saveAI">保存</el-button>
              <el-button :loading="testingAI" @click="testConnection">测试连接</el-button>
            </el-form-item>
            <el-form-item v-if="testResult">
              <el-alert
                :type="testResult.success ? 'success' : 'error'"
                :title="testResult.message"
                :description="testResult.success ? `耗时 ${testResult.latencyMs} ms` : undefined"
                :closable="false"
                show-icon
              />
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="安全设置" name="security">
          <el-empty description="安全设置字段尚未在需求中定义，本期仅保留分组（P9）" />
        </el-tab-pane>
      </el-tabs>
    </el-card>
  </div>
</template>

<style scoped>
.settings-form {
  max-width: 760px;
  padding-top: 8px;
}

.asset-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.asset-preview {
  width: 48px;
  height: 48px;
  border: 1px solid var(--border-light);
  border-radius: var(--radius-sm);
  background: var(--bg-color);
}
</style>
