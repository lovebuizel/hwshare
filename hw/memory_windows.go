//go:build windows

package hw

import (
	"fmt"
	"strings"

	"github.com/shirou/gopsutil/v4/mem"
	"github.com/yusufpapurcu/wmi"
)

type win32PhysicalMemory struct {
	Manufacturer         string
	PartNumber           string
	Capacity             uint64
	ConfiguredClockSpeed uint32
	Speed                uint32
	SMBIOSMemoryType     uint16
}

func collectMemoryModules() []MemoryModule {
	var rows []win32PhysicalMemory
	err := wmi.Query(
		"SELECT Manufacturer, PartNumber, Capacity, ConfiguredClockSpeed, Speed, SMBIOSMemoryType FROM Win32_PhysicalMemory",
		&rows,
	)
	if len(rows) == 0 {
		_ = err
		return nil
	}

	modules := make([]MemoryModule, 0, len(rows))
	for _, r := range rows {
		if r.Capacity == 0 {
			continue
		}
		speed := r.ConfiguredClockSpeed
		if speed == 0 {
			speed = r.Speed
		}

		brand := scrubPlaceholder(r.Manufacturer)

		m := MemoryModule{
			Brand: brand,
			Part:  strings.TrimSpace(r.PartNumber),
			Type:  smbiosMemoryTypeName(r.SMBIOSMemoryType),
			Size:  formatBytes(r.Capacity),
		}
		if speed > 0 {
			m.Speed = fmt.Sprintf("%d MHz", speed)
		}
		modules = append(modules, m)
	}
	return modules
}

// SMBIOS Memory Device Type (DSP0134).
func smbiosMemoryTypeName(t uint16) string {
	switch t {
	case 20:
		return "DDR"
	case 21:
		return "DDR2"
	case 24:
		return "DDR3"
	case 26:
		return "DDR4"
	case 27:
		return "LPDDR"
	case 28:
		return "LPDDR2"
	case 29:
		return "LPDDR3"
	case 30:
		return "LPDDR4"
	case 34:
		return "DDR5"
	case 35:
		return "LPDDR5"
	default:
		return ""
	}
}

func fallbackTotalRAM() string {
	vm, err := mem.VirtualMemory()
	if err != nil {
		return "—"
	}
	return formatBytes(vm.Total)
}
