package hw

import "strings"

// MSFT_PhysicalDisk MediaType / BusType values.
const (
	mediaUnspecified = 0
	mediaHDD         = 3
	mediaSSD         = 4
	mediaSCM         = 5

	busUSB  = 7
	busNVMe = 17

	spindleUnknown = ^uint32(0) // 0xFFFFFFFF — SSD or not reported
)

// classifyMSFTDrive maps Storage WMI fields to SSD/HDD.
//
// Older spinning disks (e.g. WD Caviar Black WD1001FALS) often come back as
// MediaType=Unspecified with no "HDD"/"7200" in the model. Skipping those
// made HDD show as "—" whenever any SSD was already found via MSFT.
func classifyMSFTDrive(media uint16, bus uint16, spindle uint32, model, friendly string) string {
	switch media {
	case mediaSSD, mediaSCM:
		return "SSD"
	case mediaHDD:
		return "HDD"
	}
	if kind := inferDriveKind(model+" "+friendly, "", ""); kind != "" {
		return kind
	}
	if bus == busNVMe {
		return "SSD"
	}
	if spindle > 0 && spindle != spindleUnknown {
		return "HDD"
	}
	return "HDD"
}

func inferDriveKind(model, mediaType, pnp string) string {
	blob := strings.ToLower(model + " " + mediaType + " " + pnp)
	ssdHints := []string{"ssd", "nvme", "solid state", "m.2", "optane"}
	for _, h := range ssdHints {
		if strings.Contains(blob, h) {
			return "SSD"
		}
	}
	hddHints := []string{"hdd", "hard disk", "5400", "7200", "rpm"}
	for _, h := range hddHints {
		if strings.Contains(blob, h) {
			return "HDD"
		}
	}
	return ""
}

func sameDriveModel(a, b string) bool {
	na := normalizeDriveModel(a)
	nb := normalizeDriveModel(b)
	if na == "" || nb == "" {
		return false
	}
	if na == nb {
		return true
	}
	shorter, longer := na, nb
	if len(shorter) > len(longer) {
		shorter, longer = longer, shorter
	}
	return len(shorter) >= 8 && strings.Contains(longer, shorter)
}

func normalizeDriveModel(model string) string {
	s := strings.ToLower(strings.Join(strings.Fields(model), " "))
	for _, prefix := range []string{"wdc ", "wd "} {
		s = strings.TrimPrefix(s, prefix)
	}
	return s
}

func mergeMissingDrives(primary, extra []Drive) []Drive {
	out := append([]Drive(nil), primary...)
	for _, d := range extra {
		dup := false
		for _, p := range out {
			if sameDriveModel(p.Model, d.Model) {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, d)
		}
	}
	return out
}
