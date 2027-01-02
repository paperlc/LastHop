<script setup lang="ts">
import { Connection, Delete, Key, Plus } from '@element-plus/icons-vue'
import type { Exit } from '../exit'

defineProps<{
  rows: Exit[]
  current: number
  isCreating: boolean
  on: boolean
  dirty: boolean
  locked: boolean
}>()

const emit = defineEmits<{
  select: [index: number]
  remove: [index: number]
  add: []
}>()
</script>

<template>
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
        @click="emit('add')"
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
        @click="emit('select', index)"
      >
        <div class="exit-card-top">
          <span class="radio-dot" :class="{ on: current === index }"></span>
          <div class="exit-label">
            <span class="exit-host" :class="{ mono: !row.name }">{{ row.name || `${row.host}:${row.port}` }}</span>
            <span v-if="row.name" class="exit-address mono">{{ row.host }}:{{ row.port }}</span>
          </div>
          <button
            v-if="rows.length >= 2"
            type="button"
            class="row-del"
            :disabled="locked"
            title="删除此出口"
            :aria-label="`删除出口 ${row.name || row.host}`"
            @click.stop="emit('remove', index)"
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
          <span v-if="index === 0 && on && current === 0 && !dirty" class="meta-chip live">使用中</span>
          <span v-else-if="current === index && dirty" class="meta-chip pending">待保存</span>
          <span v-else-if="index === 0" class="meta-chip">默认</span>
        </div>
      </div>
    </div>

    <div class="list-foot-hint">点击列表项切换并编辑；删除当前出口会关闭链式代理。</div>
  </section>
</template>
