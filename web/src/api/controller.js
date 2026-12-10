import service from '@/utils/request'

export const getControllerOverview = () => {
  return service({
    url: '/controller/overview',
    method: 'get',
    donNotShowLoading: true
  })
}

export const getMonitorSnapshot = () => {
  return service({
    url: '/monitor/snapshot',
    method: 'get',
    donNotShowLoading: true
  })
}

export const getMonitorHistory = (window = '15m') => {
  return service({
    url: '/monitor/history',
    method: 'get',
    params: { window },
    donNotShowLoading: true
  })
}

export const buildMonitorWSUrl = () => {
  const base = (import.meta.env.VITE_BASE_API || '/api').replace(/\/$/, '')
  const url = new URL(`${base}/monitor/ws`, window.location.origin)
  url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:'
  return url.toString()
}

export const buildMonitorWSProtocols = (token) => {
  return token ? ['bearer', token] : []
}
