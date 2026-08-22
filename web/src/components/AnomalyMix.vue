<script setup lang="ts">
import { computed } from 'vue'

interface DetectorCount {
  label: string
  count: number
  tone: string
}

const props = defineProps<{ items: DetectorCount[] }>()
const total = computed(() => props.items.reduce((sum, item) => sum + item.count, 0))
const distribution = computed(() => props.items.map((item) => ({
  ...item,
  share: total.value === 0 ? 0 : Math.round((item.count / total.value) * 100),
})))
</script>

<template>
  <article class="panel detector-summary">
    <header><h2>异常构成</h2><p>当前闭合窗口共 {{ total }} 个问题事件</p></header>
    <div class="detector-meter" aria-label="检测类型占比">
      <span v-for="item in distribution" :key="item.label" :class="item.tone" :style="{ flexBasis: `${item.share}%` }"></span>
    </div>
    <ol class="detector-ranking">
      <li v-for="item in distribution" :key="item.tone">
        <i :class="item.tone"></i>
        <span>{{ item.label }}</span>
        <strong>{{ item.count }}</strong>
        <small>{{ item.share }}%</small>
      </li>
    </ol>
  </article>
</template>
