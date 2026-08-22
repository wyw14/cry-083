<script setup lang="ts">
import { Check, Close, RefreshRight } from '@element-plus/icons-vue'
const items = [
  { id: 'q-1201', sensor: 'A区冷却水温度', reason: '分布漂移', version: 1, status: '待复核', suggestion: '核对校准记录后使用相邻冗余测点', age: '18 分钟' },
  { id: 'q-1187', sensor: '蒸汽主管压力', reason: '越界', version: 1, status: '复核中', suggestion: '确认安全事件，保留原值不自动修复', age: '44 分钟' },
]
</script>
<template><div class="page-content"><div class="section-heading"><div><h2>隔离区</h2><p>原始观测只标记或隔离，复核通过后以新版本重处理</p></div><el-tag type="warning">12 条待处理</el-tag></div><section class="review-list"><article v-for="item in items" :key="item.id" class="review-row"><div class="review-status"></div><div class="review-main"><div><strong>{{ item.sensor }}</strong><el-tag size="small" type="danger">{{ item.reason }}</el-tag></div><p>{{ item.suggestion }}</p><small>{{ item.id }} · 结果版本 v{{ item.version }} · {{ item.age }}</small></div><div class="review-actions"><el-button circle :icon="Close" title="驳回"/><el-button circle :icon="Check" title="批准复核"/><el-button type="primary" :icon="RefreshRight">安全重处理</el-button></div></article></section></div></template>
