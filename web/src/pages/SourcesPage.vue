<script setup lang="ts">
import { Plus, UploadFilled } from '@element-plus/icons-vue'
const sources = [
  { name: '本地环境采集器', protocol: 'HTTP', sensors: 684, points: 1380, status: '在线', lastSeen: '12 秒前' },
  { name: '产线网关', protocol: 'MQTT Local', sensors: 520, points: 2048, status: '在线', lastSeen: '8 秒前' },
  { name: '实验室批量导入', protocol: 'File', sensors: 80, points: 144, status: '暂停', lastSeen: '昨天 18:20' },
]
</script>
<template><div class="page-content"><div class="section-heading"><div><h2>数据源与传感器</h2><p>维护采集协议、测点 Schema 和单位边界</p></div><div><el-button :icon="UploadFilled">批量接入</el-button><el-button type="primary" :icon="Plus">注册数据源</el-button></div></div><section class="panel table-panel"><el-table :data="sources" stripe><el-table-column prop="name" label="数据源" min-width="200"/><el-table-column prop="protocol" label="协议"/><el-table-column prop="sensors" label="传感器"/><el-table-column prop="points" label="测点"/><el-table-column prop="lastSeen" label="最后接入"/><el-table-column label="状态"><template #default="scope"><el-tag :type="scope.row.status === '在线' ? 'success' : 'warning'">{{ scope.row.status }}</el-tag></template></el-table-column></el-table></section></div></template>
