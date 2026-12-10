<template>
  <div class="uc-page">
    <IxContentHeader
      :header-title="overview.nodeName || 'ultimateController'"
      header-subtitle="控制器运行态概览与硬件设备契约"
    >
      <div class="flex flex-wrap items-center gap-2">
        <IxPill :variant="agentPillVariant">
          {{ overview.agentAvailable ? 'Agent 在线' : overview.simulated ? '独立模拟模式' : 'Agent 离线' }}
        </IxPill>
        <IxPill v-if="overview.tlsEnabled" variant="information" outline>
          gRPC TLS
        </IxPill>
        <IxButton variant="secondary" icon="monitor-trend" @click="goMonitor">
          实时监控
        </IxButton>
        <IxButton variant="primary" icon="refresh" :loading="loading" @click="loadData">
          刷新
        </IxButton>
      </div>
    </IxContentHeader>

    <div class="uc-surface flex flex-col gap-2">
      <div class="flex flex-wrap gap-x-6 gap-y-1 text-xs text-[var(--si-sys-color-text-secondary)]">
        <span>主机名: {{ overview.hostname || '-' }}</span>
        <span>Agent 版本: {{ overview.agentVersion || '-' }}</span>
        <span>Commit: {{ overview.agentCommit || '-' }}</span>
        <span>Build ID: {{ overview.agentBuildId || '-' }}</span>
        <span>API: {{ overview.apiVersion || '-' }}</span>
      </div>
      <div v-if="overview.capabilities && overview.capabilities.length" class="flex flex-wrap gap-1.5 pt-1">
        <IxPill
          v-for="cap in overview.capabilities"
          :key="cap"
          variant="neutral"
          outline
        >
          {{ cap }}
        </IxPill>
      </div>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
      <IxCard class="w-full h-full">
        <IxCardContent>
          <div class="p-4 w-full flex flex-col justify-between gap-2">
            <div class="flex items-center justify-between gap-2 w-full">
              <span class="text-xs text-[var(--si-sys-color-text-secondary)]">PLC 运行状态</span>
              <IxPill :variant="toIxStatus(plcTagType(overview.plcSummary?.state))">
                {{ overview.plcSummary?.available ? '已连接' : '无信号' }}
              </IxPill>
            </div>
            <div class="text-2xl font-bold tracking-tight">
              {{ overview.plcSummary?.state || 'UNKNOWN' }}
            </div>
            <div
              class="text-xs text-[var(--si-sys-color-text-secondary)] truncate w-full"
              :title="overview.plcSummary?.programBuildId"
            >
              Build: {{ overview.plcSummary?.programBuildId || '-' }} · Overrun: {{ overview.plcSummary?.overrunCount ?? 0 }}
            </div>
          </div>
        </IxCardContent>
      </IxCard>

      <IxCard class="w-full h-full">
        <IxCardContent>
          <div class="p-4 w-full flex flex-col justify-between gap-2">
            <div class="flex items-center justify-between gap-2 w-full">
              <span class="text-xs text-[var(--si-sys-color-text-secondary)]">EtherCAT 主站</span>
              <IxPill :variant="overview.ecatSummary?.online ? 'success' : 'neutral'">
                从站: {{ overview.ecatSummary?.slaveCount ?? 0 }}
              </IxPill>
            </div>
            <div class="text-2xl font-bold tracking-tight">
              {{ overview.ecatSummary?.alState || 'OFFLINE' }}
            </div>
            <div
              class="text-xs text-[var(--si-sys-color-text-secondary)] truncate w-full"
              :title="overview.ecatSummary?.message"
            >
              {{ overview.ecatSummary?.message || (overview.ecatSummary?.online ? 'EtherCAT 状态正常' : 'EtherCAT 离线') }}
            </div>
          </div>
        </IxCardContent>
      </IxCard>

      <IxCard class="w-full h-full" :clickable="true" @click="goMonitor">
        <IxCardContent>
          <div class="p-4 w-full flex flex-col justify-between gap-2">
            <div class="flex items-center justify-between gap-2 w-full">
              <span class="text-xs text-[var(--si-sys-color-text-secondary)]">宿主机 CPU 使用率</span>
              <span class="text-xs text-[var(--si-sys-color-text-secondary)]">
                {{ snapshot.os?.cpuPerCore?.length || 0 }} Cores
              </span>
            </div>
            <div class="text-2xl font-bold tracking-tight text-[var(--si-sys-color-text-accent)]">
              {{ formatPct(snapshot.os?.cpuTotalPct) }}
            </div>
            <div class="text-xs text-[var(--si-sys-color-text-secondary)]">
              Load: {{ Number(snapshot.os?.load1 ?? 0).toFixed(2) }} / {{ Number(snapshot.os?.load5 ?? 0).toFixed(2) }}
            </div>
          </div>
        </IxCardContent>
      </IxCard>

      <IxCard class="w-full h-full" :clickable="true" @click="goMonitor">
        <IxCardContent>
          <div class="p-4 w-full flex flex-col justify-between gap-2">
            <div class="flex items-center justify-between gap-2 w-full">
              <span class="text-xs text-[var(--si-sys-color-text-secondary)]">内存与运行时长</span>
              <span class="text-xs text-[var(--si-sys-color-text-secondary)]">
                {{ formatBytes(snapshot.os?.memUsedBytes) }} / {{ formatBytes(snapshot.os?.memTotalBytes) }}
              </span>
            </div>
            <div class="text-2xl font-bold tracking-tight text-[var(--si-sys-color-text-accent)]">
              {{ formatPct(snapshot.os?.memUsedPct) }}
            </div>
            <div class="text-xs text-[var(--si-sys-color-text-secondary)]">
              Uptime: {{ formatUptime(snapshot.os?.uptimeSec) }}
            </div>
          </div>
        </IxCardContent>
      </IxCard>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-12 gap-4">
      <div class="lg:col-span-5 uc-surface flex flex-col gap-3">
        <div class="font-semibold text-sm">硬件设备契约 (Device Contract)</div>
        <template v-if="overview.device?.available">
          <IxKeyValueList :striped="true">
            <IxKeyValue label="Device ID" label-position="left" :value="overview.device.deviceId || '-'" />
            <IxKeyValue label="Target" label-position="left" :value="overview.device.target || '-'" />
            <IxKeyValue label="Runtime ABI" label-position="left" :value="String(overview.device.runtimeAbi ?? '-')" />
            <IxKeyValue label="Contract Ver" label-position="left" :value="String(overview.device.contractVersion ?? '-')" />
            <IxKeyValue label="Max Tasks" label-position="left" :value="String(overview.device.maxTasks ?? '-')" />
            <IxKeyValue label="Trace Sessions" label-position="left" :value="String(overview.device.maxTraceSessions ?? '-')" />
            <IxKeyValue label="Trace Channels" label-position="left" :value="String(overview.device.maxTraceChannels ?? '-')" />
          </IxKeyValueList>

          <div v-if="overview.device.plugins?.length" class="pt-2">
            <div class="text-xs font-semibold text-[var(--si-sys-color-text-secondary)] mb-2">
              已声明驱动插件
            </div>
            <IxDataTable
              :columns="pluginColumns"
              :rows="overview.device.plugins"
              row-key="name"
              empty-text="无驱动插件"
            >
              <template #cell-defaultEnabled="{ row }">
                <IxPill :variant="row.defaultEnabled ? 'success' : 'neutral'">
                  {{ row.defaultEnabled ? '是' : '否' }}
                </IxPill>
              </template>
            </IxDataTable>
          </div>
        </template>
        <IxEmptyState
          v-else
          icon="controller-device"
          header="无此信号 / 未加载设备契约"
          :description="overview.device?.message || ''"
        />
      </div>

      <div class="lg:col-span-7 uc-surface flex flex-col gap-3">
        <div class="font-semibold text-sm">uc_agent 子服务清单</div>
        <IxDataTable
          :columns="serviceColumns"
          :rows="overview.services || []"
          row-key="name"
          empty-text="暂无子服务"
        >
          <template #cell-enabled="{ row }">
            <IxPill :variant="row.enabled ? 'success' : 'neutral'">
              {{ row.enabled ? '已启用' : '未启用' }}
            </IxPill>
          </template>
        </IxDataTable>
      </div>
    </div>
  </div>
