import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ElementPlus from 'element-plus'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import * as ElementPlusIconsVue from '@element-plus/icons-vue'
import 'element-plus/dist/index.css'
import '@yunshu/shared/styles/variables.css'

import App from './App.vue'
import router from './router'
import { permission } from './directives/permission'
import './styles/global.css'

const app = createApp(App)

// 全局注册 Element Plus 图标，模板里可直接使用 <el-icon><Plus /></el-icon>。
for (const [name, component] of Object.entries(ElementPlusIconsVue)) {
  app.component(name, component)
}

app.use(createPinia())
app.use(router)
app.use(ElementPlus, { locale: zhCn })
app.directive('permission', permission)
app.mount('#app')
