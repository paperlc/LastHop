<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, reactive, ref, useTemplateRef, watch } from 'vue'
import { ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import {
  Aim,
  ArrowDown,
  Checked,
  Connection,
  CopyDocument,
  Delete,
  Expand,
  Fold,
  Key,
  Lock,
  Moon,
  Plus,
  Right,
  Setting,
  Sunny,
  SwitchButton,
  WarningFilled,
} from '@element-plus/icons-vue'

import { blank, exitDirty, parseExitLine, passwordKept, validHost, validPort, type Exit } from './exit'
import { post, type Reply } from './api'

type NavKey = 'exits' | 'manage'

const native = new URLSearchParams(location.search).has('native')
const token = location.hash.slice(1) || sessionStorage.getItem('panel') || ''
sessionStorage.setItem('panel', token)
try {
  history.replaceState(null, '', '/' + location.search)
} catch {
  /* opened outside the panel origin */
}

const prefs = {
  get(key: string): string | null {
    try {
      return localStorage.getItem(key)
    } catch {
      return null
    }
  },
  set(key: string, value: string) {
    try {
      localStorage.setItem(key, value)
    } catch {
      /* storage unavailable in private mode */
    }
  },
}
const themePref = prefs.get('panel-dark')

const ready = ref(false)
const busy = ref(false)
const exited = ref(false)
const rows = ref<Exit[]>([])
const current = ref(-1)
const on = ref(false)
const savedOn = ref(false)
const mac = ref(false)
const appWindow = ref(false)
const restart = ref(false)
const hasPassword = ref(false)
const checking = ref(false)
const dark = ref(false)
const ip = ref('尚未检测')
const scriptPath = ref('')
const message = ref<{ text: string; tone: 'info' | 'success' | 'warning' | 'error' }>({
  text: '正在读取配置…',
  tone: 'info',
})

// Navigation & expand/collapse states
const nav = ref<NavKey>('exits')
const sidebarCollapsed = ref(prefs.get('panel-collapsed') === '1')
watch(sidebarCollapsed, (value) => prefs.set('panel-collapsed', value ? '1' : '0'))
const showPaste = ref(false)
const authOpen = ref(false)
const activeGuides = ref<string[]>(['flow'])

const form = reactive<Exit>(blank())
const original = ref<Exit | null>(null)
const isDirty = computed(() =>
  exitDirty({ form, original: original.value, current: current.value, on: on.value, savedOn: savedOn.value }),
)
// Native window close hooks read this flag to confirm discarding edits.
watch(
  isDirty,
  (value) => {
    ;(window as unknown as { __lasthopDirty?: boolean }).__lasthopDirty = value
  },
  { immediate: true },
)
const onBeforeUnload = (event: BeforeUnloadEvent) => {
  if (!isDirty.value) return
  event.preventDefault()
  event.returnValue = ''
}
const paste = ref('')
const formRef = useTemplateRef<FormInstance>('formRef')

const locked = computed(() => busy.value || !ready.value)
const activeRow = computed(() => rows.value[0])
const isCreating = computed(() => current.value === -1)
const routeTarget = computed(() => {
  if (!on.value) return '原订阅出口'
  if (form.host) return `${form.host}:${form.port || '?'}`
  return activeRow.value ? `${activeRow.value.host}:${activeRow.value.port}` : '静态出口'
})
const ipChecked = computed(() => ip.value !== '尚未检测' && ip.value !== '检测中…' && !ip.value.startsWith('未能'))
const authBadge = computed(() => {
  if (form.username) return `账号: ${form.username}`
  if (hasPassword.value) return '已设认证'
  return '无认证'
})

function keepsPassword(): boolean {
  return passwordKept(original.value, hasPassword.value, form)
}

const rules: FormRules<Exit> = {
  protocol: [{ required: true, message: '请选择协议', trigger: 'change' }],
  host: [
    { required: true, message: '请填写服务器地址', trigger: 'blur' },
    {
      trigger: 'blur',
      validator: (_rule, value, callback) => {
        if (value && !validHost(value)) callback(new Error('地址只能包含字母、数字、点、冒号和连字符'))
        else callback()
      },
    },
  ],
  port: [
    {
      trigger: 'blur',
      validator: (_rule, value, callback) => {
        if (!validPort(value)) callback(new Error('端口需为 1 到 65535 的整数'))
        else callback()
      },
    },
  ],
  password: [
    {
      trigger: 'blur',
      validator: (_rule, value, callback) => {
        if (!!form.username !== !!value && !keepsPassword()) callback(new Error('请同时填写账号和密码，或同时留空'))
        else callback()
      },
    },
  ],
}

function say(text: string, tone: 'info' | 'success' | 'warning' | 'error' = 'info') {
  message.value = { text, tone }
}
// Dirty state itself is derived in exitDirty(); this only shows a hint.
function markDirty(hint = '有未保存的更改') {
  say(hint, 'warning')
}
function fill(row: Partial<Exit>) {
  form.protocol = row.protocol ?? 'socks5'
  form.host = row.host ?? ''
  form.port = row.port ?? ''
  form.username = row.username ?? ''
  form.password = ''
  original.value = { protocol: form.protocol, host: form.host, port: form.port, username: form.username, password: '' }
  nextTick(() => formRef.value?.clearValidate())
}

function selectRow(index: number) {
  if (locked.value) return
  const row = rows.value[index]
  if (!row) return
  nav.value = 'exits'
  current.value = index
  fill(row)
  hasPassword.value = !!row.username
  authOpen.value = !!row.username
  showPaste.value = false
  paste.value = ''
  on.value = true
  if (index !== 0 || !savedOn.value) {
    markDirty(`已切换至 ${row.host}:${row.port}，点击保存生效`)
  } else {
    say('', 'info')
  }
}

function startCreate() {
  if (locked.value) return
  nav.value = 'exits'
  current.value = -1
  fill(blank())
  original.value = null
  hasPassword.value = false
  authOpen.value = false
  showPaste.value = false
  paste.value = ''
  on.value = true
  markDirty('填写新出口信息后点击保存')
}

function cancelCreate() {
  if (!rows.value.length) return
  current.value = 0
  fill(rows.value[0])
  hasPassword.value = !!rows.value[0].username
  authOpen.value = !!rows.value[0].username
  showPaste.value = false
  paste.value = ''
  on.value = savedOn.value
  say('', 'info')
}

function onSwitchChange() {
  if (!rows.value.length && current.value !== -1) return
  markDirty(on.value ? '已开启链式代理，保存后生效' : '已关闭链式代理，保存后生效')
}

function togglePaste() {
  showPaste.value = !showPaste.value
  paste.value = ''
}

async function copyDiagnostics() {
  const text = [
    'LastHop 面板诊断信息',
    `时间：${new Date().toISOString()}`,
    `运行模式：${appWindow.value ? '原生窗口' : '浏览器'}`,
    `系统：${mac.value ? 'macOS' : navigator.platform || '其他'}`,
    `接管脚本：${scriptPath.value || '未找到'}`,
    `链式代理：${on.value ? '开启' : '关闭'}（已保存出口 ${rows.value.length} 个）`,
    `最近检测出口 IP：${ip.value}`,
    `最近状态：${message.value.text || '无'}`,
  ].join('\n')
  try {
    await navigator.clipboard.writeText(text)
    say('诊断信息已复制（不含令牌与密码），可直接粘贴反馈', 'success')
  } catch {
    say('复制失败，请检查剪贴板权限', 'error')
  }
}

function importLine() {
  const line = parseExitLine(paste.value)
  if (!line) {
    say('格式应为 地址:端口:账号:密码', 'error')
    return
  }
  Object.assign(form, line)
  original.value = null
  hasPassword.value = false
  authOpen.value = !!line.username
  paste.value = ''
  showPaste.value = false
  on.value = true
  markDirty('已拆分填入，请核对协议并保存')
}

async function confirm(text: string, title: string, ok: string): Promise<boolean> {
  try {
    await ElMessageBox.confirm(text, title, {
      confirmButtonText: ok,
      cancelButtonText: '取消',
      type: 'warning',
      confirmButtonClass: 'el-button--danger',
    })
    return true
  } catch {
    return false
  }
}

let checkTimer: number | undefined

function clearCheckTimer() {
  if (checkTimer !== undefined) {
    window.clearTimeout(checkTimer)
    checkTimer = undefined
  }
}

function scheduleCheck(delay: number, retriesLeft: number) {
  clearCheckTimer()
  checkTimer = window.setTimeout(async () => {
    checkTimer = undefined
    if (busy.value) return
    await call('check')
    if (retriesLeft > 0 && !busy.value && ip.value.startsWith('未能')) {
      say('出口暂未连通，3 秒后自动重试一次', 'warning')
      scheduleCheck(3000, retriesLeft - 1)
    }
  }, delay)
}

async function call(action: string, forget = false, index = current.value) {
  if (busy.value) return
  if (action !== 'check') clearCheckTimer()
  if (action === 'remove' && !(await confirm('移除链式配置并恢复原脚本？本地仍会保留上一次备份。', '移除配置', '移除'))) return
  const data: Record<string, unknown> = { on: on.value, restart: restart.value }
  if (action === 'save') {
    if (showPaste.value && paste.value) {
      say('整行信息尚未正确导入', 'error')
      return
    }
    if (!forget) {
      if (formRef.value) {
        const valid = await formRef.value.validate().catch(() => false)
        if (!valid) {
          if (!!form.username !== !!form.password && !keepsPassword()) authOpen.value = true
          say('请先修正表单中的错误', 'error')
          return
        }
      } else {
        const portOk = validPort(form.port)
        const hostOk = validHost(form.host)
        const authOk = !!form.username === !!form.password || keepsPassword()
        if (!hostOk || !portOk || !authOk) {
          nav.value = 'exits'
          if (!authOk) authOpen.value = true
          await nextTick()
          await formRef.value?.validate().catch(() => false)
          say('请先修正表单中的错误', 'error')
          return
        }
      }
    }
    data.index = index
    data.forget = forget
    Object.assign(data, {
      protocol: form.protocol,
      host: form.host,
      port: Number(form.port),
      username: form.username,
      password: form.password,
    })
  }
  busy.value = true
  if (action === 'check') {
    checking.value = true
    ip.value = '检测中…'
  }
  if (action === 'save' || action === 'remove') say('正在保存…', 'info')
  try {
    const result: Reply = await post(action, token, data)
    if (typeof result.window === 'boolean') appWindow.value = result.window
    if (result.error) {
      say(result.error, 'error')
      return
    }
    if (action === 'exit') {
      sessionStorage.removeItem('panel')
      exited.value = true
      return
    }
    if (action === 'check') {
      ip.value = result.ip || '未能连接，请检查 Clash 和节点'
      return
    }
    ready.value = true
    rows.value = result.entries || []
    mac.value = !!result.mac
    if (result.script) scriptPath.value = result.script
    const settings = result.settings || {}
    current.value = rows.value.length ? 0 : -1
    on.value = !!settings.on
    savedOn.value = !!settings.on
    fill(settings)
    hasPassword.value = !!result.hasPassword
    authOpen.value = !!settings.username
    showPaste.value = false
    paste.value = ''
    if (action === 'load') {
      restart.value = !!result.mac
    } else if (action === 'remove') {
      nav.value = 'exits'
    }
    ip.value = '尚未检测'
    if (action === 'load') say(settings.host ? '' : '尚未配置出口，请在右侧添加', 'info')
    else if (action === 'remove')
      say(
        result.restarted ? '已移除配置并请求重启。' : '已移除配置并恢复原脚本，请在 Clash 中重新加载订阅或重启 Clash。',
        'success',
      )
    else {
      say(
        result.restarted
          ? '已保存并请求重启，将自动检测出口。'
          : '已保存，请在 Clash 中重新加载订阅或重启 Clash；将自动检测出口。',
        'success',
      )
      if (on.value) {
        // Give Clash a moment to load the new script before probing the egress IP.
        scheduleCheck(result.restarted ? 5000 : 2000, 1)
      }
    }
  } catch (err) {
    const name = (err as { name?: string } | null)?.name
    say(
      name === 'TimeoutError' || name === 'AbortError'
        ? '请求超时，请检查 Clash 与网络后重试。'
        : '面板连接已断开，请重新打开应用。',
      'error',
    )
  } finally {
    busy.value = false
    checking.value = false
  }
}

async function removeRow(index: number) {
  if (!(await confirm('删除此出口？删除当前出口会关闭链式代理。', '删除出口', '删除'))) return
  call('save', true, index)
}

function toggleTheme() {
  dark.value = !dark.value
  prefs.set('panel-dark', dark.value ? '1' : '0')
}

const scheme = window.matchMedia('(prefers-color-scheme: dark)')
const syncScheme = (event: MediaQueryListEvent) => {
  // An explicit theme choice wins over later system changes.
  if (prefs.get('panel-dark') === null) dark.value = event.matches
}
watch(
  dark,
  (value) => {
    document.documentElement.classList.toggle('dark', value)
  },
  { immediate: true },
)

onMounted(() => {
  dark.value = themePref === null ? scheme.matches : themePref === '1'
  scheme.addEventListener('change', syncScheme)
  window.addEventListener('beforeunload', onBeforeUnload)
  call('load')
})
onUnmounted(() => {
  clearCheckTimer()
  window.removeEventListener('beforeunload', onBeforeUnload)
  scheme.removeEventListener('change', syncScheme)
})
</script>

<template>
  <div v-if="exited" class="done">
    <el-result
      icon="success"
      :title="appWindow ? '应用已退出' : '面板已退出'"
      :sub-title="appWindow ? '窗口即将关闭。' : '可以直接关闭此标签页。'"
    />
  </div>

  <div v-else class="viewport" :class="{ 'is-native': native }">
    <div class="app-frame" :class="{ 'is-collapsed': sidebarCollapsed }">
      <!-- Left Collapsible Sidebar -->
      <aside class="sidebar">
        <div class="sidebar-head">
          <div class="brand">
            <span class="logo">
              <el-icon :size="17"><Connection /></el-icon>
            </span>
            <div v-show="!sidebarCollapsed" class="brand-meta">
              <strong>LastHop</strong>
              <small>Clash Verge</small>
            </div>
          </div>
          <button
            type="button"
            class="icon-btn collapse-toggle"
            :title="sidebarCollapsed ? '展开侧边栏' : '收起侧边栏'"
            :aria-label="sidebarCollapsed ? '展开侧边栏' : '收起侧边栏'"
            @click="sidebarCollapsed = !sidebarCollapsed"
          >
            <el-icon :size="15"><component :is="sidebarCollapsed ? Expand : Fold" /></el-icon>
          </button>
        </div>

        <nav class="side-nav" aria-label="主导航">
          <span v-show="!sidebarCollapsed" class="side-section-label">工作区</span>
          <button
            type="button"
            class="nav-item"
            :class="{ active: nav === 'exits' }"
            :title="sidebarCollapsed ? '静态出口' : undefined"
            @click="nav = 'exits'"
          >
            <el-icon :size="16"><Connection /></el-icon>
            <span v-show="!sidebarCollapsed" class="nav-label">静态出口</span>
            <span v-show="!sidebarCollapsed" class="nav-badge">{{ rows.length }}</span>
          </button>
          <button
            type="button"
            class="nav-item"
            :class="{ active: nav === 'manage' }"
            :title="sidebarCollapsed ? '规则与维护' : undefined"
            @click="nav = 'manage'"
          >
            <el-icon :size="16"><Setting /></el-icon>
            <span v-show="!sidebarCollapsed" class="nav-label">规则与维护</span>
          </button>
        </nav>

        <!-- Sidebar Quick Controls (Always reachable) -->
        <div class="side-controls">
          <template v-if="!sidebarCollapsed">
            <span class="side-section-label">运行状态</span>
            <div class="control-card">
              <div class="control-row">
                <div class="control-title">
                  <strong>链式代理</strong>
                  <small :class="{ 'is-on': on }">{{ on ? '已启用' : '未启用' }}</small>
                </div>
                <el-switch
                  id="on"
                  v-model="on"
                  size="small"
                  :disabled="locked || (!rows.length && current !== -1)"
                  aria-label="开启链式代理"
                  @change="onSwitchChange"
                />
              </div>
            </div>

            <div class="control-card ip-card">
              <div class="ip-head">
                <span class="ip-label">实际出口 IP</span>
                <el-button
                  id="test"
                  size="small"
                  text
                  type="primary"
                  class="ip-check-btn"
                  :icon="Aim"
                  :loading="checking"
                  :disabled="locked"
                  @click="call('check')"
                >
                  检测
                </el-button>
              </div>
              <div id="ip" class="ip-value mono" :class="{ dim: checking, ok: ipChecked }">{{ ip }}</div>
            </div>
          </template>

          <template v-else>
            <button
              type="button"
              class="mini-status"
              :class="{ active: on }"
              :title="`链式代理：${on ? '已启用' : '未启用'}（点击展开操作）`"
              @click="sidebarCollapsed = false"
            >
              <span class="mini-dot"></span>
            </button>
            <button
              id="test"
              type="button"
              class="icon-btn"
              :title="`检测实际出口 IP（当前：${ip}）`"
              :disabled="locked || checking"
              @click="call('check')"
            >
              <el-icon :size="16"><Aim /></el-icon>
            </button>
          </template>
        </div>

        <div class="sidebar-foot">
          <button
            type="button"
            class="foot-btn"
            :title="dark ? '切换浅色模式' : '切换深色模式'"
            :aria-label="dark ? '切换浅色模式' : '切换深色模式'"
            @click="toggleTheme"
          >
            <el-icon :size="15"><component :is="dark ? Sunny : Moon" /></el-icon>
            <span v-show="!sidebarCollapsed">{{ dark ? '浅色外观' : '深色外观' }}</span>
          </button>
          <button
            id="exit"
            type="button"
            class="foot-btn danger"
            :disabled="busy"
            :title="appWindow ? '退出应用' : '退出面板'"
            @click="call('exit')"
          >
            <el-icon :size="15"><SwitchButton /></el-icon>
            <span v-show="!sidebarCollapsed">{{ appWindow ? '退出应用' : '退出面板' }}</span>
          </button>
        </div>
      </aside>

      <!-- Right Main Workspace -->
      <div class="workspace">
        <!-- Horizontal Top Header & Route Strip -->
        <header class="ws-head">
          <div class="ws-title">
            <h1>{{ nav === 'exits' ? '静态出口' : '规则与维护' }}</h1>
          </div>
          <div class="route-pill" :class="{ active: on }">
            <span class="route-dot"></span>
            <span>当前节点</span>
            <el-icon class="route-arrow"><Right /></el-icon>
            <span class="route-target" :class="{ mono: on }">{{ routeTarget }}</span>
            <template v-if="on">
              <el-icon class="route-arrow"><Right /></el-icon>
              <span>目标</span>
            </template>
          </div>
        </header>

        <!-- View 1: Horizontal Master-Detail Exit Manager -->
        <div v-if="nav === 'exits'" class="split-body">
          <!-- Middle Pane: Exit List -->
          <section class="list-pane">
            <div class="pane-head">
              <div class="pane-title">
                <h2>出口列表</h2>
                <span class="pill-count">{{ rows.length }}</span>
              </div>
              <el-button
                id="add"
                size="small"
                :type="isCreating ? 'primary' : ''"
                :plain="!isCreating"
                :icon="Plus"
                :disabled="locked"
                @click="startCreate"
              >
                添加
              </el-button>
            </div>

            <div id="rows" class="list-scroll">
              <div v-if="!rows.length" class="list-empty">
                <el-icon :size="22" class="empty-icon"><Connection /></el-icon>
                <p>尚未配置静态出口</p>
                <span>在右侧填写地址与端口后保存即可启用</span>
              </div>

              <div
                v-for="(row, index) in rows"
                :key="`${index}-${row.host}-${row.port}`"
                class="exit-card"
                :class="{ selected: current === index }"
                @click="selectRow(index)"
              >
                <div class="exit-card-top">
                  <span class="radio-dot" :class="{ on: current === index }"></span>
                  <span class="exit-host mono">{{ row.host }}:{{ row.port }}</span>
                  <button
                    v-if="rows.length >= 2"
                    type="button"
                    class="row-del"
                    :disabled="locked"
                    title="删除此出口"
                    :aria-label="`删除出口 ${row.host}`"
                    @click.stop="removeRow(index)"
                  >
                    <el-icon :size="14"><Delete /></el-icon>
                  </button>
                </div>

                <div class="exit-card-meta">
                  <span class="meta-chip proto">{{ row.protocol.toUpperCase() }}</span>
                  <span v-if="row.username" class="meta-chip">
                    <el-icon :size="11"><Key /></el-icon>
                    认证
                  </span>
                  <span v-if="index === 0 && on && current === 0 && !isDirty" class="meta-chip live">使用中</span>
                  <span v-else-if="current === index && isDirty" class="meta-chip pending">待保存</span>
                  <span v-else-if="index === 0" class="meta-chip">默认</span>
                </div>
              </div>
            </div>

            <div class="list-foot-hint">点击列表项切换并编辑；删除当前出口会关闭链式代理。</div>
          </section>

          <!-- Right Pane: Inspector & Editor -->
          <section class="detail-pane">
            <div class="pane-head">
              <div class="pane-title">
                <h2>{{ isCreating ? '新建静态出口' : '出口参数' }}</h2>
                <span v-if="!isCreating && rows[current]" class="subtitle mono">
                  {{ rows[current].host }}:{{ rows[current].port }}
                </span>
              </div>
              <div class="pane-tools">
                <el-button id="import" size="small" plain :icon="CopyDocument" :disabled="locked" @click="togglePaste">
                  {{ showPaste ? '收起导入' : '整行导入' }}
                </el-button>
                <el-button v-if="isCreating && rows.length" size="small" text @click="cancelCreate">取消</el-button>
              </div>
            </div>

            <div class="detail-scroll">
              <el-form ref="formRef" :model="form" :rules="rules" label-position="top" class="editor-form" @submit.prevent>
                <!-- Collapsible One-Line Import -->
                <el-collapse-transition>
                  <div v-if="showPaste" class="sub-panel paste-panel">
                    <el-form-item label="整行导入（粘贴后自动拆分地址、端口、账号与密码）">
                      <el-input
                        id="paste"
                        v-model="paste"
                        type="password"
                        show-password
                        autocomplete="new-password"
                        placeholder="地址:端口:账号:密码"
                        @input="importLine"
                      />
                    </el-form-item>
                  </div>
                </el-collapse-transition>

                <!-- Primary Connection Group -->
                <div class="form-group">
                  <div class="group-label">连接地址</div>
                  <div class="grid-conn">
                    <el-form-item label="协议" prop="protocol">
                      <el-select id="protocol" v-model="form.protocol" class="full-width" :disabled="locked" @change="markDirty()">
                        <el-option value="socks5" label="SOCKS5" />
                        <el-option value="http" label="HTTP" />
                        <el-option value="https" label="HTTPS" />
                      </el-select>
                    </el-form-item>
                    <el-form-item label="服务器地址" prop="host">
                      <el-input
                        id="host"
                        v-model="form.host"
                        placeholder="IP 或域名"
                        autocomplete="off"
                        :disabled="locked"
                        @input="markDirty()"
                      />
                    </el-form-item>
                    <el-form-item label="端口" prop="port">
                      <el-input
                        id="port"
                        v-model="form.port"
                        type="number"
                        placeholder="1080"
                        :disabled="locked"
                        @input="markDirty()"
                      />
                    </el-form-item>
                  </div>
                </div>

                <!-- Collapsible Credentials Section -->
                <div class="collapsible-box">
                  <button
                    type="button"
                    class="collapsible-trigger"
                    :aria-expanded="authOpen"
                    @click="authOpen = !authOpen"
                  >
                    <span class="collapsible-left">
                      <el-icon :size="14"><Lock /></el-icon>
                      <strong>认证凭据</strong>
                      <span class="collapsible-badge" :class="{ filled: !!form.username || hasPassword }">
                        {{ authBadge }}
                      </span>
                    </span>
                    <span class="collapsible-right">
                      <span>{{ authOpen ? '收起' : '展开' }}</span>
                      <el-icon class="chevron" :class="{ open: authOpen }"><ArrowDown /></el-icon>
                    </span>
                  </button>

                  <el-collapse-transition>
                    <div v-show="authOpen" class="collapsible-body">
                      <div class="grid-auth">
                        <el-form-item label="账号">
                          <el-input
                            id="username"
                            v-model="form.username"
                            placeholder="可选"
                            autocomplete="off"
                            :disabled="locked"
                            @input="markDirty()"
                          />
                        </el-form-item>
                        <el-form-item label="密码" prop="password">
                          <el-input
                            id="password"
                            v-model="form.password"
                            type="password"
                            show-password
                            autocomplete="new-password"
                            :placeholder="hasPassword ? '已保存，留空保留' : '可选'"
                            :disabled="locked"
                            @input="markDirty()"
                          />
                        </el-form-item>
                      </div>
                    </div>
                  </el-collapse-transition>
                </div>
              </el-form>
            </div>
          </section>
        </div>

        <!-- View 2: Horizontal 2-Column Rules & Maintenance -->
        <div v-else class="manage-body">
          <section class="manage-col">
            <h2 class="manage-heading">链路说明</h2>
            <el-collapse v-model="activeGuides" class="guide-collapse">
              <el-collapse-item title="链式出口如何工作？" name="flow">
                <p class="guide-p">
                  开启后，每个显式节点都会在原线路之后接入同一个静态出口（<code>前置节点 → 静态出口 → 目标</code>）。
                  直连（DIRECT）和拒绝（REJECT）规则不受影响。
                </p>
              </el-collapse-item>
              <el-collapse-item title="切换节点或订阅需要重配吗？" name="switch">
                <p class="guide-p">
                  不需要。在 Clash Verge 的「代理」页手动选节点、选择自动测速组或更新订阅时，静态出口会自动沿用。
                </p>
              </el-collapse-item>
              <el-collapse-item title="如何验证实际出口 IP？" name="verify">
                <p class="guide-p">
                  点击左侧栏的「检测」按钮，面板会经本机 Clash 代理端口（<code>mixed-port</code> / <code>port</code> /
                  <code>socks-port</code>）请求 ipify / AWS Check IP。
                  切换出口后请使用新连接进行验证。
                </p>
              </el-collapse-item>
              <el-collapse-item title="安全与隐私说明" name="privacy">
                <p class="guide-p">
                  面板仅监听 <code>127.0.0.1</code> 并校验随机令牌，不加载任何远程资源；{{
                    appWindow ? '关闭窗口即退出应用' : '空闲 30 分钟后自动退出'
                  }}。
                  凭据保存在本机全局脚本及备份中，请勿公开这些文件。
                </p>
              </el-collapse-item>
            </el-collapse>
          </section>

          <section class="manage-col">
            <h2 class="manage-heading">配置维护</h2>
            <div class="info-tile">
              <div class="tile-row">
                <span>当前状态</span>
                <strong>{{ on ? '链式代理已开启' : '链式代理未开启' }}</strong>
              </div>
              <div class="tile-row">
                <span>已保存出口</span>
                <strong class="mono">{{ rows.length }} 个</strong>
              </div>
              <div class="tile-row">
                <span>自动备份</span>
                <code class="mono">Script.js.chain-backup</code>
              </div>
              <div class="tile-row path-row">
                <span>配置脚本</span>
                <code class="mono path-value" :title="scriptPath">{{ scriptPath || '未找到' }}</code>
              </div>
            </div>

            <div>
              <el-button id="diag" size="small" plain :icon="CopyDocument" @click="copyDiagnostics">复制诊断信息</el-button>
            </div>

            <div class="danger-tile">
              <div class="danger-head">
                <el-icon :size="16"><WarningFilled /></el-icon>
                <strong>移除链式配置</strong>
              </div>
              <p>
                删除 <code>Script.js</code> 中的 LastHop 链式配置区块并恢复原脚本，同时清空所有已保存出口。仅剩最后一个出口时需通过此操作删除。
              </p>
              <el-button id="remove" size="small" type="danger" plain :icon="Delete" :disabled="locked" @click="call('remove')">
                移除配置并恢复原脚本
              </el-button>
            </div>
          </section>
        </div>

        <!-- Compact Bottom Action Footer -->
        <footer class="ws-foot" :class="{ dirty: isDirty }">
          <div id="msg" role="status" class="status-msg" :class="`tone-${message.tone}`">
            <span class="msg-dot"></span>
            <span>{{ message.text || (isDirty ? '有未保存的更改' : '配置已同步') }}</span>
          </div>
          <div class="foot-actions">
            <el-checkbox v-if="mac" v-model="restart" size="small" :disabled="locked">保存后重启 Clash</el-checkbox>
            <el-button id="save" type="primary" size="default" :icon="Checked" :disabled="locked" @click="call('save')">
              保存配置
            </el-button>
          </div>
        </footer>
      </div>
    </div>
  </div>
</template>
