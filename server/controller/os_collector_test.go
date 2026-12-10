package controller

import (
	"errors"
	"math"
	"testing"

	"github.com/shirou/gopsutil/v4/sensors"
)

func TestMapThermalStats(t *testing.T) {
	if got := mapThermalStats(nil); got == nil || len(got) != 0 {
		t.Fatalf("expected non-nil empty slice for nil input, got %#v", got)
	}

	got := mapThermalStats([]sensors.TemperatureStat{
		{SensorKey: "acpitz", Temperature: 45.5, High: 95, Critical: 105},
		{SensorKey: "bad_nan", Temperature: math.NaN()},
		{SensorKey: "bad_inf", Temperature: math.Inf(1)},
		{SensorKey: "acpitz", Temperature: 48.0},
		{SensorKey: "  coretemp_core_0 ", Temperature: 52.25, High: math.Inf(-1), Critical: 100},
		{SensorKey: "", Temperature: 31.0},
	})
	if len(got) != 4 {
		t.Fatalf("expected 4 valid sensors, got %d: %+v", len(got), got)
	}

	// Deterministic lexical order: acpitz, acpitz#2, coretemp_core_0, sensor
	if got[0].Zone != "acpitz" || got[0].Type != "acpitz" || got[0].TempC != 45.5 || got[0].HighC != 95 || got[0].CriticalC != 105 {
		t.Fatalf("unexpected item[0]: %+v", got[0])
	}
	if got[1].Zone != "acpitz#2" || got[1].Type != "acpitz" || got[1].TempC != 48.0 {
		t.Fatalf("unexpected item[1]: %+v", got[1])
	}
	if got[2].Zone != "coretemp_core_0" || got[2].Type != "coretemp_core_0" || got[2].HighC != 0 || got[2].CriticalC != 100 {
		t.Fatalf("unexpected item[2]: %+v", got[2])
	}
	if got[3].Zone != "sensor" || got[3].Type != "sensor" || got[3].TempC != 31.0 {
		t.Fatalf("unexpected item[3]: %+v", got[3])
	}
}

func TestCollectThermalsFromWarningsAndError(t *testing.T) {
	got := collectThermalsFrom(func() ([]sensors.TemperatureStat, error) {
		var w sensors.Warnings
		w.Add(errors.New("permission denied on sensor"))
		return []sensors.TemperatureStat{
			{SensorKey: "soc_thermal", Temperature: 41.2},
		}, w.Reference()
	})
	if len(got) != 1 || got[0].Zone != "soc_thermal" || got[0].TempC != 41.2 {
		t.Fatalf("expected partial readings preserved alongside Warnings, got %+v", got)
	}

	hardErr := collectThermalsFrom(func() ([]sensors.TemperatureStat, error) {
		return nil, errors.New("hard read failure")
	})
	if hardErr == nil || len(hardErr) != 0 {
		t.Fatalf("expected non-nil empty slice on hard error, got %#v", hardErr)
	}
}

func TestOSCollectorCollect(t *testing.T) {
	c := NewOSCollector()
	_ = c.Collect()
	snap := c.Collect()

	if snap.TimestampMs <= 0 {
		t.Fatalf("expected positive TimestampMs, got %d", snap.TimestampMs)
	}
	if snap.Disks == nil || snap.Net == nil || snap.Thermals == nil {
		t.Fatalf("expected non-nil Disks/Net/Thermals slices, got %+v", snap)
	}
	if snap.CPUTotalPct < 0 || snap.CPUTotalPct > 100 {
		t.Fatalf("CPUTotalPct out of range: %v", snap.CPUTotalPct)
	}
}
