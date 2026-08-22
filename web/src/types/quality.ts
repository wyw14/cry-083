export type Grade = 'healthy' | 'degraded' | 'blocked'

export interface QualityMetric {
  label: string
  value: string
  detail: string
  tone: Grade
}

export interface SensorIssue {
  id: string
  sensor: string
  location: string
  kind: string
  score: number
  grade: Grade
  eventTime: string
  impact: string
}

export interface TrendPoint {
  hour: string
  healthy: number
  degraded: number
  blocked: number
}

export interface RuleVersion {
  id: string
  name: string
  kind: string
  version: number
  scope: string
  status: 'draft' | 'validated' | 'published' | 'retired'
  replayDigest?: string
  updatedAt: string
}
