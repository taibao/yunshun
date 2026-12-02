import type { Directive } from 'vue'
import { useAuthStore } from '@/stores/auth'

/**
 * 按钮级权限控制：
 *
 *   <el-button v-permission="'question:add'">新增</el-button>
 *   <el-button v-permission="['user:edit', 'user:disable']">操作</el-button>
 *
 * 无权限时直接移除元素；超级管理员放行。仅用于 UI 隐藏，服务端仍会校验。
 */
export const permission: Directive<HTMLElement, string | string[]> = {
  mounted(el, binding) {
    const auth = useAuthStore()
    if (!binding.value) return
    if (!auth.hasPermission(binding.value)) {
      el.parentNode?.removeChild(el)
    }
  }
}
