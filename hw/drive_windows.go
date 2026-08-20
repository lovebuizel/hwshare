//go:build windows

package hw

import (
	"strings"

	"github.com/yusufpapurcu/wmi"
)

type msftPhysicalDisk struct {
	FriendlyName string
	Model        string
	Manufacturer string
	MediaType    uint16
	Size         uint64
	BusType      uint16
	SpindleSpeed uint32
}

type win32DiskDrive struct {
	Model         string
	Manufacturer  string
	Size          uint64
	InterfaceType string
	MediaType     string
	PNPDeviceID   string
}

func collectDrives() []Drive {
	msft := collectDrivesMSFT()
	if len(msft) == 0 {
		return collectDrivesWin32()
	}
	// MSFT can omit old HDDs (Unspecified media / Size 0). Fill gaps from Win32.
	return mergeMissingDrives(msft, collectDrivesWin32())
}

func collectDrivesMSFT() []Drive {
	var rows []msftPhysicalDisk
	// Storage namespace is required for MSFT_PhysicalDisk.
	err := wmi.QueryNamespace(
		"SELECT FriendlyName, Model, Manufacturer, MediaType, Size, BusType, SpindleSpeed FROM MSFT_PhysicalDisk",
		&rows,
		`root\Microsoft\Windows\Storage`,
	)
	if len(rows) == 0 {
		// Older hosts may lack SpindleSpeed; retry without it.
		err = wmi.QueryNamespace(
			"SELECT FriendlyName, Model, Manufacturer, MediaType, Size, BusType FROM MSFT_PhysicalDisk",
			&rows,
			`root\Microsoft\Windows\Storage`,
		)
	}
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
		if r.BusType == busUSB {
			continue
		}
		model := cleanModelName(firstNonEmpty(r.Model, r.FriendlyName))
		if model == "" {
			continue
		}
		kind := classifyMSFTDrive(r.MediaType, r.BusType, r.SpindleSpeed, r.Model, r.FriendlyName)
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

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
