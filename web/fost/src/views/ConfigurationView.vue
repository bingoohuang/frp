<template>
  <div class="page-container">
    <div class="page-header">
      <div>
        <h1 class="page-title">运行配置</h1>
        <p class="page-subtitle">本次启动的只读配置快照</p>
      </div>
      <el-button size="small" @click="refreshInfo">刷新</el-button>
    </div>

    <div v-if="infoError" class="error-banner">{{ infoError }}</div>

    <div class="info-banner">
      fost 启动时将命令行参数转换为临时 TOML 配置并交给 frpc 加载，随后删除该文件。
      因此此页面仅用于查看，不提供在线编辑或热重载；修改配置请调整启动参数并重启进程。
    </div>

    <el-card shadow="never" class="card-section">
      <h2 class="section-title">基础配置</h2>
      <table class="kv-table">
        <tbody>
          <tr>
            <th>frps 地址</th>
            <td class="mono">{{ serverAddress }}</td>
          </tr>
          <tr>
            <th>Web UI 绑定</th>
            <td class="mono">{{ info?.admin.addr || '-' }}:{{ info?.admin.port || '-' }}</td>
          </tr>
          <tr>
            <th>Web UI 用户</th>
            <td class="mono">{{ info?.admin.user || '-' }}</td>
          </tr>
          <tr>
            <th>Web UI 密码</th>
            <td>{{ info?.admin.hasAuth ? '已启用（密码已隐藏）' : '未设置' }}</td>
          </tr>
          <tr>
            <th>服务模式</th>
            <td>{{ info?.serviceMode === 'service' ? '系统服务' : '前台运行' }}</td>
          </tr>
          <tr>
            <th>启动时间</th>
            <td class="mono">{{ formatTime(info?.startedAt || '') }}</td>
          </tr>
        </tbody>
      </table>
    </el-card>

    <el-card shadow="never">
      <h2 class="section-title">代理映射定义</h2>
      <el-table :data="info?.proxies ?? []" size="small" border style="width: 100%">
        <el-table-column prop="name" label="名称" min-width="160" />
        <el-table-column prop="type" label="类型" width="90" />
        <el-table-column label="本地端口" width="120">
          <template #default="{ row }"><span class="mono">{{ row.localPort || '-' }}</span></template>
        </el-table-column>
        <el-table-column label="远端端口" min-width="140">
          <template #default="{ row }">
            <span class="mono">{{ row.requestedRandom ? '随机分配' : row.remotePort }}</span>
          </template>
        </el-table-column>
      </el-table>
      <div v-if="!(info?.proxies?.length)" class="empty-state">未配置代理映射</div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { ElButton, ElCard, ElTable, ElTableColumn } from 'element-plus'
import { useDashboard } from '../composables/useDashboard'
import { formatTime } from '../utils/format'

const { info, infoError, refreshInfo } = useDashboard()

const serverAddress = computed(() => {
  const s = info.value?.server
  return s?.host ? `${s.host}:${s.port}` : '-'
})
</script>
