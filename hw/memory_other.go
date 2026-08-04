//go:build !windows && !darwin

package hw

import "github.com/shirou/gopsutil/v4/mem"

func collectMemoryModules() []MemoryModule {
	return nil
}

func collectDrives() []Drive {
	return nil
}

func fallbackTotalRAM() string {
	vm, err := mem.VirtualMemory()
	if err != nil {
		return "—"
	}
	return formatBytes(vm.Total)
}
