<script setup lang="ts">
import { Plus, VideoPlay } from '@element-plus/icons-vue'
import type { RuleVersion } from '../types/quality'
const rules: RuleVersion[] = [
  { id: 'r1', name: '冷却水温度边界', kind: '越界', version: 8, scope: 'A区 · 温度', status: 'published', replayDigest: 'a921…e18f', updatedAt: '今天 09:12' },
  { id: 'r2', name: '振动基线漂移', kind: '分布漂移', version: 4, scope: 'B线 · 振动', status: 'validated', replayDigest: '17a8…2b0c', updatedAt: '昨天 17:30' },
  { id: 'r3', name: '采集心跳缺失', kind: '缺失率', version: 12, scope: '全部采集器', status: 'draft', updatedAt: '昨天 14:22' },
]
const statusLabel = { draft: '草稿', validated: '已回放', published: '已发布', retired: '已退役' }
</script>
<template><div class="page-content"><div class="section-heading"><div><h2>质量规则版本</h2><p>发布前必须通过固定样例回放</p></div><el-button type="primary" :icon="Plus">新建规则</el-button></div><section class="panel table-panel"><el-table :data="rules" stripe><el-table-column prop="name" label="规则" min-width="190"/><el-table-column prop="kind" label="检测器"/><el-table-column label="版本" width="80"><template #default="scope">v{{ scope.row.version }}</template></el-table-column><el-table-column prop="scope" label="适用范围" min-width="160"/><el-table-column prop="replayDigest" label="回放摘要"/><el-table-column label="状态"><template #default="scope"><el-tag :type="scope.row.status === 'published' ? 'success' : scope.row.status === 'draft' ? 'info' : 'warning'">{{ statusLabel[scope.row.status as keyof typeof statusLabel] }}</el-tag></template></el-table-column><el-table-column label="" width="80"><template #default><el-button circle :icon="VideoPlay" title="规则回放"/></template></el-table-column></el-table></section></div></template>
