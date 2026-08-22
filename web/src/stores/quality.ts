import { defineStore } from 'pinia'
import type { QualityMetric, SensorIssue, TrendPoint } from '../types/quality'

export const useQualityStore = defineStore('quality', {
  state: () => ({
    metrics: [
      { label: '活跃传感器', value: '1,284', detail: '较昨日 +18', tone: 'healthy' },
      { label: '平均质量分', value: '91.6', detail: '规则版本 v24', tone: 'healthy' },
      { label: '隔离观测', value: '37', detail: '待复核 12 条', tone: 'blocked' },
      { label: '门禁放行率', value: '96.8%', detail: '最近 24 小时', tone: 'degraded' },
    ] as QualityMetric[],
    issues: [
      { id: 'q-1201', sensor: 'A区冷却水温度', location: '一号厂房', kind: '分布漂移', score: 54, grade: 'blocked', eventTime: '10:42', impact: '能耗分析' },
      { id: 'q-1198', sensor: 'B线振动幅值', location: '二号车间', kind: '时间倒挂', score: 68, grade: 'degraded', eventTime: '10:37', impact: '设备预警' },
      { id: 'q-1192', sensor: '仓储区湿度', location: '成品仓', kind: '重复观测', score: 77, grade: 'degraded', eventTime: '10:28', impact: '环境报表' },
      { id: 'q-1187', sensor: '蒸汽主管压力', location: '动力站', kind: '越界', score: 43, grade: 'blocked', eventTime: '10:16', impact: '安全联动' },
    ] as SensorIssue[],
    trend: [
      { hour: '06:00', healthy: 88, degraded: 9, blocked: 3 }, { hour: '08:00', healthy: 91, degraded: 7, blocked: 2 },
      { hour: '10:00', healthy: 84, degraded: 11, blocked: 5 }, { hour: '12:00', healthy: 92, degraded: 6, blocked: 2 },
      { hour: '14:00', healthy: 90, degraded: 8, blocked: 2 }, { hour: '16:00', healthy: 94, degraded: 5, blocked: 1 },
    ] as TrendPoint[],
  }),
})
