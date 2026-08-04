package hw

import (
	"fmt"
	"math"
	"regexp"
	"runtime"
	"strings"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/host"
)

// MemoryModule is one physical RAM stick.
type MemoryModule struct {
	Brand string `json:"brand"`
	Part  string `json:"part,omitempty"`
	Type  string `json:"type,omitempty"` // DDR4 / DDR5 / LPDDR5 ...
	Size  string `json:"size"`
	Speed string `json:"speed,omitempty"`
}

// Drive is one physical disk (SSD or HDD).
type Drive struct {
	Kind  string `json:"kind"`  // SSD | HDD
	Brand string `json:"brand"`
	Model string `json:"model"`
	Size  string `json:"size"`
	Label string `json:"label"` // ready-to-show "Samsung 990 PRO 2 TB"
}

// Info is a concise snapshot of machine hardware.
type Info struct {
	CPU      string         `json:"cpu"`
	GPUs     []string       `json:"gpus"`
	RAM      string         `json:"ram"`
	Modules  []MemoryModule `json:"modules"`
	Drives   []Drive        `json:"drives"`
	OS       string         `json:"os"`
	Board    string         `json:"board"`
	Hostname string         `json:"hostname"`
}

// Collect gathers a simple hardware summary for sharing.
func Collect() Info {
	modules := collectMemoryModules()
	drives := collectDrives()

	return Info{
		CPU:      collectCPU(),
		GPUs:     collectGPUs(),
		RAM:      summarizeRAM(modules),
		Modules:  modules,
		Drives:   drives,
		OS:       collectOS(),
		Board:    collectBoard(),
		Hostname: collectHostname(),
	}
}

// ShareText formats info as plain text for clipboard / chat.
func (i Info) ShareText() string {
	var b strings.Builder
	b.WriteString("hwshare\n")
	b.WriteString("────────\n")
	writeLine(&b, "CPU", i.CPU)
	if i.Board != "" && i.Board != "—" {
		writeLine(&b, "Board", i.Board)
	}
	writeGPUs(&b, i.GPUs)

	writeRAM(&b, i.RAM, i.Modules)
	writeDrives(&b, i.Drives)

	writeLine(&b, "OS", i.OS)
	return b.String()
}

func writeLine(b *strings.Builder, label, value string) {
	if value == "" {
		value = "—"
	}
	fmt.Fprintf(b, "%-8s %s\n", label, value)
}

func writeCont(b *strings.Builder, value string) {
	fmt.Fprintf(b, "%-8s %s\n", "", value)
}

func writeGPUs(b *strings.Builder, gpus []string) {
	if len(gpus) == 0 {
		writeLine(b, "GPU", "—")
		return
	}
	for i, name := range gpus {
		if i == 0 {
			writeLine(b, "GPU", name)
		} else {
			writeCont(b, name)
		}
	}
}

func writeRAM(b *strings.Builder, summary string, modules []MemoryModule) {
	if summary == "" {
		summary = "—"
	}
	writeLine(b, "RAM", summary)

	if len(modules) == 0 {
		return
	}

	// Collapse identical sticks: 2× Kingston 32 GB
	if line, ok := collapseIdenticalModules(modules); ok {
		writeCont(b, line)
		return
	}
	for _, m := range modules {
		writeCont(b, formatModuleLine(m))
	}
}

func writeDrives(b *strings.Builder, drives []Drive) {
	ssds := filterDrives(drives, "SSD")
	hdds := filterDrives(drives, "HDD")

	if len(ssds) == 0 && len(hdds) == 0 {
		writeLine(b, "SSD", "—")
		writeLine(b, "HDD", "—")
		return
	}

	if len(ssds) == 0 {
		writeLine(b, "SSD", "—")
	} else {
		for i, d := range ssds {
			label := d.Label
			if label == "" {
				label = formatDriveLabel(d)
			}
			if i == 0 {
				writeLine(b, "SSD", label)
			} else {
				writeCont(b, label)
			}
		}
	}

	if len(hdds) == 0 {
		writeLine(b, "HDD", "—")
	} else {
		for i, d := range hdds {
			label := d.Label
			if label == "" {
				label = formatDriveLabel(d)
			}
			if i == 0 {
				writeLine(b, "HDD", label)
			} else {
				writeCont(b, label)
			}
		}
	}
}

