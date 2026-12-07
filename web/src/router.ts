import { createRouter, createWebHashHistory } from 'vue-router'
import OverviewPage from './pages/OverviewPage.vue'
import ProxyPage from './pages/ProxyPage.vue'
import SettingsPage from './pages/SettingsPage.vue'
import PlaceholderPage from './pages/PlaceholderPage.vue'

export const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/', name: 'overview', component: OverviewPage, meta: { title: '仪表盘' } },
    { path: '/proxy', name: 'proxy', component: ProxyPage, meta: { title: '反向代理' } },
    {
      path: '/tunnel',
      name: 'tunnel',
      component: PlaceholderPage,
      props: { title: '打洞直通', subtitle: 'Phase 1 接入 Natter 保活与爱快内核 DNAT 实时同步' },
      meta: { title: '打洞直通' }
    },
    {
      path: '/ddns',
      name: 'ddns',
      component: PlaceholderPage,
      props: { title: '动态域名', subtitle: 'Phase 1 接入 ddns-go IPv6 AAAA 与 Cloudflare A/TXT 对账' },
      meta: { title: '动态域名' }
    },
    {
      path: '/certs',
      name: 'certs',
      component: PlaceholderPage,
      props: { title: '证书管理', subtitle: 'Phase 1 接入 Caddy ACME DNS-01 状态与分裂续期操作' },
      meta: { title: '证书管理' }
    },
    { path: '/settings', name: 'settings', component: SettingsPage, meta: { title: '系统设置' } }
  ]
})
