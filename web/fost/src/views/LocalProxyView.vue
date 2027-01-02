<template>
  <div class="page-container">
    <div class="page-header">
      <div>
        <h1 class="page-title">本地代理</h1>
        <p class="page-subtitle">本地 SOCKS5 监听信息与当前活跃连接，账号密码不会在页面回显</p>
      </div>
      <el-button size="small" @click="refreshStatus">刷新</el-button>
    </div>

    <div v-if="infoError || statusError" class="error-banner">{{ infoError || statusError }}</div>

    <div class="info-banner">
      <template v-if="localProxy.enabled">
        {{ localProxy.type }} 已监听 <span class="mono">{{ localProxy.listenAddr || '-' }}</span>，
        流量经 frp TCP 映射转发至 frps。{{ localProxy.hasAuth ? '已启用身份认证。' : '未启用身份认证（仅供本机使用）。' }}
      </template>
      <template v-else>未配置本地 SOCKS5（<span class="mono">-L</span> 参数为空）。</template>
    </div>

    <el-card shadow="never" class="card-section">
      <h2 class="section-title">监听详情</h2>
      <table class="kv-table">
        <tbody>
          <tr>
            <th>状态</th>
            <td>
              <span class="status-pill" :class="localProxy.enabled ? 'running' : 'disabled'">
                <span class="status-dot" />
                {{ localProxy.enabled ? '已启用' : '未启用' }}
              </span>
            </td>
          </tr>
          <tr>
            <th>协议</th>
            <td class="mono">{{ localProxy.type || '-' }}</td>
          </tr>
          <tr>
            <th>监听地址</th>
            <td class="mono">{{ localProxy.listenAddr || '-' }}</td>
          </tr>
          <tr>
            <th>用户名</th>
            <td class="mono">{{ localProxy.username || '-' }}</td>
          </tr>
          <tr>
            <th>身份认证</th>
            <td>{{ localProxy.hasAuth ? '已开启（密码已隐藏）' : '未开启' }}</td>
          </tr>
        </tbody>
      </table>
    </el-card>

    <el-card shadow="never" class="card-section">
      <div class="section-header">
        <h2 class="section-title">活跃连接</h2>
        <span class="conn-count">当前 {{ connections.length }} 条</span>
      </div>
      <el-table :data="connections" size="small" border style="width: 100%">
        <el-table-column label="客户端地址" min-width="160">
          <template #default="{ row }">
            <span class="mono">{{ row.clientAddr }}</span>
          </template>
        </el-table-column>
        <el-table-column label="目标地址" min-width="170">
          <template #default="{ row }">
            <span class="mono">{{ row.destAddr || '等待请求' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="改写后地址" min-width="170">
          <template #default="{ row }">
            <span class="mono">{{ row.rewritten || '-' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="用户名" width="110">
          <template #default="{ row }">
            <span class="mono">{{ row.username || '-' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="开始时间" width="170">
          <template #default="{ row }">
            <span class="mono">{{ formatTime(row.startedAt) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="持续时间" width="100">
          <template #default="{ row }">
            <span class="mono">{{ formatDuration(row.durationSeconds) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="客户端 → 代理" width="120">
          <template #default="{ row }">
            <span class="mono">{{ formatBytes(row.bytesIn) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="代理 → 客户端" width="120">
          <template #default="{ row }">
            <span class="mono">{{ formatBytes(row.bytesOut) }}</span>
          </template>
        </el-table-column>
      </el-table>
      <div v-if="!connections.length" class="empty-state">
        {{ localProxy.enabled ? '当前没有活跃的本地代理连接' : '本地代理未启用' }}
      </div>
    </el-card>

    <el-card v-if="localProxy.enabled" shadow="never">
      <h2 class="section-title">使用示例</h2>
      <pre class="mono usage">{{ usageExample }}</pre>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { ElButton, ElCard, ElTable, ElTableColumn } from 'element-plus'
import { useDashboard } from '../composables/useDashboard'
import { formatBytes, formatDuration, formatTime } from '../utils/format'
import type { FostLocalConnection } from '../api/fost'

const { info, status, infoError, statusError, refreshInfo, refreshStatus } = useDashboard()
refreshInfo()

const connections = computed<FostLocalConnection[]>(() => status.value?.localConnections ?? [])

const localProxy = computed(() => status.value?.localProxy ?? info.value?.localProxy ?? {
  enabled: false,
  type: '',
  listenAddr: '',
  username: '',
  hasAuth: false,
})

const usageExample = computed(() => {
  const addr = localProxy.value.listenAddr
  const host = addr.startsWith(':') ? `127.0.0.1${addr}` : addr
  const auth = localProxy.value.hasAuth ? `${localProxy.value.username || 'user'}:<password>@` : ''
  return `curl --socks5 ${auth}${host} https://example.com`
})
</script>

<style scoped lang="scss">
.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: $spacing-md;

  .section-title {
    margin: 0;
  }
}

.conn-count {
  font-size: $font-size-sm;
  color: $color-text-muted;
}

.usage {
  margin: 0;
  padding: $spacing-md;
  border-radius: $radius-sm;
  background: $color-bg-tertiary;
  color: $color-text-primary;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
