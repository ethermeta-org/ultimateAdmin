package controller

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	gnet "github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/sensors"
)

type OSMetricsSnapshot struct {
	TimestampMs    int64           `json:"timestampMs"`
	CPUTotalPct    float64         `json:"cpuTotalPct"`
	CPUPerCore     []float64       `json:"cpuPerCore"`
	Load1          float64         `json:"load1"`
	Load5          float64         `json:"load5"`
	Load15         float64         `json:"load15"`
	MemTotalBytes  uint64          `json:"memTotalBytes"`
	MemUsedBytes   uint64          `json:"memUsedBytes"`
	MemUsedPct     float64         `json:"memUsedPct"`
	SwapTotalBytes uint64          `json:"swapTotalBytes"`
	SwapUsedBytes  uint64          `json:"swapUsedBytes"`
	SwapUsedPct    float64         `json:"swapUsedPct"`
	UptimeSec      uint64          `json:"uptimeSec"`
	Disks          []DiskMetric    `json:"disks"`
	Net            []NetMetric     `json:"net"`
	Thermals       []ThermalMetric `json:"thermals"`
}

type DiskMetric struct {
	Device      string  `json:"device"`
	MountPoint  string  `json:"mountPoint"`
	FSType      string  `json:"fsType"`
	TotalBytes  uint64  `json:"totalBytes"`
	UsedBytes   uint64  `json:"usedBytes"`
	UsedPercent float64 `json:"usedPercent"`
}

type NetMetric struct {
	Name          string  `json:"name"`
	RxBytesPerSec float64 `json:"rxBytesPerSec"`
	TxBytesPerSec float64 `json:"txBytesPerSec"`
	RxBytesTotal  uint64  `json:"rxBytesTotal"`
	TxBytesTotal  uint64  `json:"txBytesTotal"`
	ErrIn         uint64  `json:"errIn"`
	ErrOut        uint64  `json:"errOut"`
	DropIn        uint64  `json:"dropIn"`
	DropOut       uint64  `json:"dropOut"`
}

type ThermalMetric struct {
	Zone      string  `json:"zone"`
	Type      string  `json:"type"`
	TempC     float64 `json:"tempC"`
	HighC     float64 `json:"highC,omitempty"`
	CriticalC float64 `json:"criticalC,omitempty"`
}

const (
	minPercent         = 0
	maxPercent         = 100
	diskSampleInterval = 15 * time.Second
)

type netBaseline struct {
	rxBytes uint64
	txBytes uint64
	at      time.Time
}

type OSCollector struct {
	mu      sync.Mutex
	prevNet map[string]netBaseline
	// primeCPU tracks whether cpu.Percent(0, true) has established an initial baseline.
	primeCPU    bool
	cachedDisks []DiskMetric
	lastDiskAt  time.Time
}

func NewOSCollector() *OSCollector {
	return &OSCollector{
		prevNet: make(map[string]netBaseline),
	}
}

func (c *OSCollector) Collect() OSMetricsSnapshot {
	now := time.Now()
	snap := OSMetricsSnapshot{
		TimestampMs: now.UnixMilli(),
		CPUPerCore:  []float64{},
		Disks:       []DiskMetric{},
		Net:         []NetMetric{},
		Thermals:    []ThermalMetric{},
	}

	if perCore, err := cpu.Percent(0, true); err == nil && len(perCore) > 0 {
		c.mu.Lock()
		first := !c.primeCPU
		c.primeCPU = true
		c.mu.Unlock()
		if first {
			// Discard the boot-average first reading so live charts start cleanly without a spike.
			snap.CPUPerCore = make([]float64, len(perCore))
		} else {
			snap.CPUPerCore = make([]float64, len(perCore))
			var sum float64
			for i, v := range perCore {
				clamped := clampPct(v)
				snap.CPUPerCore[i] = clamped
				sum += clamped
			}
			snap.CPUTotalPct = sum / float64(len(perCore))
		}
	}

	if avg, err := load.Avg(); err == nil && avg != nil {
		snap.Load1 = avg.Load1
		snap.Load5 = avg.Load5
		snap.Load15 = avg.Load15
	}
	if vm, err := mem.VirtualMemory(); err == nil && vm != nil {
		snap.MemTotalBytes = vm.Total
		snap.MemUsedBytes = vm.Used
		snap.MemUsedPct = clampPct(vm.UsedPercent)
	}
	if sw, err := mem.SwapMemory(); err == nil && sw != nil {
		snap.SwapTotalBytes = sw.Total
		snap.SwapUsedBytes = sw.Used
		snap.SwapUsedPct = clampPct(sw.UsedPercent)
	}
	if up, err := host.Uptime(); err == nil {
		snap.UptimeSec = up
	}

	snap.Disks = c.disksCached(now)
	snap.Net = c.collectNet(now)
	snap.Thermals = collectThermals()
	return snap
}

