//go:build darwin

package hw

import (
	"os/exec"
	"regexp"
	"strings"

	"github.com/shirou/gopsutil/v4/mem"
)

func collectMemoryModules() []MemoryModule {
	out, err := exec.Command("system_profiler", "SPMemoryDataType", "-detailLevel", "mini").Output()
	if err != nil {
		return nil
	}
	text := string(out)

	// Modern Apple Silicon often reports a single "Memory:" bank summary.
	sizeRe := regexp.MustCompile(`(?m)^\s+Size:\s*(.+)$`)
	typeRe := regexp.MustCompile(`(?m)^\s+Type:\s*(.+)$`)
	manuRe := regexp.MustCompile(`(?m)^\s+Manufacturer:\s*(.+)$`)
	speedRe := regexp.MustCompile(`(?m)^\s+Speed:\s*(.+)$`)

	sizes := sizeRe.FindAllStringSubmatch(text, -1)
	if len(sizes) == 0 {
		return nil
	}

	types := typeRe.FindAllStringSubmatch(text, -1)
	manus := manuRe.FindAllStringSubmatch(text, -1)
	speeds := speedRe.FindAllStringSubmatch(text, -1)

	modules := make([]MemoryModule, 0, len(sizes))
	for i, m := range sizes {
		sizeRaw := strings.TrimSpace(m[1])
		if sizeRaw == "" || strings.EqualFold(sizeRaw, "Empty") {
			continue
		}
		size := normalizeMacSize(sizeRaw)
		brand := ""
		if i < len(manus) {
			brand = scrubPlaceholder(manus[i][1])
		}
		mod := MemoryModule{Brand: brand, Size: size}
		if i < len(types) {
			t := strings.TrimSpace(types[i][1])
			if t != "" && !strings.EqualFold(t, "Empty") {
				mod.Type = normalizeMacMemoryType(t)
			}
		}
		if i < len(speeds) {
			sp := strings.TrimSpace(speeds[i][1])
			if sp != "" && !strings.EqualFold(sp, "Empty") {
				mod.Speed = sp
			}
		}
		modules = append(modules, mod)
	}
	return modules
}

func normalizeMacMemoryType(s string) string {
	s = strings.TrimSpace(s)
	upper := strings.ToUpper(strings.ReplaceAll(s, " ", ""))
	switch {
	case strings.Contains(upper, "LPDDR5"):
		return "LPDDR5"
	case strings.Contains(upper, "LPDDR4"):
		return "LPDDR4"
	case strings.Contains(upper, "LPDDR3"):
		return "LPDDR3"
	case strings.Contains(upper, "DDR5"):
		return "DDR5"
	case strings.Contains(upper, "DDR4"):
		return "DDR4"
	case strings.Contains(upper, "DDR3"):
		return "DDR3"
	default:
		return s
	}
}

func normalizeMacSize(s string) string {
	s = strings.TrimSpace(s)
	// "32 GB" already fine; ensure single spacing.
	return strings.Join(strings.Fields(s), " ")
}

func fallbackTotalRAM() string {
	vm, err := mem.VirtualMemory()
	if err != nil {
		return "—"
	}
	return formatBytes(vm.Total)
}
