<script setup lang="ts">
import type { TrendPoint } from '../types/quality'
defineProps<{ points: TrendPoint[] }>()
</script>

<template>
  <div class="trend-chart" aria-label="24 小时质量趋势">
    <div v-for="point in points" :key="point.hour" class="trend-column">
      <div class="bar-stack" :title="`${point.hour}: 健康 ${point.healthy}%，降级 ${point.degraded}%，阻断 ${point.blocked}%`">
        <span class="bar blocked" :style="{ height: `${point.blocked}%` }"></span>
        <span class="bar degraded" :style="{ height: `${point.degraded}%` }"></span>
        <span class="bar healthy" :style="{ height: `${point.healthy}%` }"></span>
      </div><small>{{ point.hour }}</small>
    </div>
  </div>
</template>
