<script setup lang="ts">
defineProps<{ modelValue: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const choices = [
  { value: '6h', label: '6 小时' },
  { value: '24h', label: '24 小时' },
  { value: '7d', label: '7 天' },
]
</script>

<template>
  <div class="window-switch" aria-label="观察窗口">
    <button
      v-for="choice in choices"
      :key="choice.value"
      :class="{ selected: modelValue === choice.value }"
      @click="emit('update:modelValue', choice.value)"
    >{{ choice.label }}</button>
    <button title="刷新质量窗口" aria-label="刷新质量窗口">↻</button>
  </div>
</template>
