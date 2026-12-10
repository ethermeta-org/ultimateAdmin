<template>
  <div class="uc-page">
    <IxContentHeader
      header-title="实时监控 Monitor"
      header-subtitle="1Hz 遥测流与 EtherCAT / PLC / OS 资源曲线"
    >
      <div class="flex flex-wrap items-center gap-2">
        <IxButton
          v-for="win in WINDOW_OPTIONS"
          :key="win"
          :variant="windowParam === win ? 'primary' : 'secondary'"
          @click="selectWindow(win)"
        >
          {{ win }}
        </IxButton>
        <IxButton
          :variant="paused ? 'primary' : 'secondary'"
          :icon="paused ? 'play' : 'pause'"
          @click="togglePause"
        >
          {{ paused ? '恢复推流' : '暂停刷新' }}
        </IxButton>
      </div>
    </IxContentHeader>

    <div class="uc-surface flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-2">
        <IxPill :variant="wsBadgeVariant">{{ wsStateText }}</IxPill>
        <IxPill :variant="runtimeBadgeVariant">
          {{ latestRuntime.agentAvailable ? 'L2 控制器在线' : latestRuntime.simulated ? 'L2 模拟/无运行时' : 'L2 离线' }}
        </IxPill>
        <span
          v-if="latestSample.timestampMs"
          class="text-xs text-[var(--si-sys-color-text-secondary)]"
        >
          最新采样: {{ formatClockTime(latestSample.timestampMs) }}
        </span>
      </div>
      <div class="text-xs text-[var(--si-sys-color-text-secondary)]">
        Mgmt Streams: {{ latestRuntime.agentStats?.mgmtStreamActive ?? 0 }} ·
        SDO In-Flight: {{ latestRuntime.agentStats?.mailboxSdoInFlight ?? 0 }} ·
        SDO Waiters: {{ latestRuntime.agentStats?.mailboxSdoWaiters ?? 0 }}
      </div>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
      <IxKpi
        label="宿主机 CPU"
        :value="Number(latestOS.cpuTotalPct || 0).toFixed(1)"
        unit="%"
        :state="Number(latestOS.cpuTotalPct || 0) >= 90 ? 'danger' : 'neutral'"
      />
      <IxKpi
        label="内存占用"
        :value="Number(latestOS.memUsedPct || 0).toFixed(1)"
        unit="%"
        :state="Number(latestOS.memUsedPct || 0) >= 90 ? 'warning' : 'neutral'"
      />
      <IxKpi
        label="EtherCAT 主站"
        :value="latestEcat.alState || 'OFFLINE'"
        :state="ecatKpiState"
      />
      <IxKpi
        label="PLC 运行态"
        :value="latestPlc.state || 'OFFLINE'"
        :state="plcKpiState"
      />
    </div>

    <!-- L1: OS / Board Metrics -->
    <div class="uc-surface flex flex-col gap-4">
      <div class="font-semibold text-sm">L1 — 宿主机 / 控制器板卡资源</div>

      <div class="grid grid-cols-1 lg:grid-cols-3 gap-4">
        <div>
          <div class="text-xs font-medium text-[var(--si-sys-color-text-secondary)] mb-2">
            CPU 利用率 ({{ (latestOS.cpuTotalPct || 0).toFixed(1) }}%) · Load: {{ (latestOS.load1 || 0).toFixed(2) }} / {{ (latestOS.load5 || 0).toFixed(2) }}
          </div>
          <div ref="cpuChartEl" class="w-full h-[220px]" />
          <div v-if="latestOS.cpuPerCore?.length" class="flex flex-wrap gap-1 mt-2">
            <IxPill
              v-for="(pct, idx) in latestOS.cpuPerCore"
              :key="idx"
              variant="neutral"
              outline
            >
              C{{ idx }}: {{ Number(pct || 0).toFixed(0) }}%
            </IxPill>
          </div>
        </div>

        <div>
          <div class="text-xs font-medium text-[var(--si-sys-color-text-secondary)] mb-2">
            内存 &amp; Swap ({{ (latestOS.memUsedPct || 0).toFixed(1) }}% · {{ formatBytes(latestOS.memUsedBytes) }} / {{ formatBytes(latestOS.memTotalBytes) }})
          </div>
          <div ref="memChartEl" class="w-full h-[220px]" />
        </div>

        <div>
          <div class="text-xs font-medium text-[var(--si-sys-color-text-secondary)] mb-2">
            网卡实时速率 (KB/s)
          </div>
          <div ref="netChartEl" class="w-full h-[220px]" />
        </div>
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <div>
          <div class="text-xs font-semibold text-[var(--si-sys-color-text-secondary)] mb-2">
            磁盘分区
          </div>
          <IxDataTable
            :columns="diskColumns"
            :rows="latestOS.disks || []"
            row-key="mountPoint"
            empty-text="暂无磁盘信息"
          >
            <template #cell-usage="{ row }">
              {{ formatBytes(row.usedBytes) }} / {{ formatBytes(row.totalBytes) }}
            </template>
            <template #cell-usedPercent="{ row }">
              <div class="flex items-center gap-2 min-w-[110px]">
                <div class="flex-1 h-2 rounded overflow-hidden bg-[var(--si-sys-color-background-2)]">
                  <div
                    class="h-full bg-[var(--si-sys-color-background-accent)]"
                    :style="{ width: `${Math.min(100, Math.max(0, Number(row.usedPercent || 0))).toFixed(1)}%` }"
                  />
                </div>
                <span class="text-xs tabular-nums">{{ Number(row.usedPercent || 0).toFixed(1) }}%</span>
              </div>
            </template>
          </IxDataTable>
        </div>

        <div>
          <div class="text-xs font-semibold text-[var(--si-sys-color-text-secondary)] mb-2">
            网卡接口统计 &amp; 温度传感器
          </div>
          <IxDataTable
            :columns="netColumns"
            :rows="latestOS.net || []"
            row-key="name"
            empty-text="暂无网卡接口"
          >
            <template #cell-rate="{ row }">
              {{ (Number(row.rxBytesPerSec || 0) / BYTES_PER_KB).toFixed(1) }} /
              {{ (Number(row.txBytesPerSec || 0) / BYTES_PER_KB).toFixed(1) }}
            </template>
            <template #cell-err="{ row }">
              {{ row.errIn ?? 0 }} / {{ row.errOut ?? 0 }}
            </template>
            <template #cell-drop="{ row }">
              {{ row.dropIn ?? 0 }} / {{ row.dropOut ?? 0 }}
            </template>
          </IxDataTable>

          <div class="mt-2 flex flex-wrap gap-2 items-center">
            <template v-if="latestOS.thermals && latestOS.thermals.length">
              <IxPill
                v-for="th in latestOS.thermals"
                :key="th.zone"
                :variant="th.tempC > THERMAL_WARN_CELSIUS ? 'danger' : 'information'"
              >
                {{ th.type }}: {{ Number(th.tempC).toFixed(1) }} °C
              </IxPill>
            </template>
            <span v-else class="text-xs text-[var(--si-sys-color-text-secondary)]">
              温度传感器: 无此信号
            </span>
          </div>
        </div>
      </div>
    </div>

    <!-- L2: Controller Runtime Metrics -->
    <div class="uc-surface flex flex-col gap-4">
      <div class="font-semibold text-sm">L2 — 控制器运行态 (EtherCAT / PLC / UAP)</div>

      <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <div>
          <div class="flex items-center justify-between gap-2 mb-2">
            <span class="text-xs font-medium text-[var(--si-sys-color-text-secondary)]">
              EtherCAT 主站: {{ latestEcat.alState || 'OFFLINE' }} · WKC: {{ latestEcat.wkc ?? 0 }}/{{ latestEcat.wkcExpected ?? 0 }} · Err: {{ latestEcat.wkcErrorCount ?? 0 }} · LostLock: {{ latestEcat.dcLostLockCount ?? 0 }}
            </span>
            <IxPill :variant="ecatBadgeVariant">
              {{ ecatBadgeText }}
            </IxPill>
          </div>
          <div ref="ecatChartEl" class="w-full h-[220px]" />
          <div
            v-if="latestEcat.message"
            class="text-xs text-[var(--si-sys-color-text-secondary)] mt-1"
          >
            {{ latestEcat.message }}
          </div>
        </div>

        <div>
          <div class="flex items-center justify-between gap-2 mb-2">
            <span class="text-xs font-medium text-[var(--si-sys-color-text-secondary)]">
              PLC 运行态: {{ latestPlc.state || 'OFFLINE' }} · 周期计数: {{ latestPlc.cycleCount ?? 0 }} · Overrun: {{ latestPlc.overrunCount ?? 0 }}
            </span>
            <IxPill :variant="latestPlc.available ? 'success' : 'information'">
              {{ latestPlc.available ? '已连接' : '无信号' }}
            </IxPill>
          </div>
          <IxDataTable
            :columns="plcTaskColumns"
            :rows="latestPlc.tasks || []"
            row-key="name"
            empty-text="暂无活动 IEC 任务或 PLC 离线"
          >
            <template #cell-interval="{ row }">
              {{ (Number(row.intervalNs || 0) / 1e6).toFixed(2) }}
            </template>
            <template #cell-execStats="{ row }">
              {{ row.hasExecStats ? `${(row.avgExecNs / 1e3).toFixed(1)} / ${(row.maxExecNs / 1e3).toFixed(1)}` : '无此信号' }}
            </template>
          </IxDataTable>
        </div>
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <div>
          <div class="text-xs font-semibold text-[var(--si-sys-color-text-secondary)] mb-2">
            EtherCAT 从站状态
          </div>
          <IxDataTable
            :columns="slaveColumns"
            :rows="latestEcat.slaves || []"
            row-key="position"
            empty-text="无在线从站"
          >
            <template #cell-al="{ row }">
              {{ row.alStatusName || row.alState }}
            </template>
            <template #cell-operational="{ row }">
              <IxPill :variant="row.operational ? 'success' : 'warning'">
                {{ row.operational ? 'OP' : '非OP' }}
              </IxPill>
            </template>
          </IxDataTable>
        </div>

        <div>
          <div class="text-xs font-semibold text-[var(--si-sys-color-text-secondary)] mb-2">
            UAP 链路诊断
          </div>
          <IxDataTable
            :columns="uapColumns"
            :rows="latestRuntime.uap || []"
            row-key="ref"
            empty-text="未配置 UAP Control Block"
          >
            <template #cell-rx="{ row }">
              {{ row.rxTotal ?? 0 }} / {{ row.rxDropped ?? 0 }}
            </template>
            <template #cell-tx="{ row }">
              {{ row.txTotal ?? 0 }} / {{ row.txDropped ?? 0 }}
            </template>
          </IxDataTable>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
  import {
    computed,
    nextTick,
    onActivated,
    onBeforeUnmount,
    onDeactivated,
    onMounted,
    ref,
    shallowRef,
    watch
  } from 'vue'
  import {
    IxButton,
    IxContentHeader,
    IxKpi,
    IxPill
  } from '@siemens/ix-vue'
  import {
    communityDark,
    communityLight,
    registerTheme
  } from '@siemens/ix-echarts'
  import * as echarts from 'echarts/core'
  import { LineChart } from 'echarts/charts'
  import {
    GridComponent,
    LegendComponent,
    TooltipComponent
  } from 'echarts/components'
  import { CanvasRenderer } from 'echarts/renderers'
  import IxDataTable from '@/components/ix/IxDataTable.vue'
  import {
    buildMonitorWSProtocols,
    buildMonitorWSUrl,
    getMonitorHistory
  } from '@/api/controller'
  import { useAppStore } from '@/pinia'
  import { useUserStore } from '@/pinia/modules/user'
  import {
    createMonitorBuffer,
    DEFAULT_WINDOW,
    pushMonitorSample,
    RECONNECT_BASE_MS,
    RECONNECT_MAX_MS,
    replaceMonitorHistory
  } from '@/utils/monitorBuffer'
  import {
    BYTES_PER_KB,
    formatBytes,
    formatClockTime,
    THERMAL_WARN_CELSIUS
  } from '@/utils/monitorFormat'

  echarts.use([
    LineChart,
    GridComponent,
    TooltipComponent,
    LegendComponent,
    CanvasRenderer
  ])
  registerTheme(echarts)

  defineOptions({
    name: 'Monitor'
  })

  const WINDOW_OPTIONS = ['5m', '15m', '1h']

  const diskColumns = [
    { key: 'mountPoint', label: '挂载点' },
    { key: 'fsType', label: '文件系统', width: '90px' },
    { key: 'usage', label: '已用 / 总量', minWidth: '140px' },
    { key: 'usedPercent', label: '使用率', width: '140px' }
  ]

  const netColumns = [
    { key: 'name', label: '网卡', width: '100px' },
    { key: 'rate', label: 'RX/TX (KB/s)', minWidth: '130px' },
    { key: 'err', label: 'Err (In/Out)', width: '100px' },
    { key: 'drop', label: 'Drop (In/Out)', width: '100px' }
  ]

  const plcTaskColumns = [
    { key: 'name', label: '任务', minWidth: '100px' },
    { key: 'interval', label: '周期 (ms)', width: '88px' },
    { key: 'execStats', label: 'Avg/Max (us)', minWidth: '115px' },
    { key: 'overrunCount', label: 'Overrun', width: '80px' },
    { key: 'watchdogCount', label: 'WD', width: '58px' }
  ]

  const slaveColumns = [
    { key: 'position', label: '#', width: '50px' },
    { key: 'al', label: 'AL 状态', minWidth: '110px' },
    { key: 'operational', label: 'OP', width: '74px' },
    { key: 'emcyCount', label: 'EMCY', width: '70px' },
    { key: 'emcyName', label: '最近告警', minWidth: '110px' }
  ]

  const uapColumns = [
    { key: 'ref', label: 'CB Ref', minWidth: '120px' },
    { key: 'state', label: '状态', width: '86px' },
    { key: 'rx', label: 'RX / Drop', width: '105px' },
    { key: 'tx', label: 'TX / Drop', width: '105px' },
    { key: 'topDrop', label: '主丢包', width: '86px' }
  ]

  const userStore = useUserStore()
  const appStore = useAppStore()

  const windowParam = ref(DEFAULT_WINDOW)
  const paused = ref(false)
  const wsStatus = ref('connecting')
  const latestSample = shallowRef({})
  let buffer = createMonitorBuffer()

  const cpuChartEl = ref(null)
  const memChartEl = ref(null)
  const netChartEl = ref(null)
  const ecatChartEl = ref(null)

  const chartSpecs = [
    {
      key: 'cpu',
      el: cpuChartEl,
      series: () => [{ name: 'CPU %', data: buffer.cpu }]
    },
    {
      key: 'mem',
      el: memChartEl,
      series: () => [
        { name: 'Mem %', data: buffer.mem },
        { name: 'Swap %', data: buffer.swap }
      ]
    },
    {
      key: 'net',
      el: netChartEl,
      series: () => [
        { name: 'RX KB/s', data: buffer.rxKB },
        { name: 'TX KB/s', data: buffer.txKB }
      ]
    },
    {
      key: 'ecat',
      el: ecatChartEl,
      series: () => [
        { name: 'PLL Err (ns)', data: buffer.pllErr },
        { name: 'PLL Max (ns)', data: buffer.pllMax }
      ]
    }
  ]

  const charts = {}
  let resizeObserver = null
  let ws = null
  let reconnectTimer = null
  let reconnectDelayMs = RECONNECT_BASE_MS
  let renderRafId = 0
  let historyReqSeq = 0
  let mounted = false
  let active = false
  let pendingThemeSync = false

  const latestOS = computed(() => latestSample.value.os || {})
  const latestRuntime = computed(() => latestSample.value.runtime || {})
  const latestEcat = computed(() => latestRuntime.value.ecat || {})
  const latestPlc = computed(() => latestRuntime.value.plc || {})

  const echartsThemeName = computed(() =>
    appStore.isDark ? communityDark.themeName : communityLight.themeName
  )

  const wsBadgeVariant = computed(() => {
    if (paused.value) return 'warning'
    if (wsStatus.value === 'live') return 'success'
    if (wsStatus.value === 'connecting') return 'information'
    return 'danger'
  })

  const wsStateText = computed(() => {
    if (paused.value) return '已暂停'
    if (wsStatus.value === 'live') return 'Live (1s)'
    if (wsStatus.value === 'connecting') return '连接中...'
    return '重连中'
  })

  const runtimeBadgeVariant = computed(() => {
    if (latestRuntime.value.agentAvailable) return 'success'
    if (latestRuntime.value.simulated) return 'warning'
    return 'danger'
  })

  // Preserves exact offline -> stale -> available precedence.
  const ecatBadgeText = computed(() => {
    const ecat = latestEcat.value
    if (ecat.offline) return '离线 / 无信号'
    if (ecat.stale) return 'Stale'
    if (!ecat.available) return '离线 / 无信号'
    return ecat.online ? 'OP Online' : 'Offline'
  })

  const ecatBadgeVariant = computed(() => {
    const ecat = latestEcat.value
    if (ecat.offline) return 'neutral'
    if (ecat.stale) return 'warning'
    if (!ecat.available) return 'neutral'
    return ecat.online ? 'success' : 'warning'
  })

  const ecatKpiState = computed(() => {
    const ecat = latestEcat.value
    if (ecat.offline) return 'neutral'
    if (ecat.stale) return 'warning'
    if (!ecat.available) return 'neutral'
    return ecat.online ? 'information' : 'warning'
  })

  const plcKpiState = computed(() => {
    const state = latestPlc.value.state
    if (state === 'FAULTED' || state === 'RETAIN_MISMATCH') return 'danger'
    return latestPlc.value.available ? 'information' : 'neutral'
  })

  const baseLineOption = (seriesSpecs) => ({
    animation: false,
    tooltip: { trigger: 'axis' },
    legend: { top: 0, textStyle: { fontSize: 11 } },
    grid: { left: 45, right: 16, top: 30, bottom: 24 },
    xAxis: {
      type: 'category',
      data: [],
      boundaryGap: false,
      axisLabel: { fontSize: 10 }
    },
    yAxis: {
      type: 'value',
      axisLabel: { fontSize: 10 },
      splitLine: { lineStyle: { type: 'dashed' } }
    },
    series: seriesSpecs.map((item) => ({
      name: item.name,
      type: 'line',
      showSymbol: false,
      data: []
    }))
  })

  const initCharts = () => {
    const theme = echartsThemeName.value
    for (const spec of chartSpecs) {
      if (spec.el.value && !charts[spec.key]) {
        const instance = echarts.init(spec.el.value, theme)
        instance.setOption(baseLineOption(spec.series()))
        charts[spec.key] = instance
      }
    }
  }

  const disposeCharts = () => {
    for (const spec of chartSpecs) {
      if (charts[spec.key]) {
        charts[spec.key].dispose()
        delete charts[spec.key]
      }
    }
  }

  const renderCharts = () => {
    const updateOpts = { notMerge: false, lazyUpdate: true }
    for (const spec of chartSpecs) {
      const instance = charts[spec.key]
      if (!instance) continue
      instance.setOption(
        {
          xAxis: { data: buffer.labels },
          series: spec.series()
        },
        updateOpts
      )
    }
  }

  const scheduleRender = () => {
    if (!active || renderRafId) return
    renderRafId = window.requestAnimationFrame(() => {
      renderRafId = 0
      if (!active) return
      renderCharts()
    })
  }

  const reloadHistory = async () => {
    const reqID = ++historyReqSeq
    const res = await getMonitorHistory(windowParam.value)
    if (!active || reqID !== historyReqSeq) return
    if (res?.code === 0 && Array.isArray(res.data?.samples)) {
      const list = res.data.samples
      buffer = replaceMonitorHistory(list, windowParam.value)
      latestSample.value = list[list.length - 1] || {}
      scheduleRender()
    }
  }

  const selectWindow = (win) => {
    if (windowParam.value === win) return
    windowParam.value = win
    reloadHistory()
  }

  const togglePause = () => {
    paused.value = !paused.value
  }

  const disconnectWS = () => {
    if (reconnectTimer) {
      window.clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
    if (ws) {
      ws.onclose = null
      ws.onerror = null
      ws.onmessage = null
      ws.onopen = null
      ws.close()
      ws = null
    }
  }

  const connectWS = () => {
    if (!active || !userStore.token) return
    if (
      ws &&
      (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING)
    ) {
      return
    }
    disconnectWS()
    wsStatus.value = 'connecting'
    const sock = new WebSocket(
      buildMonitorWSUrl(),
      buildMonitorWSProtocols(userStore.token)
    )
    ws = sock

    sock.onopen = () => {
      if (!active || ws !== sock) return
      wsStatus.value = 'live'
      reconnectDelayMs = RECONNECT_BASE_MS
    }
    sock.onmessage = (evt) => {
      if (!active || paused.value) return
      try {
        const frame = JSON.parse(evt.data)
        if (pushMonitorSample(buffer, frame, windowParam.value)) {
          latestSample.value = frame
          scheduleRender()
        }
      } catch {
        // Ignore malformed frame
      }
    }
    sock.onerror = () => {
      sock.close()
    }
    sock.onclose = () => {
      if (ws === sock) {
        ws = null
      }
      if (!active) return
      wsStatus.value = 'reconnecting'
      const delay = reconnectDelayMs
      reconnectDelayMs = Math.min(reconnectDelayMs * 2, RECONNECT_MAX_MS)
      reconnectTimer = window.setTimeout(connectWS, delay)
    }
  }

  const handleResize = () => {
    for (const spec of chartSpecs) {
      charts[spec.key]?.resize()
    }
  }

  const activateLive = async () => {
    if (active) return
    active = true
    connectWS()
    await reloadHistory()
  }

  const deactivateLive = () => {
    active = false
    if (renderRafId) {
      window.cancelAnimationFrame(renderRafId)
      renderRafId = 0
    }
    disconnectWS()
  }

  watch(echartsThemeName, () => {
    if (!mounted) return
    if (!active) {
      pendingThemeSync = true
      return
    }
    disposeCharts()
    initCharts()
    renderCharts()
  })

  onMounted(async () => {
    await nextTick()
    initCharts()
    if (typeof ResizeObserver !== 'undefined') {
      resizeObserver = new ResizeObserver(handleResize)
      for (const spec of chartSpecs) {
        if (spec.el.value) resizeObserver.observe(spec.el.value)
      }
    } else {
      window.addEventListener('resize', handleResize)
    }
    mounted = true
    await activateLive()
  })

  onActivated(async () => {
    if (!mounted) return
    if (pendingThemeSync) {
      pendingThemeSync = false
      disposeCharts()
      initCharts()
      renderCharts()
    }
    handleResize()
    await activateLive()
  })

  onDeactivated(() => {
    deactivateLive()
  })

  onBeforeUnmount(() => {
    deactivateLive()
    if (resizeObserver) {
      resizeObserver.disconnect()
      resizeObserver = null
    } else {
      window.removeEventListener('resize', handleResize)
    }
    disposeCharts()
  })
</script>
