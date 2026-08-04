//go:build darwin

package hw

import (
	"os/exec"
	"regexp"
	"strings"
)

func collectDrives() []Drive {
	out, err := exec.Command("system_profiler", "SPStorageDataType", "-detailLevel", "mini").Output()
	if err != nil {
		return collectDrivesNVMeFallback()
	}

	text := string(out)
	// Split into device blocks by top-level entries (4-space indent name:).
	blockRe := regexp.MustCompile(`(?m)^ {4}([^:\n]+):\n((?: {6,}.*\n)*)`)
	matches := blockRe.FindAllStringSubmatch(text, -1)

	drives := make([]Drive, 0, len(matches))
	seen := map[string]bool{}

	for _, m := range matches {
		name := strings.TrimSpace(m[1])
		body := m[2]
		if name == "" {
			continue
		}

		medium := findField(body, "Medium Type")
		protocol := findField(body, "Protocol")
		capacity := findField(body, "Capacity")
		deviceName := findField(body, "Device Name")

		kind := macMediumToKind(medium, protocol, name+" "+deviceName)
		if kind == "" {
			continue
		}

		size := parseMacCapacity(capacity)
		if size == "" {
			continue
		}

		model := cleanModelName(firstNonEmpty(deviceName, name))

		key := kind + "|" + model + "|" + size
		if seen[key] {
			continue
		}
		seen[key] = true

		d := Drive{
			Kind:  kind,
			Model: model,
			Size:  size,
		}
		d.Label = formatDriveLabel(d)
		drives = append(drives, d)
	}

	if len(drives) == 0 {
		return collectDrivesNVMeFallback()
	}
	return drives
}

func collectDrivesNVMeFallback() []Drive {
	out, err := exec.Command("system_profiler", "SPNVMeDataType", "-detailLevel", "mini").Output()
	if err != nil {
		return nil
	}
	text := string(out)
	modelRe := regexp.MustCompile(`(?m)^\s+Model Number:\s*(.+)$`)
	sizeRe := regexp.MustCompile(`(?m)^\s+Capacity:\s*(.+)$`)
	models := modelRe.FindAllStringSubmatch(text, -1)
	sizes := sizeRe.FindAllStringSubmatch(text, -1)

	drives := make([]Drive, 0, len(models))
	for i, m := range models {
		model := cleanModelName(m[1])
		size := ""
		if i < len(sizes) {
			size = parseMacCapacity(sizes[i][1])
		}
		d := Drive{
			Kind:  "SSD",
			Model: model,
			Size:  size,
		}
		d.Label = formatDriveLabel(d)
		drives = append(drives, d)
	}
	return drives
}

func findField(body, key string) string {
	re := regexp.MustCompile(`(?m)^\s+` + regexp.QuoteMeta(key) + `:\s*(.+)$`)
	m := re.FindStringSubmatch(body)
	if len(m) < 2 {
		return ""
	}
	return strings.TrimSpace(m[1])
}

func macMediumToKind(medium, protocol, blob string) string {
	m := strings.ToLower(medium + " " + protocol + " " + blob)
	if strings.Contains(m, "ssd") || strings.Contains(m, "nvme") || strings.Contains(m, "solid state") {
		return "SSD"
	}
	if strings.Contains(m, "hdd") || strings.Contains(m, "rotational") || strings.Contains(m, "hard disk") {
		return "HDD"
	}
	return ""
}

func parseMacCapacity(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	// "500.28 GB (500277790720 bytes)" → prefer binary-ish marketing size from bytes if present.
	reBytes := regexp.MustCompile(`(?i)\((\d+)\s*bytes\)`)
	if m := reBytes.FindStringSubmatch(s); len(m) == 2 {
		var n uint64
		for _, c := range m[1] {
			if c < '0' || c > '9' {
				continue
			}
			n = n*10 + uint64(c-'0')
		}
		if n > 0 {
			return formatBytes(n)
		}
	}
	reHead := regexp.MustCompile(`(?i)^([\d.]+)\s*(TB|GB|MB)`)
	if m := reHead.FindStringSubmatch(s); len(m) == 3 {
		return m[1] + " " + strings.ToUpper(m[2])
	}
	return ""
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
