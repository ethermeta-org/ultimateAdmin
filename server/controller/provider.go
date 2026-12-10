package controller

import (
	"context"
	"os"
	"runtime"
	"time"
)

// ControllerProvider exposes NRT controller read-only snapshots to the admin portal.
type ControllerProvider interface {
	GetOverview(ctx context.Context) (OverviewSnapshot, error)
	GetRuntimeMetrics(ctx context.Context) (RuntimeMetricsSnapshot, error)
}

type OverviewSnapshot struct {
	TimestampMs     int64              `json:"timestampMs"`
	AgentAvailable  bool               `json:"agentAvailable"`
	Simulated       bool               `json:"simulated"`
	NodeName        string             `json:"nodeName"`
	Hostname        string             `json:"hostname"`
	AgentVersion    string             `json:"agentVersion"`
	AgentCommit     string             `json:"agentCommit"`
	AgentBranch     string             `json:"agentBranch"`
	AgentBuildTime  string             `json:"agentBuildTime"`
	AgentBuildID    string             `json:"agentBuildId"`
	APIVersion      string             `json:"apiVersion"`
	Capabilities    []string           `json:"capabilities"`
	TLSEnabled      bool               `json:"tlsEnabled"`
	StartTimeUnixMs int64              `json:"startTimeUnixMs"`
	Device          *DeviceContractDTO `json:"device"`
	Services        []ServiceStatus    `json:"services"`
	PlcSummary      PlcSummary         `json:"plcSummary"`
	EcatSummary     EcatSummary        `json:"ecatSummary"`
}

type DevicePluginDTO struct {
	Name           string `json:"name"`
	Driver         string `json:"driver"`
	DefaultEnabled bool   `json:"defaultEnabled"`
}

type DeviceContractDTO struct {
	Available        bool              `json:"available"`
	Message          string            `json:"message,omitempty"`
	DeviceID         string            `json:"deviceId"`
	Target           string            `json:"target"`
	RuntimeABI       uint32            `json:"runtimeAbi"`
	ContractVersion  uint32            `json:"contractVersion"`
	MaxTasks         uint32            `json:"maxTasks"`
	MaxTraceSessions uint32            `json:"maxTraceSessions"`
	MaxTraceChannels uint32            `json:"maxTraceChannels"`
	TaskKinds        []string          `json:"taskKinds"`
	Plugins          []DevicePluginDTO `json:"plugins"`
}

type ServiceStatus struct {
	Name     string `json:"name"`
	Enabled  bool   `json:"enabled"`
	Endpoint string `json:"endpoint,omitempty"`
	Detail   string `json:"detail,omitempty"`
}

type PlcSummary struct {
	Available      bool   `json:"available"`
	State          string `json:"state"`
	ProgramBuildID string `json:"programBuildId"`
	CycleCount     uint64 `json:"cycleCount"`
	OverrunCount   uint64 `json:"overrunCount"`
	RetainMismatch bool   `json:"retainMismatch"`
	Message        string `json:"message,omitempty"`
}

type EcatSummary struct {
	Available  bool   `json:"available"`
	Online     bool   `json:"online"`
	AlState    string `json:"alState"`
	SlaveCount uint32 `json:"slaveCount"`
	Message    string `json:"message,omitempty"`
}

type RuntimeMetricsSnapshot struct {
	TimestampMs    int64           `json:"timestampMs"`
	AgentAvailable bool            `json:"agentAvailable"`
	Simulated      bool            `json:"simulated"`
	Ecat           EcatMetrics     `json:"ecat"`
	Plc            PlcMetrics      `json:"plc"`
	Uap            []UapLinkMetric `json:"uap"`
	AgentStats     AgentStats      `json:"agentStats"`
}

type EcatMetrics struct {
	Available            bool              `json:"available"`
	Online               bool              `json:"online"`
	Offline              bool              `json:"offline"`
	Stale                bool              `json:"stale"`
	Simulated            bool              `json:"simulated"`
	AlState              string            `json:"alState"`
	Message              string            `json:"message,omitempty"`
	CycleCount           uint64            `json:"cycleCount"`
	SlaveCount           uint32            `json:"slaveCount"`
	SlavesResponding     uint32            `json:"slavesResponding"`
	ConfiguredSlaveCount uint32            `json:"configuredSlaveCount"`
	LinkUp               uint32            `json:"linkUp"`
	Wkc                  uint32            `json:"wkc"`
	WkcExpected          uint32            `json:"wkcExpected"`
	WkcErrorCount        uint32            `json:"wkcErrorCount"`
	PllErrNs             int32             `json:"pllErrNs"`
	PllErrMaxNs          int32             `json:"pllErrMaxNs"`
	DcPhased             uint32            `json:"dcPhased"`
	DcLostLockCount      uint32            `json:"dcLostLockCount"`
	RecoveryStateName    string            `json:"recoveryStateName"`
	Slaves               []EcatSlaveMetric `json:"slaves"`
}