</template>

<script setup>
  import { computed, onActivated, onBeforeUnmount, onDeactivated, onMounted, ref } from 'vue'
  import { useRouter } from 'vue-router'
  import {
    IxButton,
    IxCard,
    IxCardContent,
    IxContentHeader,
    IxEmptyState,
    IxKeyValue,
    IxKeyValueList,
    IxPill
  } from '@siemens/ix-vue'
  import IxDataTable from '@/components/ix/IxDataTable.vue'
  import { getControllerOverview, getMonitorSnapshot } from '@/api/controller'
  import {
    formatBytes,
    formatPct,
    formatUptime,
    plcTagType
  } from '@/utils/monitorFormat'

  defineOptions({
    name: 'Dashboard'
  })

  const REFRESH_INTERVAL_MS = 10000

  const pluginColumns = [
    { key: 'name', label: '名称' },
    { key: 'driver', label: '驱动' },
    { key: 'defaultEnabled', label: '默认启用', width: '100px' }
  ]

  const serviceColumns = [
    { key: 'name', label: '服务', width: '140px' },
    { key: 'enabled', label: '状态', width: '96px' },
    { key: 'endpoint', label: '端点 / 配置', minWidth: '150px' },
    { key: 'detail', label: '说明', minWidth: '170px' }
  ]

  const router = useRouter()
  const loading = ref(false)
  const overview = ref({})
  const snapshot = ref({})
  let refreshTimer = null
  let inFlight = false
  let mounted = false

  const agentPillVariant = computed(() => {
    if (overview.value.agentAvailable) return 'success'
    if (overview.value.simulated) return 'warning'
    return 'danger'
  })

  const toIxStatus = (legacyTagType) =>
    legacyTagType === 'info' ? 'information' : legacyTagType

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
