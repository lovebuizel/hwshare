//go:build darwin

package hw

import (
	"os/exec"
	"regexp"
	"strings"
)

func collectGPUs() []string {
	out, err := exec.Command("system_profiler", "SPDisplaysDataType", "-detailLevel", "mini").Output()
	if err != nil {
		return nil
	}

	re := regexp.MustCompile(`(?m)^\s{4}(.+?):$`)
	matches := re.FindAllStringSubmatch(string(out), -1)

	var names []string
	seen := map[string]bool{}
	for _, m := range matches {
		name := strings.TrimSpace(m[1])
		if name == "" || isSkipMacDisplaySection(name) {
			continue
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		names = append(names, name)
	}

	if len(names) == 0 {
		chipRe := regexp.MustCompile(`(?m)^\s+Chipset Model:\s*(.+)$`)
		for _, m := range chipRe.FindAllStringSubmatch(string(out), -1) {
			name := strings.TrimSpace(m[1])
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			names = append(names, name)
		}
	}

	return names
}

func isSkipMacDisplaySection(name string) bool {
	lower := strings.ToLower(name)
	skip := []string{"displays:", "graphics/displays", "spdisplaysdata"}
	for _, s := range skip {
		if strings.Contains(lower, s) {
			return true
		}
	}
	if strings.EqualFold(name, "Displays") || strings.EqualFold(name, "Graphics/Displays") {
		return true
	}
	return false
}