func filterDrives(drives []Drive, kind string) []Drive {
	var out []Drive
	for _, d := range drives {
		if d.Kind == kind {
			out = append(out, d)
		}
	}
	return out
}

func formatModuleLine(m MemoryModule) string {
	parts := make([]string, 0, 5)
	if m.Brand != "" {
		parts = append(parts, m.Brand)
	}
	if m.Part != "" {
		parts = append(parts, m.Part)
	}
	if m.Type != "" {
		parts = append(parts, m.Type)
	}
	if m.Size != "" {
		parts = append(parts, m.Size)
	}
	if m.Speed != "" {
		parts = append(parts, m.Speed)
	}
	if len(parts) == 0 {
		return "—"
	}
	return strings.Join(parts, " ")
}

func collapseIdenticalModules(modules []MemoryModule) (string, bool) {
	if len(modules) < 2 {
		return "", false
	}
	key := formatModuleLine(modules[0])
	for _, m := range modules[1:] {
		if formatModuleLine(m) != key {
			return "", false
		}
	}
	return fmt.Sprintf("%d × %s", len(modules), key), true
}

func summarizeRAM(modules []MemoryModule) string {
	if len(modules) == 0 {
		return fallbackTotalRAM()
	}
	var total uint64
	for _, m := range modules {
		total += parseSizeToBytes(m.Size)
	}
	if total == 0 {
		return fallbackTotalRAM()
	}
	return formatBytes(total)
}

func formatDriveLabel(d Drive) string {
	parts := make([]string, 0, 3)
	model := strings.TrimSpace(d.Model)
	brand := strings.TrimSpace(d.Brand)

	// Avoid "Samsung Samsung 990 PRO"
	if brand != "" && model != "" {
		if strings.HasPrefix(strings.ToLower(model), strings.ToLower(brand)) {
			parts = append(parts, model)
		} else {
			parts = append(parts, brand, model)
		}
	} else if model != "" {
		parts = append(parts, model)
	} else if brand != "" {
		parts = append(parts, brand)
	}
	if d.Size != "" {
		parts = append(parts, d.Size)
	}
	if len(parts) == 0 {
		return "—"
	}
	return strings.Join(parts, " ")
}

func collectCPU() string {
	infos, err := cpu.Info()
	if err != nil || len(infos) == 0 {
		return "—"
	}

	name := strings.TrimSpace(infos[0].ModelName)
	name = cleanCPUName(name)

	logical, _ := cpu.Counts(true)
	physical, _ := cpu.Counts(false)

	switch {
	case physical > 0 && logical > 0 && physical != logical:
		return fmt.Sprintf("%s · %dC/%dT", name, physical, logical)
	case logical > 0:
		return fmt.Sprintf("%s · %d cores", name, logical)
	default:
		return name
	}
}

func cleanCPUName(name string) string {
	replacer := strings.NewReplacer(
		"(R)", "",
		"(TM)", "",
		"CPU @", "@",
		"  ", " ",
	)
	name = replacer.Replace(name)
	name = strings.Join(strings.Fields(name), " ")
	name = cpuCoreSuffix.ReplaceAllString(name, "")
	return strings.TrimSpace(name)
}

var cpuCoreSuffix = regexp.MustCompile(`(?i)\s+\d+[\s-]*core\s+(processor|cpu)$`)

func collectOS() string {
	h, err := host.Info()
	if err != nil {
		return runtime.GOOS
	}

	platform := strings.TrimSpace(h.Platform)
	version := strings.TrimSpace(h.PlatformVersion)
	pretty := strings.TrimSpace(h.PlatformFamily)

	var raw string
	switch {
	case platform != "" && version != "":
		raw = fmt.Sprintf("%s %s", titleOS(platform), version)
	case pretty != "":
		raw = pretty
	case platform != "":
		raw = titleOS(platform)
	default:
		raw = runtime.GOOS
	}
	return cleanOSName(raw)
}

func titleOS(s string) string {
	switch strings.ToLower(s) {
	case "darwin":
		return "macOS"
	case "windows":
		return "Windows"
	default:
		if len(s) == 0 {
			return s
		}
		return strings.ToUpper(s[:1]) + s[1:]
	}
}

