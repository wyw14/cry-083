<script setup lang="ts">
import { ArrowDown, ArrowUp, DataLine } from '@element-plus/icons-vue'
import type { QualityMetric } from '../types/quality'
defineProps<{ metrics: QualityMetric[] }>()
</script>

<template>
  <section class="metric-strip" aria-label="关键指标">
    <article v-for="metric in metrics" :key="metric.label" class="metric-cell">
      <div class="metric-heading"><span>{{ metric.label }}</span><el-icon><DataLine /></el-icon></div>
      <strong>{{ metric.value }}</strong>
      <small :class="metric.tone"><el-icon><ArrowUp v-if="metric.tone === 'healthy'" /><ArrowDown v-else /></el-icon>{{ metric.detail }}</small>
    </article>
  </section>
</template>
