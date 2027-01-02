import { createRouter, createWebHashHistory } from 'vue-router'
import Overview from '../views/Overview.vue'
import ProxyListView from '../views/ProxyListView.vue'
import LocalProxyView from '../views/LocalProxyView.vue'
import RewritesView from '../views/RewritesView.vue'
import ConfigurationView from '../views/ConfigurationView.vue'
import ServiceLogsView from '../views/ServiceLogsView.vue'

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/', redirect: '/overview' },
    { path: '/overview', name: 'Overview', component: Overview },
    { path: '/proxies', name: 'Proxies', component: ProxyListView },
    { path: '/local-proxy', name: 'LocalProxy', component: LocalProxyView },
    { path: '/rewrites', name: 'Rewrites', component: RewritesView },
    { path: '/configuration', name: 'Configuration', component: ConfigurationView },
    { path: '/service-logs', name: 'ServiceLogs', component: ServiceLogsView },
  ],
})

export default router
