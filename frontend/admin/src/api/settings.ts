import { adminApi } from './index'
import type { AISettings, AITestResult, BasicSettings, SystemSettings } from '@/types/account'

export function getSettings(): Promise<SystemSettings> {
  return adminApi.get<SystemSettings>('/settings')
}

export function updateBasicSettings(payload: BasicSettings): Promise<BasicSettings> {
  return adminApi.put<BasicSettings>('/settings/basic', payload)
}

export interface AISettingsPayload {
  provider: string
  model: string
  baseUrl?: string | null
  apiKey?: string
  maxTokens?: number | null
  temperature?: number | null
  enabled: boolean
}

export function updateAISettings(payload: AISettingsPayload): Promise<AISettings> {
  return adminApi.put<AISettings>('/settings/ai', payload)
}

export function testAIConnection(payload: {
  provider: string
  model: string
  baseUrl?: string | null
  apiKey?: string
}): Promise<AITestResult> {
  return adminApi.post<AITestResult>('/settings/ai/test', payload)
}

export function uploadSettingAsset(file: File, type: 'logo' | 'avatar'): Promise<{ url: string }> {
  const formData = new FormData()
  formData.append('file', file)
  formData.append('type', type)
  return adminApi.upload<{ url: string }>('/settings/assets', formData)
}
