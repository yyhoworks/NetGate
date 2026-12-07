import { createRouter, createWebHashHistory } from 'vue-router'
import OverviewPage from './pages/OverviewPage.vue'
import ProxyPage from './pages/ProxyPage.vue'
import TunnelPage from './pages/TunnelPage.vue'
import DdnsPage from './pages/DdnsPage.vue'
import CertsPage from './pages/CertsPage.vue'
import SettingsPage from './pages/SettingsPage.vue'

export const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/', name: 'overview', component: OverviewPage, meta: { title: '仪表盘' } },
    { path: '/proxy', name: 'proxy', component: ProxyPage, meta: { title: '反向代理' } },
    { path: '/tunnel', name: 'tunnel', component: TunnelPage, meta: { title: '打洞直通' } },
    { path: '/ddns', name: 'ddns', component: DdnsPage, meta: { title: '动态域名' } },
    { path: '/certs', name: 'certs', component: CertsPage, meta: { title: '证书管理' } },
    { path: '/settings', name: 'settings', component: SettingsPage, meta: { title: '系统设置' } }
  ]
})
