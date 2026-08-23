<script setup lang="ts">
import type { SensorIssue } from '../types/quality'

defineProps<{ issue?: SensorIssue }>()
defineEmits<{ close: [] }>()
</script>

<template>
  <aside v-if="issue" class="evidence-sheet" aria-label="异常详情">
    <button class="sheet-close" title="关闭" aria-label="关闭异常详情" @click="$emit('close')">×</button>
    <p class="sheet-kicker">{{ issue.id }} · {{ issue.eventTime }}</p>
    <h2>{{ issue.sensor }}</h2>
    <dl>
      <div><dt>检测类型</dt><dd>{{ issue.kind }}</dd></div>
      <div><dt>质量分</dt><dd>{{ issue.score }}</dd></div>
      <div><dt>影响下游</dt><dd>{{ issue.impact }}</dd></div>
    </dl>
    <div class="drawer-note">
      <h3>可解释证据</h3>
      <p>当前窗口的观测分布偏离已发布规则基线，相关原始观测已保留，并等待人工确认业务事件或采集故障。</p>
    </div>
  </aside>
  <button v-if="issue" class="sheet-scrim" aria-label="关闭异常详情" @click="$emit('close')"></button>
</template>
