<template>
  <div class="p-4 space-y-4">
    <!-- Top Banner -->
    <el-card shadow="never">
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div>
          <div class="flex items-center gap-3">
            <h2 class="text-xl font-bold m-0">{{ overview.nodeName || 'ultimateController' }}</h2>
            <el-tag :type="overview.agentAvailable ? 'success' : overview.simulated ? 'warning' : 'danger'">
              {{ overview.agentAvailable ? 'Agent 在线' : overview.simulated ? '独立模拟模式' : 'Agent 离线' }}
            </el-tag>
            <el-tag v-if="overview.tlsEnabled" type="info">gRPC TLS</el-tag>
          </div>
          <div class="text-xs text-gray-500 mt-2 flex flex-wrap gap-4">
            <span>主机名: {{ overview.hostname || '-' }}</span>
            <span>Agent 版本: {{ overview.agentVersion || '-' }}</span>
            <span>Commit: {{ overview.agentCommit || '-' }}</span>
            <span>Build ID: {{ overview.agentBuildId || '-' }}</span>
            <span>API: {{ overview.apiVersion || '-' }}</span>
          </div>
        </div>
        <div class="flex items-center gap-2">
          <el-button type="primary" plain @click="goMonitor">查看实时监控</el-button>
          <el-button :loading="loading" icon="Refresh" @click="loadData">刷新</el-button>
        </div>
      </div>
      <div v-if="overview.capabilities && overview.capabilities.length" class="mt-3 flex flex-wrap gap-2">
        <el-tag v-for="cap in overview.capabilities" :key="cap" size="small" effect="plain">
          {{ cap }}
        </el-tag>
      </div>
    </el-card>

    <!-- Summary KPI Cards -->
    <el-row :gutter="16">
      <el-col :xs="24" :sm="12" :lg="6">
        <el-card shadow="never" class="h-full">
          <div class="text-xs text-gray-500">PLC 运行状态</div>
          <div class="mt-2 flex items-center justify-between">
            <span class="text-2xl font-bold">{{ overview.plcSummary?.state || 'UNKNOWN' }}</span>
            <el-tag :type="plcTagType(overview.plcSummary?.state)">
              {{ overview.plcSummary?.available ? '已连接' : '无信号' }}
            </el-tag>
          </div>
          <div class="text-xs text-gray-500 mt-2 truncate" :title="overview.plcSummary?.programBuildId">
            Build: {{ overview.plcSummary?.programBuildId || '-' }} | Overrun: {{ overview.plcSummary?.overrunCount ?? 0 }}
          </div>
        </el-card>
      </el-col>

      <el-col :xs="24" :sm="12" :lg="6">
        <el-card shadow="never" class="h-full">
          <div class="text-xs text-gray-500">EtherCAT 主站</div>
          <div class="mt-2 flex items-center justify-between">
            <span class="text-2xl font-bold">{{ overview.ecatSummary?.alState || 'OFFLINE' }}</span>
            <el-tag :type="overview.ecatSummary?.online ? 'success' : 'info'">
              从站: {{ overview.ecatSummary?.slaveCount ?? 0 }}
            </el-tag>
          </div>
          <div class="text-xs text-gray-500 mt-2 truncate" :title="overview.ecatSummary?.message">
            {{ overview.ecatSummary?.message || (overview.ecatSummary?.online ? 'EtherCAT 状态正常' : 'EtherCAT 离线') }}
          </div>
        </el-card>
      </el-col>

      <el-col :xs="24" :sm="12" :lg="6">
        <el-card shadow="never" class="h-full cursor-pointer" @click="goMonitor">
          <div class="text-xs text-gray-500">宿主机 CPU 使用率</div>
          <div class="mt-2 flex items-center justify-between">
            <span class="text-2xl font-bold">{{ formatPct(snapshot.os?.cpuTotalPct) }}</span>
            <span class="text-xs text-gray-500">{{ snapshot.os?.cpuPerCore?.length || 0 }} Cores</span>
          </div>
          <div class="text-xs text-gray-500 mt-2">
            Load: {{ (snapshot.os?.load1 ?? 0).toFixed(2) }} / {{ (snapshot.os?.load5 ?? 0).toFixed(2) }}
          </div>
        </el-card>
      </el-col>

      <el-col :xs="24" :sm="12" :lg="6">
        <el-card shadow="never" class="h-full cursor-pointer" @click="goMonitor">
          <div class="text-xs text-gray-500">内存与运行时长</div>
          <div class="mt-2 flex items-center justify-between">
            <span class="text-2xl font-bold">{{ formatPct(snapshot.os?.memUsedPct) }}</span>
            <span class="text-xs text-gray-500">{{ formatBytes(snapshot.os?.memUsedBytes) }} / {{ formatBytes(snapshot.os?.memTotalBytes) }}</span>
          </div>
          <div class="text-xs text-gray-500 mt-2">
            Uptime: {{ formatUptime(snapshot.os?.uptimeSec) }}
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- Device Contract & Sub-services -->
    <el-row :gutter="16">
      <el-col :xs="24" :lg="10">
        <el-card shadow="never" header="硬件设备契约 (Device Contract)" class="h-full">
          <template v-if="overview.device?.available">
            <el-descriptions :column="2" border size="small">
              <el-descriptions-item label="Device ID">{{ overview.device.deviceId || '-' }}</el-descriptions-item>
              <el-descriptions-item label="Target">{{ overview.device.target || '-' }}</el-descriptions-item>
              <el-descriptions-item label="Runtime ABI">{{ overview.device.runtimeAbi }}</el-descriptions-item>
              <el-descriptions-item label="Contract Ver">{{ overview.device.contractVersion }}</el-descriptions-item>
              <el-descriptions-item label="Max Tasks">{{ overview.device.maxTasks }}</el-descriptions-item>
              <el-descriptions-item label="Trace Sessions">{{ overview.device.maxTraceSessions }}</el-descriptions-item>
              <el-descriptions-item label="Trace Channels" :span="2">{{ overview.device.maxTraceChannels }}</el-descriptions-item>
            </el-descriptions>
            <div v-if="overview.device.plugins?.length" class="mt-4">
              <div class="text-xs font-semibold text-gray-500 mb-2">已声明驱动插件</div>
              <el-table :data="overview.device.plugins" size="small" border>
                <el-table-column prop="name" label="名称" />
                <el-table-column prop="driver" label="驱动" />
                <el-table-column label="默认启用" width="90">
                  <template #default="{ row }">
                    <el-tag size="small" :type="row.defaultEnabled ? 'success' : 'info'">
                      {{ row.defaultEnabled ? '是' : '否' }}
                    </el-tag>
                  </template>
                </el-table-column>
              </el-table>
            </div>
          </template>
          <el-empty v-else :description="overview.device?.message || '无此信号 / 未加载设备契约'" :image-size="64" />
        </el-card>
      </el-col>

      <el-col :xs="24" :lg="14">
        <el-card shadow="never" header="uc_agent 子服务清单" class="h-full">
          <el-table :data="overview.services || []" size="small" border>
            <el-table-column prop="name" label="服务" width="130" />
            <el-table-column label="状态" width="90">
              <template #default="{ row }">
                <el-tag size="small" :type="row.enabled ? 'success' : 'info'">
                  {{ row.enabled ? '已启用' : '未启用' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="endpoint" label="端点 / 配置" min-width="160">
              <template #default="{ row }">{{ row.endpoint || '-' }}</template>
            </el-table-column>
            <el-table-column prop="detail" label="说明" min-width="180">
              <template #default="{ row }">{{ row.detail || '-' }}</template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
  import { ref, onMounted, onActivated, onDeactivated, onBeforeUnmount } from 'vue'
  import { useRouter } from 'vue-router'
  import { getControllerOverview, getMonitorSnapshot } from '@/api/controller'
  import { formatPct, formatBytes, formatUptime, plcTagType } from '@/utils/monitorFormat'

  defineOptions({
    name: 'Dashboard'
  })

  const REFRESH_INTERVAL_MS = 10000

  const router = useRouter()
  const loading = ref(false)
  const overview = ref({})
  const snapshot = ref({})
  let refreshTimer = null
  let inFlight = false
  let mounted = false

  const loadData = async () => {
    if (inFlight) return
    inFlight = true
    loading.value = true
    try {
      const [ovRes, snapRes] = await Promise.allSettled([
        getControllerOverview(),
        getMonitorSnapshot()
      ])
      if (ovRes.status === 'fulfilled' && ovRes.value?.code === 0 && ovRes.value.data) {
        overview.value = ovRes.value.data
      }
      if (snapRes.status === 'fulfilled' && snapRes.value?.code === 0 && snapRes.value.data) {
        snapshot.value = snapRes.value.data
      }
    } finally {
      inFlight = false
      loading.value = false
    }
  }

  const goMonitor = () => {
    router.push({ name: 'monitor' })
  }

  const startTimer = () => {
    if (refreshTimer) return
    refreshTimer = window.setInterval(loadData, REFRESH_INTERVAL_MS)
  }

  const stopTimer = () => {
    if (refreshTimer) {
      window.clearInterval(refreshTimer)
      refreshTimer = null
    }
  }

  onMounted(() => {
    mounted = true
    loadData()
    startTimer()
  })

  onActivated(() => {
    if (!mounted) return
    loadData()
    startTimer()
  })

  onDeactivated(() => {
    stopTimer()
  })

  onBeforeUnmount(() => {
    stopTimer()
  })
</script>