func cleanOSName(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "Microsoft ", "")
	s = regexp.MustCompile(`(?i)\s+\d{2}H[12]$`).ReplaceAllString(s, "")
	s = regexp.MustCompile(`(?i)\s+Build\s+\d+$`).ReplaceAllString(s, "")
	return strings.TrimSpace(s)
}

func collectHostname() string {
	h, err := host.Info()
	if err != nil || h.Hostname == "" {
		return "—"
	}
	return h.Hostname
}

func formatBytes(b uint64) string {
	const (
		kb = 1024
		mb = kb * 1024
		gb = mb * 1024
		tb = gb * 1024
	)
	switch {
	case b >= tb:
		v := float64(b) / float64(tb)
		if n, ok := niceBinaryGB(v * 1024); ok && n >= 1024 {
			return fmt.Sprintf("%.0f TB", n/1024)
		}
		if v >= 10 {
			return fmt.Sprintf("%.0f TB", v)
		}
		return fmt.Sprintf("%.1f TB", v)
	case b >= gb:
		v := float64(b) / float64(gb)
		if n, ok := niceBinaryGB(v); ok {
			return fmt.Sprintf("%.0f GB", n)
		}
		return fmt.Sprintf("%.1f GB", v)
	case b >= mb:
		return fmt.Sprintf("%.0f MB", float64(b)/float64(mb))
	default:
		return fmt.Sprintf("%d B", b)
	}
}

// formatDiskBytes prefers marketing/decimal drive sizes (vendors advertise 1 TB ≈ 1000 GB).
func formatDiskBytes(b uint64) string {
	const (
		decGB = 1000 * 1000 * 1000
		decTB = 1000 * decGB
	)
	switch {
	case b >= uint64(float64(decTB)*0.9):
		v := float64(b) / float64(decTB)
		for _, c := range []float64{1, 2, 3, 4, 6, 8, 12, 16} {
			if v >= c*0.90 && v <= c*1.05 {
				return fmt.Sprintf("%.0f TB", c)
			}
		}
		if v >= 10 {
			return fmt.Sprintf("%.0f TB", v)
		}
		return fmt.Sprintf("%.1f TB", v)
	case b >= uint64(float64(decGB)*0.9):
		v := float64(b) / float64(decGB)
		// ~1 TB class often reports ~931–1000 GiB/GB depending on API.
		if v >= 900 {
			tb := v / 1000
			for _, c := range []float64{1, 2, 3, 4, 6, 8} {
				if tb >= c*0.90 && tb <= c*1.05 {
					return fmt.Sprintf("%.0f TB", c)
				}
			}
		}
		for _, c := range []float64{120, 128, 240, 250, 256, 480, 500, 512} {
			if v >= c*0.90 && v <= c*1.05 {
				return fmt.Sprintf("%.0f GB", c)
			}
		}
		return fmt.Sprintf("%.0f GB", v)
	default:
		return formatBytes(b)
	}
}

func niceBinaryGB(v float64) (float64, bool) {
	nearest := math.Round(v)
	if math.Abs(v-nearest) < 0.08 {
		return nearest, true
	}
	ceil := math.Ceil(v)
	if ceil > v && (ceil-v)/ceil < 0.08 {
		return ceil, true
	}
	commons := []float64{1, 2, 3, 4, 6, 8, 12, 16, 24, 32, 48, 64, 96, 128, 192, 256, 384, 512, 768, 1024, 1536, 2048}
	for _, c := range commons {
		if v >= c*0.92 && v <= c*1.02 {
			return c, true
		}
	}
	return 0, false
}

func parseSizeToBytes(s string) uint64 {
	s = strings.TrimSpace(strings.ToUpper(s))
	var v float64
	var unit string
	n, _ := fmt.Sscanf(s, "%f %s", &v, &unit)
	if n < 1 {
		return 0
	}
	switch unit {
	case "TB":
		return uint64(v * 1024 * 1024 * 1024 * 1024)
	case "GB":
		return uint64(v * 1024 * 1024 * 1024)
	case "MB":
		return uint64(v * 1024 * 1024)
	default:
		return 0
	}
}
