<script setup lang="ts">
import { Bell, Connection, DataAnalysis, DocumentChecked, Operation, Setting } from '@element-plus/icons-vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const navigation = [
  { to: '/', label: '质量总览', icon: DataAnalysis },
  { to: '/sources', label: '数据资产', icon: Connection },
  { to: '/rules', label: '规则中心', icon: Operation },
  { to: '/quarantine', label: '隔离复核', icon: DocumentChecked },
  { to: '/settings', label: '系统设置', icon: Setting },
]
</script>

<template>
  <div class="app-shell">
    <aside class="sidebar">
      <div class="brand">
        <div class="brand-mark" aria-hidden="true"><span></span><span></span><span></span></div>
        <div><strong>SignalGuard</strong><small>数据质量治理台</small></div>
      </div>
      <nav aria-label="主导航">
        <RouterLink v-for="item in navigation" :key="item.to" :to="item.to" :class="{ active: route.path === item.to }">
          <el-icon><component :is="item.icon" /></el-icon><span>{{ item.label }}</span>
        </RouterLink>
      </nav>
      <div class="sidebar-status"><span class="status-dot"></span><div><strong>采集服务正常</strong><small>水位线延迟 42 秒</small></div></div>
    </aside>
    <main>
      <header class="topbar"><div><p>确定性质量治理</p><h1>{{ route.meta.title }}</h1></div><div class="top-actions"><el-button circle :icon="Bell" title="通知" /><div class="avatar">质</div><div><strong>质量管理员</strong><small>演示租户</small></div></div></header>
      <RouterView />
    </main>
  </div>
</template>
