<template>
  <div id="app">
    <header class="header">
      <div class="header-content">
        <div class="brand-section">
          <button
            v-if="isMobile"
            class="hamburger-btn"
            aria-label="Toggle menu"
            @click="toggleSidebar"
          >
            <span class="hamburger-icon">&#9776;</span>
          </button>
          <span class="brand-name">fost</span>
          <span class="badge">frp + local proxy</span>
        </div>

        <div class="header-controls">
          <span class="connection-pill" :class="connected ? 'online' : 'offline'">
            <span class="status-dot" />
            {{ connected ? '已连接 frps' : '连接中' }}
          </span>
          <el-switch
            v-model="isDark"
            inline-prompt
            :active-icon="Moon"
            :inactive-icon="Sunny"
            class="theme-switch"
          />
        </div>
      </div>
    </header>

    <div class="layout">
      <div
        v-if="isMobile && sidebarOpen"
        class="sidebar-overlay"
        @click="closeSidebar"
      />
      <aside class="sidebar" :class="{ 'mobile-open': isMobile && sidebarOpen }">
        <nav class="sidebar-nav">
          <router-link
            v-for="item in navItems"
            :key="item.to"
            :to="item.to"
            class="sidebar-link"
            :class="{ active: route.path === item.to }"
            @click="closeSidebar"
          >
            {{ item.label }}
          </router-link>
        </nav>
      </aside>

      <main id="content">
        <router-view />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useDark } from '@vueuse/core'
import { Moon, Sunny } from '@element-plus/icons-vue'
import { useDashboard } from './composables/useDashboard'
import { useResponsive } from './composables/useResponsive'

const route = useRoute()
const isDark = useDark()
const { isMobile } = useResponsive()
const { connected } = useDashboard()

const sidebarOpen = ref(false)
const navItems = [
  { to: '/overview', label: '总览' },
  { to: '/proxies', label: '代理映射' },
  { to: '/local-proxy', label: '本地代理' },
  { to: '/rewrites', label: 'IP 改写' },
  { to: '/configuration', label: '运行配置' },
  { to: '/service-logs', label: '服务与日志' },
]

const toggleSidebar = () => {
  sidebarOpen.value = !sidebarOpen.value
}
const closeSidebar = () => {
  sidebarOpen.value = false
}

watch(() => route.path, closeSidebar)
</script>

<style lang="scss">
body {
  margin: 0;
  font-family: ui-sans-serif, -apple-system, system-ui, Segoe UI, Helvetica,
    Arial, sans-serif;
}

*,
:after,
:before {
  box-sizing: border-box;
  -webkit-tap-highlight-color: transparent;
}

html,
body {
  height: 100%;
  overflow: hidden;
}

#app {
  height: 100vh;
  height: 100dvh;
  display: flex;
  flex-direction: column;
  background-color: $color-bg-secondary;
}

.header {
  flex-shrink: 0;
  background: $color-bg-primary;
  border-bottom: 1px solid $color-border-light;
  height: $header-height;
}

.header-content {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 100%;
  padding: 0 $spacing-xl;
}

.brand-section {
  display: flex;
  align-items: center;
  gap: $spacing-md;
}

.brand-name {
  font-weight: $font-weight-semibold;
  font-size: $font-size-xl;
  color: $color-text-primary;
  letter-spacing: -0.5px;
}

.badge {
  font-size: $font-size-xs;
  font-weight: $font-weight-medium;
  color: $color-text-muted;
  background: $color-bg-muted;
  padding: 2px 8px;
  border-radius: 4px;
}

.header-controls {
  display: flex;
  align-items: center;
  gap: $spacing-lg;
}

.connection-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: $font-size-sm;
  font-weight: $font-weight-medium;
  padding: 3px 10px;
  border-radius: 10px;

  &.online {
    background: rgba(103, 194, 58, 0.1);
    color: #67c23a;
  }

  &.offline {
    background: rgba(230, 162, 60, 0.1);
    color: #e6a23c;
  }

  .status-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: currentColor;
  }
}

.theme-switch {
  --el-switch-on-color: #2c2c3a;
  --el-switch-off-color: #f2f2f2;
  --el-switch-border-color: var(--color-border-light);
}

html.dark .theme-switch {
  --el-switch-off-color: #333;
}

.layout {
  flex: 1;
  display: flex;
  overflow: hidden;
}

.sidebar {
  width: $sidebar-width;
  flex-shrink: 0;
  border-right: 1px solid $color-border-light;
  padding: $spacing-lg $spacing-md;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
}

.sidebar-nav {
  @include flex-column;
  gap: 2px;
}

