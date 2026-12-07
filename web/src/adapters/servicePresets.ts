export interface ProxyPreset {
  id: string
  label: string
  defaultName: string
  defaultHost: string
  defaultTarget: string
  mode: 'always' | 'admin' | 'other'
  websocket: boolean
  tlsInsecureSkipVerify: boolean
  summary: string
}

export const SERVICE_PRESETS: readonly ProxyPreset[] = [
  {
    id: 'emby',
    label: 'Emby',
    defaultName: 'Emby',
    defaultHost: 'emby.example.com',
    defaultTarget: 'http://192.168.1.10:8096',
    mode: 'always',
    websocket: true,
    tlsInsecureSkipVerify: false,
    summary: '开启 WebSocket、流媒体零缓冲与真实客户端 IP 透传'
  },
  {
    id: 'pve',
    label: 'PVE 宿主机',
    defaultName: 'PVE 宿主机',
    defaultHost: 'pve.example.com',
    defaultTarget: 'https://192.168.1.20:8006',
    mode: 'admin',
    websocket: true,
    tlsInsecureSkipVerify: true,
    summary: '跳过自签 TLS 校验 + noVNC WebSocket 升级，默认仅临时放行'
  },
  {
    id: 'nas',
    label: '群晖 NAS',
    defaultName: '群晖 NAS',
    defaultHost: 'nas.example.com',
    defaultTarget: 'https://192.168.1.10:5001',
    mode: 'admin',
    websocket: true,
    tlsInsecureSkipVerify: true,
    summary: '跳过自签 TLS 校验 + 大文件上传兼容，默认仅临时放行'
  },
  {
    id: 'ikuai',
    label: '爱快路由',
    defaultName: '爱快路由',
    defaultHost: 'ikuai.example.com',
    defaultTarget: 'http://192.168.1.1:80',
    mode: 'admin',
    websocket: false,
    tlsInsecureSkipVerify: false,
    summary: '补全 Host/Origin 管理头，默认仅临时放行 30 分钟'
  },
  {
    id: 'qb',
    label: 'qBittorrent',
    defaultName: 'qBittorrent',
    defaultHost: 'qb.example.com',
    defaultTarget: 'http://192.168.1.10:8085',
    mode: 'admin',
    websocket: false,
    tlsInsecureSkipVerify: false,
    summary: '改写 Host/Referer 防止 WebUI CSRF 拒绝'
  },
  {
    id: 'custom',
    label: '自定义',
    defaultName: '',
    defaultHost: '',
    defaultTarget: 'http://192.168.1.10:',
    mode: 'always',
    websocket: false,
    tlsInsecureSkipVerify: false,
    summary: '标准 HTTPS 反向代理模板'
  }
]

export function resolveServicePreset(id: string): ProxyPreset {
  return SERVICE_PRESETS.find((item) => item.id === id) ?? SERVICE_PRESETS[SERVICE_PRESETS.length - 1]
}
