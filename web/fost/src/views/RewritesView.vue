<template>
  <div class="page-container">
    <div class="page-header">
      <div>
        <h1 class="page-title">IP 改写</h1>
        <p class="page-subtitle">启动时通过 -ipRewrites 配置的目标地址改写规则</p>
      </div>
    </div>

    <div v-if="infoError" class="error-banner">{{ infoError }}</div>

    <el-table :data="rules" size="small" border style="width: 100%">
      <el-table-column prop="from" label="源 CIDR / IP" min-width="200">
        <template #default="{ row }"><span class="mono">{{ row.from }}</span></template>
      </el-table-column>
      <el-table-column prop="to" label="目标 IP" min-width="180">
        <template #default="{ row }"><span class="mono">{{ row.to }}</span></template>
      </el-table-column>
      <el-table-column label="目标端口" width="120">
        <template #default="{ row }">
          <span class="mono">{{ row.toPort ?? '保持原端口' }}</span>
        </template>
      </el-table-column>
    </el-table>

    <div v-if="!rules.length" class="empty-state">未配置 IP 改写规则</div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { ElTable, ElTableColumn } from 'element-plus'
import { useDashboard } from '../composables/useDashboard'

const { info, infoError, refreshInfo } = useDashboard()
refreshInfo()

const rules = computed(() => info.value?.ipRewrites ?? [])
</script>
