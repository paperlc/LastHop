<script setup lang="ts">
import { ref } from 'vue'
import { CopyDocument, Delete, WarningFilled } from '@element-plus/icons-vue'

defineProps<{
  appWindow: boolean
  on: boolean
  rowsCount: number
  scriptPath: string
  locked: boolean
}>()

const emit = defineEmits<{ remove: []; diag: [] }>()
const activeGuides = ref<string[]>(['flow'])
</script>

<template>
  <div class="manage-body">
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
            凭据保存在本机全局脚本及备份中，请勿公开这些文件；移除配置时可选择同时删除备份。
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
          <strong class="mono">{{ rowsCount }} 个</strong>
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
        <el-button id="diag" size="small" plain :icon="CopyDocument" @click="emit('diag')">复制诊断信息</el-button>
      </div>

      <div class="danger-tile">
        <div class="danger-head">
          <el-icon :size="16"><WarningFilled /></el-icon>
          <strong>移除链式配置</strong>
        </div>
        <p>
          删除 <code>Script.js</code> 中的 LastHop 链式配置区块并恢复原脚本，同时清空所有已保存出口。仅剩最后一个出口时需通过此操作删除；确认时可选择一并删除可能包含明文凭据的自动备份。
        </p>
        <el-button id="remove" size="small" type="danger" plain :icon="Delete" :disabled="locked" @click="emit('remove')">
          移除配置并恢复原脚本
        </el-button>
      </div>
    </section>
  </div>
</template>
