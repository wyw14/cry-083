<script setup lang="ts">
import { ref } from 'vue'
const timezone = ref('Asia/Shanghai'); const degrade = ref(true); const retention = ref(180)
</script>
<template><div class="page-content narrow"><div class="section-heading"><div><h2>治理参数</h2><p>租户级展示时区和质量降级策略</p></div></div><section class="settings-band"><el-form label-position="top"><el-form-item label="界面时区"><el-select v-model="timezone"><el-option label="Asia/Shanghai (UTC+8)" value="Asia/Shanghai"/><el-option label="UTC" value="UTC"/></el-select></el-form-item><el-form-item label="低置信数据自动降级"><el-switch v-model="degrade"/></el-form-item><el-form-item label="原始观测保留天数"><el-input-number v-model="retention" :min="30" :max="730"/></el-form-item><el-button type="primary">保存设置</el-button></el-form></section></div></template>