type EcatSlaveMetric struct {
	Position     uint32 `json:"position"`
	Online       uint32 `json:"online"`
	Operational  uint32 `json:"operational"`
	AlState      uint32 `json:"alState"`
	AlStatusCode uint32 `json:"alStatusCode"`
	AlStatusName string `json:"alStatusName"`
	EmcyCount    uint32 `json:"emcyCount"`
	EmcyLastCode uint32 `json:"emcyLastCode"`
	EmcyName     string `json:"emcyName"`
	DiagMsgCount uint32 `json:"diagMsgCount"`
}

type PlcMetrics struct {
	Available      bool            `json:"available"`
	State          string          `json:"state"`
	ProgramBuildID string          `json:"programBuildId"`
	CycleCount     uint64          `json:"cycleCount"`
	OverrunCount   uint64          `json:"overrunCount"`
	RetainMismatch bool            `json:"retainMismatch"`
	Message        string          `json:"message,omitempty"`
	Tasks          []PlcTaskMetric `json:"tasks"`
}

type PlcTaskMetric struct {
	Name           string `json:"name"`
	IntervalNs     uint64 `json:"intervalNs"`
	CycleCount     uint64 `json:"cycleCount"`
	OverrunCount   uint64 `json:"overrunCount"`
	LastExecNs     uint64 `json:"lastExecNs"`
	MinExecNs      uint64 `json:"minExecNs"`
	AvgExecNs      uint64 `json:"avgExecNs"`
	MaxExecNs      uint64 `json:"maxExecNs"`
	HasExecStats   bool   `json:"hasExecStats"`
	MinJitterNs    int64  `json:"minJitterNs"`
	MaxJitterNs    int64  `json:"maxJitterNs"`
	HasJitterStats bool   `json:"hasJitterStats"`
	WatchdogCount  uint64 `json:"watchdogCount"`
}

type UapLinkMetric struct {
	Ref       string `json:"ref"`
	State     string `json:"state"`
	LastRxMs  int64  `json:"lastRxMs"`
	ConfRev   uint32 `json:"confRev"`
	RxTotal   uint64 `json:"rxTotal"`
	RxDropped uint64 `json:"rxDropped"`
	TxTotal   uint64 `json:"txTotal"`
	TxDropped uint64 `json:"txDropped"`
	TopDrop   string `json:"topDrop"`
}

type AgentStats struct {
	MgmtStreamActive   uint32 `json:"mgmtStreamActive"`
	MailboxSdoInFlight uint32 `json:"mailboxSdoInFlight"`
	MailboxSdoWaiters  uint32 `json:"mailboxSdoWaiters"`
}

// MockProvider serves standalone dev mode when no uc_agent host is attached.
type MockProvider struct {
	NodeName  string
	StartedAt time.Time
}

func NewMockProvider(nodeName string) *MockProvider {
	if nodeName == "" {
		nodeName = "standalone-dev"
	}
	return &MockProvider{
		NodeName:  nodeName,
		StartedAt: time.Now(),
	}
}

func (m *MockProvider) GetOverview(_ context.Context) (OverviewSnapshot, error) {
	host, _ := os.Hostname()
	return OverviewSnapshot{
		TimestampMs:     time.Now().UnixMilli(),
		AgentAvailable:  false,
		Simulated:       true,
		NodeName:        m.NodeName,
		Hostname:        host,
		AgentVersion:    "standalone",
		AgentBuildID:    "mock",
		APIVersion:      "1.0.0",
		Capabilities:    []string{"admin"},
		StartTimeUnixMs: m.StartedAt.UnixMilli(),
		Device: &DeviceContractDTO{
			Available: false,
			Message:   "standalone mode (no uc_agent runtime attached)",
			Target:    runtime.GOOS + "/" + runtime.GOARCH,
		},
		Services: []ServiceStatus{
			{Name: "admin", Enabled: true, Detail: "standalone mode"},
		},
		PlcSummary: PlcSummary{
			Available: false,
			State:     "OFFLINE",
			Message:   "standalone mode",
		},
		EcatSummary: EcatSummary{
			Available: false,
			Online:    false,
			AlState:   "OFFLINE",
			Message:   "standalone mode",
		},
	}, nil
}

func (m *MockProvider) GetRuntimeMetrics(_ context.Context) (RuntimeMetricsSnapshot, error) {
	return RuntimeMetricsSnapshot{
		TimestampMs:    time.Now().UnixMilli(),
		AgentAvailable: false,
		Simulated:      true,
		Ecat: EcatMetrics{
			Available: false,
			Offline:   true,
			Simulated: true,
			AlState:   "OFFLINE",
			Message:   "standalone mode",
		},
		Plc: PlcMetrics{
			Available: false,
			State:     "OFFLINE",
			Message:   "standalone mode",
		},
	}, nil
}
