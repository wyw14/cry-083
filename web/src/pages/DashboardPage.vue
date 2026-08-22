<script setup lang="ts">
import { computed, ref } from 'vue'
import AnomalyMix from '../components/AnomalyMix.vue'
import EvidenceDrawer from '../components/EvidenceDrawer.vue'
import MetricStrip from '../components/MetricStrip.vue'
import QualityTrend from '../components/QualityTrend.vue'
import WindowSelector from '../components/WindowSelector.vue'
import IssueTable from '../features/issues/IssueTable.vue'
import { useQualityStore } from '../stores/quality'
import type { SensorIssue } from '../types/quality'

const quality = useQualityStore()
const activeWindow = ref('24h')
const inspectedIssue = ref<SensorIssue>()
const detectorMix = computed(() => [
  { label: '越界', count: 24, tone: 'range' },
  { label: '漂移', count: 17, tone: 'drift' },
  { label: '乱序', count: 13, tone: 'order' },
  { label: '重复', count: 9, tone: 'duplicate' },
])
</script>

<template>
  <div class="page-content">
    <header class="page-tools">
      <div class="watermark">
        <span aria-hidden="true"></span>
        <p>
          <strong>事件时间窗口已闭合至 10:45</strong>
          <small>允许迟到 60 秒 · 规则集 v24</small>
        </p>
      </div>
      <WindowSelector v-model="activeWindow" />
    </header>

    <MetricStrip :metrics="quality.metrics" />

    <section class="dashboard-grid" aria-label="质量窗口概览">
      <article class="panel wide">
        <div class="panel-header">
          <div><h2>质量趋势</h2><p>按事件时间聚合的传感器状态分布</p></div>
          <div class="legend"><span class="healthy">健康</span><span class="degraded">降级</span><span class="blocked">阻断</span></div>
        </div>
        <QualityTrend :points="quality.trend" />
      </article>
      <AnomalyMix :items="detectorMix" />
    </section>

    <section class="panel table-panel" aria-labelledby="priority-issues">
      <div class="panel-header">
        <div><h2 id="priority-issues">重点异常</h2><p>按影响范围和严重度排序</p></div>
        <button class="quiet-command">筛选</button>
      </div>
      <IssueTable :issues="quality.issues" @inspect="inspectedIssue = $event" />
    </section>

    <EvidenceDrawer :issue="inspectedIssue" @close="inspectedIssue = undefined" />
  </div>
</template>
