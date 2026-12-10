<template>
  <div class="p-4 space-y-4">
    <!-- Top Control Bar -->
    <el-card shadow="never">
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div class="flex flex-wrap items-center gap-3">
          <span class="text-lg font-bold">实时监控 Monitor</span>
          <el-tag :type="wsBadgeType">{{ wsStateText }}</el-tag>
          <el-tag :type="latestRuntime.agentAvailable ? 'success' : latestRuntime.simulated ? 'warning' : 'danger'">
            {{ latestRuntime.agentAvailable ? 'L2 控制器在线' : latestRuntime.simulated ? 'L2 模拟/无运行时' : 'L2 离线' }}
          </el-tag>
          <span v-if="latestSample.timestampMs" class="text-xs text-gray-500">
            最新采样: {{ formatClockTime(latestSample.timestampMs) }}
          </span>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <el-radio-group v-model="windowParam" size="small" @change="reloadHistory">
            <el-radio-button value="5m">5m</el-radio-button>
            <el-radio-button value="15m">15m</el-radio-button>
            <el-radio-button value="1h">1h</el-radio-button>
          </el-radio-group>
          <el-button size="small" :type="paused ? 'warning' : 'default'" @click="togglePause">
            {{ paused ? '恢复推流' : '暂停刷新' }}
          </el-button>
        </div>
      </div>
    </el-card>

    <!-- L1: OS / Board Metrics -->
    <el-card shadow="never" header="L1 — 宿主机 / 控制器板卡资源">
      <el-row :gutter="16">
        <el-col :xs="24" :lg="8">
          <div class="text-sm font-medium mb-2">
            CPU 利用率 ({{ (latestOS.cpuTotalPct || 0).toFixed(1) }}%) · Load: {{ (latestOS.load1 || 0).toFixed(2) }} / {{ (latestOS.load5 || 0).toFixed(2) }}
          </div>
          <div ref="cpuChartEl" style="height: 220px; width: 100%" />
          <div v-if="latestOS.cpuPerCore?.length" class="flex flex-wrap gap-1 mt-2">
            <el-tag
              v-for="(pct, idx) in latestOS.cpuPerCore"
              :key="idx"
              size="small"
              type="info"
              effect="plain"
            >
              C{{ idx }}: {{ Number(pct || 0).toFixed(0) }}%
            </el-tag>
          </div>
        </el-col>
        <el-col :xs="24" :lg="8">
          <div class="text-sm font-medium mb-2">
            内存 &amp; Swap ({{ (latestOS.memUsedPct || 0).toFixed(1) }}% · {{ formatBytes(latestOS.memUsedBytes) }} / {{ formatBytes(latestOS.memTotalBytes) }})
          </div>
          <div ref="memChartEl" style="height: 220px; width: 100%" />
        </el-col>
        <el-col :xs="24" :lg="8">
          <div class="text-sm font-medium mb-2">网卡实时速率 (KB/s)</div>
          <div ref="netChartEl" style="height: 220px; width: 100%" />
        </el-col>
      </el-row>

      <el-row :gutter="16" class="mt-4">
        <el-col :xs="24" :lg="12">
          <div class="text-xs font-semibold text-gray-500 mb-2">磁盘分区</div>
          <el-table :data="latestOS.disks || []" size="small" border>
            <el-table-column prop="mountPoint" label="挂载点" />
            <el-table-column prop="fsType" label="文件系统" width="90" />
            <el-table-column label="已用 / 总量" min-width="150">
              <template #default="{ row }">{{ formatBytes(row.usedBytes) }} / {{ formatBytes(row.totalBytes) }}</template>
            </el-table-column>
            <el-table-column label="使用率" width="120">
              <template #default="{ row }">
                <el-progress :percentage="Number((row.usedPercent || 0).toFixed(1))" :stroke-width="12" />
              </template>
            </el-table-column>
          </el-table>
        </el-col>
        <el-col :xs="24" :lg="12">
          <div class="text-xs font-semibold text-gray-500 mb-2">网卡接口统计 &amp; 温度传感器</div>
          <el-table :data="latestOS.net || []" size="small" border>
            <el-table-column prop="name" label="网卡" width="110" />
            <el-table-column label="RX/TX (KB/s)" min-width="140">
              <template #default="{ row }">
                {{ (row.rxBytesPerSec / BYTES_PER_KB).toFixed(1) }} / {{ (row.txBytesPerSec / BYTES_PER_KB).toFixed(1) }}
              </template>
            </el-table-column>
            <el-table-column label="Err (In/Out)" width="110">
              <template #default="{ row }">{{ row.errIn }} / {{ row.errOut }}</template>
            </el-table-column>
            <el-table-column label="Drop (In/Out)" width="110">
              <template #default="{ row }">{{ row.dropIn }} / {{ row.dropOut }}</template>
            </el-table-column>
          </el-table>
          <div class="mt-2 flex flex-wrap gap-2">
            <template v-if="latestOS.thermals && latestOS.thermals.length">
              <el-tag v-for="th in latestOS.thermals" :key="th.zone" :type="th.tempC > THERMAL_WARN_CELSIUS ? 'danger' : 'info'">
                {{ th.type }}: {{ th.tempC.toFixed(1) }} °C
              </el-tag>
            </template>
            <span v-else class="text-xs text-gray-400">温度传感器: 无此信号</span>
          </div>
        </el-col>
      </el-row>
    </el-card>

    <!-- L2: Controller Runtime Metrics -->
    <el-card shadow="never" header="L2 — 控制器运行态 (EtherCAT / PLC / UAP)">
      <el-row :gutter="16">
        <el-col :xs="24" :lg="12">
          <div class="flex items-center justify-between mb-2">
            <span class="text-sm font-medium">
              EtherCAT 主站: {{ latestEcat.alState || 'OFFLINE' }} · WKC: {{ latestEcat.wkc ?? 0 }}/{{ latestEcat.wkcExpected ?? 0 }} · Err: {{ latestEcat.wkcErrorCount ?? 0 }} · LostLock: {{ latestEcat.dcLostLockCount ?? 0 }}
            </span>
            <el-tag size="small" :type="latestEcat.online && !latestEcat.stale ? 'success' : 'warning'">
              {{ latestEcat.offline ? '离线 / 无信号' : latestEcat.stale ? 'Stale' : !latestEcat.available ? '离线 / 无信号' : latestEcat.online ? 'OP Online' : 'Offline' }}
            </el-tag>
          </div>
          <div ref="ecatChartEl" style="height: 220px; width: 100%" />
          <div v-if="latestEcat.message" class="text-xs text-gray-500 mt-1">{{ latestEcat.message }}</div>
        </el-col>

        <el-col :xs="24" :lg="12">
          <div class="flex items-center justify-between mb-2">
            <span class="text-sm font-medium">
              PLC 运行态: {{ latestPlc.state || 'OFFLINE' }} · 周期计数: {{ latestPlc.cycleCount ?? 0 }} · Overrun: {{ latestPlc.overrunCount ?? 0 }}
            </span>
            <el-tag size="small" :type="latestPlc.available ? 'success' : 'info'">
              {{ latestPlc.available ? '已连接' : '无信号' }}
            </el-tag>
          </div>
          <el-table :data="latestPlc.tasks || []" size="small" border empty-text="暂无活动 IEC 任务或 PLC 离线">
            <el-table-column prop="name" label="任务" min-width="100" />
            <el-table-column label="周期 (ms)" width="90">
              <template #default="{ row }">{{ (row.intervalNs / 1e6).toFixed(2) }}</template>
            </el-table-column>
            <el-table-column label="Avg/Max (us)" min-width="120">
              <template #default="{ row }">
                {{ row.hasExecStats ? `${(row.avgExecNs / 1e3).toFixed(1)} / ${(row.maxExecNs / 1e3).toFixed(1)}` : '无此信号' }}
              </template>
            </el-table-column>
            <el-table-column prop="overrunCount" label="Overrun" width="85" />
            <el-table-column prop="watchdogCount" label="WD" width="60" />
          </el-table>
        </el-col>
      </el-row>

      <el-row :gutter="16" class="mt-4">
        <el-col :xs="24" :lg="12">
          <div class="text-xs font-semibold text-gray-500 mb-2">EtherCAT 从站状态</div>
          <el-table :data="latestEcat.slaves || []" size="small" border empty-text="无在线从站">
            <el-table-column prop="position" label="#" width="55" />
            <el-table-column label="AL 状态" min-width="120">
              <template #default="{ row }">{{ row.alStatusName || row.alState }}</template>
            </el-table-column>
            <el-table-column label="OP" width="70">
              <template #default="{ row }">
                <el-tag size="small" :type="row.operational ? 'success' : 'warning'">
                  {{ row.operational ? 'OP' : '非OP' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="emcyCount" label="EMCY" width="75" />
            <el-table-column prop="emcyName" label="最近告警" min-width="120">
              <template #default="{ row }">{{ row.emcyName || '-' }}</template>
            </el-table-column>
          </el-table>
        </el-col>

        <el-col :xs="24" :lg="12">
          <div class="text-xs font-semibold text-gray-500 mb-2">UAP 链路诊断 &amp; Agent 内部指标</div>
          <div class="text-xs text-gray-500 mb-2">
            Mgmt Streams: {{ latestRuntime.agentStats?.mgmtStreamActive ?? 0 }} ·
            SDO In-Flight: {{ latestRuntime.agentStats?.mailboxSdoInFlight ?? 0 }} ·
            SDO Waiters: {{ latestRuntime.agentStats?.mailboxSdoWaiters ?? 0 }}
          </div>
          <el-table :data="latestRuntime.uap || []" size="small" border empty-text="未配置 UAP Control Block">
            <el-table-column prop="ref" label="CB Ref" min-width="130" />
            <el-table-column prop="state" label="状态" width="90" />
            <el-table-column label="RX / Drop" width="115">
              <template #default="{ row }">{{ row.rxTotal }} / {{ row.rxDropped }}</template>
            </el-table-column>
            <el-table-column label="TX / Drop" width="115">
              <template #default="{ row }">{{ row.txTotal }} / {{ row.txDropped }}</template>
            </el-table-column>
            <el-table-column prop="topDrop" label="主丢包" width="90" />
          </el-table>
        </el-col>
      </el-row>
    </el-card>
  </div>
</template>

<script setup>
  import {
    ref,
    shallowRef,
    computed,
    watch,
    onMounted,
    onActivated,
    onDeactivated,
    onBeforeUnmount,
    nextTick
  } from 'vue'
  import * as echarts from 'echarts/core'
  import { LineChart } from 'echarts/charts'
  import { GridComponent, TooltipComponent, LegendComponent } from 'echarts/components'
  import { CanvasRenderer } from 'echarts/renderers'
  import {
    getMonitorHistory,
    buildMonitorWSUrl,
    buildMonitorWSProtocols
  } from '@/api/controller'
  import { useUserStore } from '@/pinia/modules/user'
  import { useAppStore } from '@/pinia'
  import {
    BYTES_PER_KB,
    THERMAL_WARN_CELSIUS,
    formatBytes,
    formatClockTime
  } from '@/utils/monitorFormat'
  import {
    DEFAULT_WINDOW,
    RECONNECT_BASE_MS,
    RECONNECT_MAX_MS,
    createMonitorBuffer,
    pushMonitorSample,
    replaceMonitorHistory
  } from '@/utils/monitorBuffer'

  echarts.use([LineChart, GridComponent, TooltipComponent, LegendComponent, CanvasRenderer])

  defineOptions({
    name: 'Monitor'
  })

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

  let cpuChart = null
  let memChart = null
  let netChart = null
  let ecatChart = null
  let resizeObserver = null
  let ws = null
  let reconnectTimer = null
  let reconnectDelayMs = RECONNECT_BASE_MS
  let renderRafId = 0
  let historyReqSeq = 0
  let mounted = false
  let active = false

  const latestOS = computed(() => latestSample.value.os || {})
  const latestRuntime = computed(() => latestSample.value.runtime || {})
  const latestEcat = computed(() => latestRuntime.value.ecat || {})
  const latestPlc = computed(() => latestRuntime.value.plc || {})

  const wsBadgeType = computed(() => {
    if (paused.value) return 'warning'
    if (wsStatus.value === 'live') return 'success'
    if (wsStatus.value === 'connecting') return 'info'
    return 'danger'
  })

  const wsStateText = computed(() => {
    if (paused.value) return '已暂停'
    if (wsStatus.value === 'live') return 'Live (1s)'
    if (wsStatus.value === 'connecting') return '连接中...'
    return '重连中'
  })

  const themeColors = () => {
    const dark = Boolean(appStore.isDark)
    return {
      textColor: dark ? '#cbd5e1' : '#475569',
      splitColor: dark ? 'rgba(148, 163, 184, 0.16)' : '#e2e8f0'
    }
  }

  const baseLineOption = (seriesNames) => {
    const { textColor, splitColor } = themeColors()
    return {
      animation: false,
      tooltip: { trigger: 'axis' },
      legend: { top: 0, textStyle: { fontSize: 11, color: textColor } },
      grid: { left: 45, right: 16, top: 30, bottom: 24 },
      xAxis: {
        type: 'category',
        data: [],
        boundaryGap: false,
        axisLabel: { fontSize: 10, color: textColor }
      },
      yAxis: {
        type: 'value',
        axisLabel: { fontSize: 10, color: textColor },
        splitLine: { lineStyle: { type: 'dashed', color: splitColor } }
      },
      series: seriesNames.map((name) => ({ name, type: 'line', showSymbol: false, data: [] }))
    }
  }

  const initCharts = () => {
    if (cpuChartEl.value && !cpuChart) {
      cpuChart = echarts.init(cpuChartEl.value)
      cpuChart.setOption(baseLineOption(['CPU %']))
    }
    if (memChartEl.value && !memChart) {
      memChart = echarts.init(memChartEl.value)
      memChart.setOption(baseLineOption(['Mem %', 'Swap %']))
    }
    if (netChartEl.value && !netChart) {
      netChart = echarts.init(netChartEl.value)
      netChart.setOption(baseLineOption(['RX KB/s', 'TX KB/s']))
    }
    if (ecatChartEl.value && !ecatChart) {
      ecatChart = echarts.init(ecatChartEl.value)
      ecatChart.setOption(baseLineOption(['PLL Err (ns)', 'PLL Max (ns)']))
    }
  }

  const applyChartTheme = () => {
    const { textColor, splitColor } = themeColors()
    const patch = {
      legend: { textStyle: { color: textColor } },
      xAxis: { axisLabel: { color: textColor } },
      yAxis: { axisLabel: { color: textColor }, splitLine: { lineStyle: { color: splitColor } } }
    }
    cpuChart?.setOption(patch, { notMerge: false, lazyUpdate: true })
    memChart?.setOption(patch, { notMerge: false, lazyUpdate: true })
    netChart?.setOption(patch, { notMerge: false, lazyUpdate: true })
    ecatChart?.setOption(patch, { notMerge: false, lazyUpdate: true })
  }

  const renderCharts = () => {
    const updateOpts = { notMerge: false, lazyUpdate: true }
    if (cpuChart) {
      cpuChart.setOption(
        { xAxis: { data: buffer.labels }, series: [{ name: 'CPU %', data: buffer.cpu }] },
        updateOpts
      )
    }
    if (memChart) {
      memChart.setOption(
        {
          xAxis: { data: buffer.labels },
          series: [
            { name: 'Mem %', data: buffer.mem },
            { name: 'Swap %', data: buffer.swap }
          ]
        },
        updateOpts
      )
    }
    if (netChart) {
      netChart.setOption(
        {
          xAxis: { data: buffer.labels },
          series: [
            { name: 'RX KB/s', data: buffer.rxKB },
            { name: 'TX KB/s', data: buffer.txKB }
          ]
        },
        updateOpts
      )
    }
    if (ecatChart) {
      ecatChart.setOption(
        {
          xAxis: { data: buffer.labels },
          series: [
            { name: 'PLL Err (ns)', data: buffer.pllErr },
            { name: 'PLL Max (ns)', data: buffer.pllMax }
          ]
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
    if (ws && (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING)) {
      return
    }
    disconnectWS()
    wsStatus.value = 'connecting'
    const sock = new WebSocket(buildMonitorWSUrl(), buildMonitorWSProtocols(userStore.token))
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
    cpuChart?.resize()
    memChart?.resize()
    netChart?.resize()
    ecatChart?.resize()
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

  watch(() => appStore.isDark, applyChartTheme)

  onMounted(async () => {
    await nextTick()
    initCharts()
    if (typeof ResizeObserver !== 'undefined') {
      resizeObserver = new ResizeObserver(handleResize)
      for (const elRef of [cpuChartEl, memChartEl, netChartEl, ecatChartEl]) {
        if (elRef.value) resizeObserver.observe(elRef.value)
      }
    } else {
      window.addEventListener('resize', handleResize)
    }
    mounted = true
    await activateLive()
  })

  onActivated(async () => {
    if (!mounted) return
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
    cpuChart?.dispose()
    memChart?.dispose()
    netChart?.dispose()
    ecatChart?.dispose()
    cpuChart = null
    memChart = null
    netChart = null
    ecatChart = null
  })
</script>
