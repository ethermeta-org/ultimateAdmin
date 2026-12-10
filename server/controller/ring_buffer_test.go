package controller

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRingBufferWrapWindowAndDownsample(t *testing.T) {
	rb := NewRingBuffer(5)
	base := time.Unix(1700000000, 0).UnixMilli()
	for i := 0; i < 8; i++ {
		rb.Push(MonitorSample{
			TimestampMs: base + int64(i)*1000,
			OS:          OSMetricsSnapshot{CPUTotalPct: float64(i)},
		})
	}

	latest, ok := rb.Latest()
	if !ok || latest.OS.CPUTotalPct != 7 {
		t.Fatalf("latest=%+v ok=%v, want CPUTotalPct=7", latest.OS.CPUTotalPct, ok)
	}

	// Trailing 2s window from t=7s -> t=5,6,7s
	win := rb.History(2*time.Second, 0)
	if len(win) != 3 || win[0].OS.CPUTotalPct != 5 || win[2].OS.CPUTotalPct != 7 {
		t.Fatalf("window got len=%d values=%v", len(win), win)
	}

	// Downsample 5 buffered points to 3 preserving first and last
	ds := rb.History(10*time.Second, 3)
	if len(ds) != 3 || ds[0].OS.CPUTotalPct != 3 || ds[2].OS.CPUTotalPct != 7 {
		t.Fatalf("downsample got len=%d first=%.0f last=%.0f", len(ds), ds[0].OS.CPUTotalPct, ds[2].OS.CPUTotalPct)
	}

	// Trailing window near Unix epoch 0 (board booted before NTP sync).
	epochRB := NewRingBuffer(10)
	for i := 0; i < 6; i++ {
		epochRB.Push(MonitorSample{
			TimestampMs: int64(i) * 1000,
			OS:          OSMetricsSnapshot{CPUTotalPct: float64(i)},
		})
	}
	epochWin := epochRB.History(2*time.Second, 0)
	if len(epochWin) != 3 || epochWin[0].TimestampMs != 3000 || epochWin[2].TimestampMs != 5000 {
		t.Fatalf("epoch window failed: %+v", epochWin)
	}
}

func TestCollectThermalsFromSysfs(t *testing.T) {
	dir := t.TempDir()
	z0 := filepath.Join(dir, "class", "thermal", "thermal_zone0")
	z1 := filepath.Join(dir, "class", "thermal", "thermal_zone1")
	_ = os.MkdirAll(z0, 0o755)
	_ = os.MkdirAll(z1, 0o755)
	_ = os.WriteFile(filepath.Join(z0, "type"), []byte("soc-thermal\n"), 0o644)
	_ = os.WriteFile(filepath.Join(z0, "temp"), []byte("42500\n"), 0o644)
	_ = os.WriteFile(filepath.Join(z1, "type"), []byte("bad-zone\n"), 0o644)
	_ = os.WriteFile(filepath.Join(z1, "temp"), []byte("not-a-number\n"), 0o644)

	t.Setenv("HOST_SYS", dir)
	thermals := collectThermals()
	if len(thermals) != 1 || thermals[0].Type != "soc-thermal" || thermals[0].TempC != 42.5 {
		t.Fatalf("unexpected thermals: %+v", thermals)
	}
}
