//go:build darwin

package hw

import (
	"os/exec"
	"regexp"
	"strings"
)

func collectBoard() string {
	out, err := exec.Command("sysctl", "-n", "hw.model").Output()
	model := strings.TrimSpace(string(out))
	if err == nil && model != "" {
		pretty := macModelName()
		if pretty != "" {
			return pretty + " (" + model + ")"
		}
		return model
	}

	pretty := macModelName()
	if pretty != "" {
		return pretty
	}
	return "—"
}

func macModelName() string {
	out, err := exec.Command("system_profiler", "SPHardwareDataType", "-detailLevel", "mini").Output()
	if err != nil {
		return ""
	}
	re := regexp.MustCompile(`(?m)^\s+Model Name:\s*(.+)$`)
	m := re.FindStringSubmatch(string(out))
	if len(m) < 2 {
		return ""
	}
	return strings.TrimSpace(m[1])
}
