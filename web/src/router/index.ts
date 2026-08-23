import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'

const operatorRoutes: RouteRecordRaw[] = [
  { path: '/', name: 'quality-window', component: () => import('../pages/DashboardPage.vue'), meta: { title: '质量总览' } },
  { path: '/sources', name: 'sensor-catalog', component: () => import('../pages/SourcesPage.vue'), meta: { title: '数据资产' } },
  { path: '/rules', name: 'rule-versions', component: () => import('../pages/RulesPage.vue'), meta: { title: '规则中心' } },
  { path: '/quarantine', name: 'evidence-review', component: () => import('../pages/QuarantinePage.vue'), meta: { title: '隔离复核' } },
  { path: '/settings', name: 'tenant-settings', component: () => import('../pages/SettingsPage.vue'), meta: { title: '系统设置' } },
]

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: operatorRoutes,
  scrollBehavior: () => ({ top: 0 }),
})

router.afterEach((route) => {
  const page = typeof route.meta.title === 'string' ? route.meta.title : '质量治理'
  document.title = `${page} | SignalGuard`
})

export default router
