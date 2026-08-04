//go:build windows

package hw

import (
	"strings"

	"github.com/yusufpapurcu/wmi"
)

type win32VideoController struct {
	Name           string
	PNPDeviceID    string
	VideoProcessor string
}

func collectGPUs() []string {
	var controllers []win32VideoController
	err := wmi.Query("SELECT Name, PNPDeviceID, VideoProcessor FROM Win32_VideoController", &controllers)
	// Some WMI drivers return a non-nil error while still populating results;
	// prefer usable rows over treating the whole query as failed.
	if len(controllers) == 0 {
		_ = err
		return nil
	}

	var discrete, integrated []string
	seen := map[string]bool{}
	for _, c := range controllers {
		name := strings.TrimSpace(c.Name)
		if name == "" || isVirtualGPU(name) {
			continue
		}
		cleaned := cleanGPUName(name)
		if cleaned == "" || seen[cleaned] {
			continue
		}
		seen[cleaned] = true
		if isIntegratedGPU(cleaned) {
			integrated = append(integrated, cleaned)
		} else {
			discrete = append(discrete, cleaned)
		}
	}

	// Prefer discrete GPUs for sharing; iGPU only when no dedicated card exists.
	if len(discrete) > 0 {
		return discrete
	}
	return integrated
}

func isIntegratedGPU(name string) bool {
	lower := strings.ToLower(name)
	markers := []string{
		"radeon graphics", // AMD CPU iGPU, not a discrete Radeon RX card
		"radeon(tm) graphics",
		"graphics (radeon",
		"uhd graphics",
		"hd graphics",
		"iris xe",
		"iris plus",
		"iris graphics",
		"intel graphics",
		"amd radeon(tm) graphics",
	}
	for _, m := range markers {
		if strings.Contains(lower, m) {
			return true
		}
	}
	// Exact-ish AMD iGPU marketing name.
	if strings.HasPrefix(lower, "amd radeon graphics") || lower == "radeon graphics" {
		return true
	}
	return false
}

func isVirtualGPU(name string) bool {
	lower := strings.ToLower(name)
	virtuals := []string{
		"microsoft basic render",
		"microsoft basic display",
		"remote desktop",
		"virtualbox",
		"vmware",
		"hyper-v",
		"parsec virtual",
		"vnc",
		"teamviewer",
		"citrix indirect",
		"indirect display",
	}
	for _, v := range virtuals {
		if strings.Contains(lower, v) {
			return true
		}
	}
	// Generic "virtual" / "remote" display adapters (but not e.g. product codenames).
	if strings.Contains(lower, "virtual") && (strings.Contains(lower, "display") ||
		strings.Contains(lower, "adapter") ||
		strings.Contains(lower, "gpu") ||
		strings.Contains(lower, "video")) {
		return true
	}
	return false
}

func cleanGPUName(name string) string {
	replacer := strings.NewReplacer(
		"(R)", "",
		"(TM)", "",
		"  ", " ",
	)
	return strings.Join(strings.Fields(replacer.Replace(name)), " ")
}