func (c *OSCollector) disksCached(now time.Time) []DiskMetric {
	c.mu.Lock()
	if c.cachedDisks != nil && now.Sub(c.lastDiskAt) < diskSampleInterval {
		cached := c.cachedDisks
		c.mu.Unlock()
		return cached
	}
	c.mu.Unlock()

	disks := collectDisks()
	c.mu.Lock()
	c.cachedDisks = disks
	c.lastDiskAt = now
	c.mu.Unlock()
	return disks
}

func clampPct(v float64) float64 {
	if v < minPercent {
		return minPercent
	}
	if v > maxPercent {
		return maxPercent
	}
	return v
}

var skipFSTypes = map[string]bool{
	"tmpfs": true, "devtmpfs": true, "squashfs": true,
	"proc": true, "sysfs": true, "cgroup": true, "cgroup2": true,
	"debugfs": true, "tracefs": true, "pstore": true, "bpf": true,
}

func collectDisks() []DiskMetric {
	parts, err := disk.Partitions(false)
	if err != nil {
		return []DiskMetric{}
	}
	seen := make(map[string]bool)
	out := make([]DiskMetric, 0, len(parts))
	for _, p := range parts {
		if skipFSTypes[p.Fstype] || seen[p.Mountpoint] {
			continue
		}
		seen[p.Mountpoint] = true
		u, err := disk.Usage(p.Mountpoint)
		if err != nil || u == nil || u.Total == 0 {
			continue
		}
		out = append(out, DiskMetric{
			Device:      p.Device,
			MountPoint:  p.Mountpoint,
			FSType:      p.Fstype,
			TotalBytes:  u.Total,
			UsedBytes:   u.Used,
			UsedPercent: clampPct(u.UsedPercent),
		})
	}
	return out
}

func (c *OSCollector) collectNet(now time.Time) []NetMetric {
	counters, err := gnet.IOCounters(true)
	if err != nil {
		return []NetMetric{}
	}
	out := make([]NetMetric, 0, len(counters))
	seen := make(map[string]bool, len(counters))
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, io := range counters {
		if io.Name == "lo" {
			continue
		}
		seen[io.Name] = true
		m := NetMetric{
			Name:         io.Name,
			RxBytesTotal: io.BytesRecv,
			TxBytesTotal: io.BytesSent,
			ErrIn:        io.Errin,
			ErrOut:       io.Errout,
			DropIn:       io.Dropin,
			DropOut:      io.Dropout,
		}
		if prev, ok := c.prevNet[io.Name]; ok {
			dt := now.Sub(prev.at).Seconds()
			if dt > 0 {
				if io.BytesRecv >= prev.rxBytes {
					m.RxBytesPerSec = float64(io.BytesRecv-prev.rxBytes) / dt
				}
				if io.BytesSent >= prev.txBytes {
					m.TxBytesPerSec = float64(io.BytesSent-prev.txBytes) / dt
				}
			}
		}
		c.prevNet[io.Name] = netBaseline{
			rxBytes: io.BytesRecv,
			txBytes: io.BytesSent,
			at:      now,
		}
		out = append(out, m)
	}
	for name := range c.prevNet {
		if !seen[name] {
			delete(c.prevNet, name)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func collectThermals() []ThermalMetric {
	return collectThermalsFrom(sensors.SensorsTemperatures)
}

func collectThermalsFrom(readFn func() ([]sensors.TemperatureStat, error)) []ThermalMetric {
	if readFn == nil {
		return []ThermalMetric{}
	}
	stats, err := readFn()
	var warns *sensors.Warnings
	if err != nil && len(stats) == 0 && !errors.As(err, &warns) {
		return []ThermalMetric{}
	}
	return mapThermalStats(stats)
}

func mapThermalStats(stats []sensors.TemperatureStat) []ThermalMetric {
	if len(stats) == 0 {
		return []ThermalMetric{}
	}
	type item struct {
		key      string
		tempC    float64
		high     float64
		critical float64
	}
	valid := make([]item, 0, len(stats))
	for _, st := range stats {
		if !isFiniteFloat(st.Temperature) {
			continue
		}
		key := strings.TrimSpace(st.SensorKey)
		if key == "" {
			key = "sensor"
		}
		var high, crit float64
		if isFiniteFloat(st.High) {
			high = st.High
		}
		if isFiniteFloat(st.Critical) {
			crit = st.Critical
		}
		valid = append(valid, item{
			key:      key,
			tempC:    st.Temperature,
			high:     high,
			critical: crit,
		})
	}
	if len(valid) == 0 {
		return []ThermalMetric{}
	}
	sort.SliceStable(valid, func(i, j int) bool {
		return valid[i].key < valid[j].key
	})
	out := make([]ThermalMetric, 0, len(valid))
	counts := make(map[string]int, len(valid))
	for _, it := range valid {
		counts[it.key]++
		zone := it.key
		if counts[it.key] > 1 {
			zone = fmt.Sprintf("%s#%d", it.key, counts[it.key])
		}
		out = append(out, ThermalMetric{
			Zone:      zone,
			Type:      it.key,
			TempC:     it.tempC,
			HighC:     it.high,
			CriticalC: it.critical,
		})
	}
	return out
}

func isFiniteFloat(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
