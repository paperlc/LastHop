import { createApp } from 'vue'
import {
  ElButton,
  ElCheckbox,
  ElCollapse,
  ElCollapseItem,
  ElCollapseTransition,
  ElForm,
  ElFormItem,
  ElIcon,
  ElInput,
  ElOption,
  ElResult,
  ElSelect,
  ElSwitch,
  provideGlobalConfig,
} from 'element-plus'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import 'element-plus/es/components/button/style/css'
import 'element-plus/es/components/checkbox/style/css'
import 'element-plus/es/components/collapse/style/css'
import 'element-plus/es/components/collapse-item/style/css'
import 'element-plus/es/components/form/style/css'
import 'element-plus/es/components/form-item/style/css'
import 'element-plus/es/components/icon/style/css'
import 'element-plus/es/components/input/style/css'
import 'element-plus/es/components/option/style/css'
import 'element-plus/es/components/result/style/css'
import 'element-plus/es/components/select/style/css'
import 'element-plus/es/components/switch/style/css'
import 'element-plus/es/components/message-box/style/css'
import 'element-plus/theme-chalk/dark/css-vars.css'
import App from './App.vue'
import './style.css'

const app = createApp(App)
for (const component of [
  ElButton,
  ElCheckbox,
  ElCollapse,
  ElCollapseItem,
  ElCollapseTransition,
  ElForm,
  ElFormItem,
  ElIcon,
  ElInput,
  ElOption,
  ElResult,
  ElSelect,
  ElSwitch,
]) {
  app.use(component)
}
provideGlobalConfig({ locale: zhCn }, app, true)
app.mount('#app')
