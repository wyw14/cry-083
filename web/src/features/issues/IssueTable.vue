<script setup lang="ts">
import type { SensorIssue } from '../../types/quality'
import { useGrade } from '../../composables/useGrade'
defineProps<{ issues: SensorIssue[] }>()
const emit = defineEmits<{ inspect: [issue: SensorIssue] }>()
const { label, tag } = useGrade()
</script>

<template>
  <div class="issue-grid" role="table" aria-label="重点异常">
    <div class="issue-grid-head" role="row"><span>传感器</span><span>异常类型</span><span>质量分</span><span>状态</span><span>影响下游</span><span>事件时间</span><span></span></div>
    <button v-for="issue in issues" :key="issue.id" class="issue-grid-row" role="row" @click="emit('inspect', issue)">
      <span><strong>{{ issue.sensor }}</strong><small>{{ issue.location }}</small></span><span>{{ issue.kind }}</span><span class="score-value">{{ issue.score }}</span><span><i :class="['grade-pill', issue.grade]">{{ label(issue.grade) }}</i></span><span>{{ issue.impact }}</span><span>{{ issue.eventTime }}</span><span aria-hidden="true">→</span>
    </button>
  </div>
</template>
