//go:build windows

package hw

import (
	"strings"

	"github.com/yusufpapurcu/wmi"
)

// MSFT_PhysicalDisk MediaType values
const (
	mediaUnspecified = 0
	mediaHDD         = 3
	mediaSSD         = 4
	mediaSCM         = 5
)

type msftPhysicalDisk struct {
	FriendlyName string
	Model        string
	Manufacturer string
	MediaType    uint16
	Size         uint64
	BusType      uint16
}

type win32DiskDrive struct {
	Model        string
	Manufacturer string
	Size         uint64
	InterfaceType string
	MediaType    string
	PNPDeviceID  string
}

func collectDrives() []Drive {
	if drives := collectDrivesMSFT(); len(drives) > 0 {
		return drives
	}
	return collectDrivesWin32()
}

func collectDrivesMSFT() []Drive {
	var rows []msftPhysicalDisk
	// Storage namespace is required for MSFT_PhysicalDisk.
	err := wmi.QueryNamespace(
		"SELECT FriendlyName, Model, Manufacturer, MediaType, Size, BusType FROM MSFT_PhysicalDisk",
		&rows,
		`root\Microsoft\Windows\Storage`,
	)
	if len(rows) == 0 {
		_ = err
		return nil
	}

	drives := make([]Drive, 0, len(rows))
	for _, r := range rows {
		if r.Size == 0 {
			continue
		}
		// BusType 7 = USB — skip removable/external flash for cleaner share cards.
		if r.BusType == 7 {
			continue
		}
		kind := mediaTypeToKind(r.MediaType, r.Model, r.FriendlyName)
		if kind == "" {
			continue
		}

		model := cleanModelName(firstNonEmpty(r.Model, r.FriendlyName))
		d := Drive{
			Kind:  kind,
			Brand: scrubPlaceholder(r.Manufacturer),
			Model: model,
			Size:  formatDiskBytes(r.Size),
		}
		d.Label = formatDriveLabel(d)
		drives = append(drives, d)
	}
	return drives
}

func collectDrivesWin32() []Drive {
	var rows []win32DiskDrive
	err := wmi.Query("SELECT Model, Manufacturer, Size, InterfaceType, MediaType, PNPDeviceID FROM Win32_DiskDrive", &rows)
	if len(rows) == 0 {
		_ = err
		return nil
	}

	drives := make([]Drive, 0, len(rows))
	for _, r := range rows {
		if r.Size == 0 {
			continue
		}
		iface := strings.ToLower(r.InterfaceType)
		if strings.Contains(iface, "usb") {
			continue
		}
		model := cleanModelName(r.Model)
		if model == "" {
			continue
		}
		kind := inferDriveKind(model, r.MediaType, r.PNPDeviceID)
		if kind == "" {
			kind = "HDD"
		}
		d := Drive{
			Kind:  kind,
			Brand: scrubPlaceholder(r.Manufacturer),
			Model: model,
			Size:  formatDiskBytes(r.Size),
		}
		d.Label = formatDriveLabel(d)
		drives = append(drives, d)
	}
	return drives
}

func mediaTypeToKind(media uint16, model, friendly string) string {
	switch media {
	case mediaSSD, mediaSCM:
		return "SSD"
	case mediaHDD:
		return "HDD"
	default:
		return inferDriveKind(model+" "+friendly, "", "")
	}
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
	if strings.Contains(blob, "nvme") {
		return "SSD"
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