.sidebar-link {
  display: block;
  text-decoration: none;
  font-size: $font-size-lg;
  color: $color-text-secondary;
  padding: 10px $spacing-md;
  border-radius: $radius-sm;
  transition: all $transition-fast;

  &:hover {
    color: $color-text-primary;
    background: $color-bg-hover;
  }

  &.active {
    color: $color-text-primary;
    background: $color-bg-hover;
    font-weight: $font-weight-medium;
  }
}

.hamburger-btn {
  @include flex-center;
  width: 36px;
  height: 36px;
  border: none;
  border-radius: $radius-sm;
  background: transparent;
  cursor: pointer;
  padding: 0;

  &:hover {
    background: $color-bg-hover;
  }
}

.hamburger-icon {
  font-size: 20px;
  line-height: 1;
  color: $color-text-primary;
}

.sidebar-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 99;
}

#content {
  flex: 1;
  min-width: 0;
  overflow: auto;
  background: $color-bg-primary;
}

.page-container {
  padding: $spacing-xl $spacing-xl 40px;
  max-width: 1280px;
}

.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: $spacing-md;
  margin-bottom: $spacing-xl;
}

.page-title {
  font-size: $font-size-xl + 2px;
  font-weight: $font-weight-semibold;
  color: $color-text-primary;
  margin: 0;
}

.page-subtitle {
  font-size: $font-size-md;
  color: $color-text-muted;
  margin: $spacing-sm 0 0;
}

.card-section {
  margin-bottom: $spacing-lg;
}

.section-title {
  font-size: $font-size-lg;
  font-weight: $font-weight-semibold;
  color: $color-text-primary;
  margin: 0 0 $spacing-md;
}

.metric-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: $spacing-md;
  margin-bottom: $spacing-lg;
}

.metric-card {
  border: 1px solid $color-border-light;
  border-radius: $radius-md;
  padding: $spacing-lg;
  background: $color-bg-primary;

  .metric-label {
    font-size: $font-size-sm;
    color: $color-text-muted;
    margin-bottom: $spacing-sm;
  }

  .metric-value {
    font-size: 24px;
    font-weight: $font-weight-semibold;
    color: $color-text-primary;
    line-height: 1.2;
    word-break: break-all;
  }

  .metric-note {
    font-size: $font-size-xs;
    color: $color-text-muted;
    margin-top: $spacing-sm;
  }
}

.kv-table {
  width: 100%;
  border-collapse: collapse;
  font-size: $font-size-md;

  th,
  td {
    text-align: left;
    padding: 10px $spacing-md;
    border-bottom: 1px solid $color-border-lighter;
    vertical-align: top;
  }

  th {
    width: 180px;
    font-weight: $font-weight-medium;
    color: $color-text-muted;
  }

  td {
    color: $color-text-primary;
    word-break: break-all;
  }

  tr:last-child th,
  tr:last-child td {
    border-bottom: none;
  }
}

.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: $font-size-sm;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: $font-size-sm;
  font-weight: $font-weight-medium;
  padding: 3px 10px;
  border-radius: 10px;
  text-transform: capitalize;

  &.running,
  &.online {
    background: rgba(103, 194, 58, 0.1);
    color: #67c23a;
  }

  &.error,
  &.failed {
    background: rgba(245, 108, 108, 0.1);
    color: #f56c6c;
  }

  &.waiting,
  &.connecting {
    background: rgba(230, 162, 60, 0.1);
    color: #e6a23c;
  }

  &.disabled {
    background: $color-bg-muted;
    color: $color-text-light;
  }

  .status-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: currentColor;
  }
}

.info-banner {
  border: 1px solid $color-border-light;
  background: $color-bg-tertiary;
  border-radius: $radius-md;
  padding: $spacing-md $spacing-lg;
  font-size: $font-size-md;
  color: $color-text-secondary;
  line-height: 1.6;
  margin-bottom: $spacing-lg;
}

.error-banner {
  border: 1px solid rgba(245, 108, 108, 0.3);
  background: rgba(245, 108, 108, 0.08);
  color: #f56c6c;
  border-radius: $radius-md;
  padding: $spacing-sm $spacing-md;
  font-size: $font-size-sm;
  margin-bottom: $spacing-md;
}

.empty-state {
  text-align: center;
  color: $color-text-muted;
  padding: 40px 0;
  font-size: $font-size-md;
}

@include mobile {
  .header-content {
    padding: 0 $spacing-lg;
  }

  .sidebar {
    position: fixed;
    top: $header-height;
    left: 0;
    bottom: 0;
    z-index: 100;
    background: $color-bg-primary;
    transform: translateX(-100%);
    transition: transform 0.25s cubic-bezier(0.4, 0, 0.2, 1);
    border-right: 1px solid $color-border-light;

    &.mobile-open {
      transform: translateX(0);
    }
  }

  .page-container {
    padding: $spacing-lg;
  }
}
</style>
