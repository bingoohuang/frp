import { http } from './http'

export interface FostServerInfo {
  host: string
  port: string
}

export interface FostLocalProxy {
  enabled: boolean
  type: string
  listenAddr: string
  username: string
  hasAuth: boolean
}

export interface FostProxySpec {
  name: string
  type: string
  localPort: number
  remotePort: number
  requestedRandom: boolean
}

export interface FostIPRewrite {
  from: string
  to: string
  toPort?: number
}

export interface FostAdminInfo {
  addr: string
  port: number
  user: string
  hasAuth: boolean
}

export interface FostInfo {
  version: string
  frpVersion: string
  goVersion: string
  os: string
  arch: string
  hostname: string
  startedAt: string
  uptimeSeconds: number
  serviceMode: string
  server: FostServerInfo
  localProxy: FostLocalProxy
  proxies: FostProxySpec[]
  ipRewrites: FostIPRewrite[]
  admin: FostAdminInfo
}

export interface FostProxyStatus {
  name: string
  type: string
  status: string
  err: string
  localAddr: string
  remoteAddr: string
  plugin: string
  requestedRandom: boolean
}

export interface FostProcessInfo {
  cpuPercent: number
  memUsed: number
  memTotal: number
  goroutines: number
  pid: number
}

export interface FostSummary {
  total: number
  running: number
  waiting: number
  error: number
  randomTotal: number
  randomResolved: number
}

export interface FostLocalConnection {
  id: number
  clientAddr: string
  destAddr: string
  rewritten?: string
  username?: string
  startedAt: string
  durationSeconds: number
  bytesIn: number
  bytesOut: number
}

export interface FostStatus {
  connected: boolean
  startedAt: string
  uptimeSeconds: number
  process: FostProcessInfo
  localProxy: FostLocalProxy
  localConnections: FostLocalConnection[]
  summary: FostSummary
  proxies: FostProxyStatus[]
}

export interface FostLogs {
  lines: string[]
}

export const getInfo = () => http.get<FostInfo>('/api/fost/info')

export const getStatus = () => http.get<FostStatus>('/api/fost/status')

export const getLogs = (tail = 200, keyword = '') => {
  const params = new URLSearchParams({ tail: String(tail) })
  if (keyword) {
    params.set('keyword', keyword)
  }
  return http.get<FostLogs>(`/api/fost/logs?${params.toString()}`)
}

export const getFrpcStatus = () =>
  http.get<{ proxies: Array<Record<string, unknown>> }>('/api/status')
