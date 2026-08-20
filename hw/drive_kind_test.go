package hw

import (
	"strings"
	"testing"
)

func TestClassifyMSFTDrive_UnspecifiedOldHDD(t *testing.T) {
	// Device Manager: WDC WD1001FALS-00J7B1 — Windows often leaves MediaType=0.
	got := classifyMSFTDrive(mediaUnspecified, 11, 0, "WDC WD1001FALS-00J7B1", "WDC WD1001FALS-00J7B1")
	if got != "HDD" {
		t.Fatalf("WD1001FALS: got %q, want HDD", got)
	}
}

func TestClassifyMSFTDrive_ExplicitAndHints(t *testing.T) {
	tests := []struct {
		name     string
		media    uint16
		bus      uint16
		spindle  uint32
		model    string
		wantKind string
	}{
		{"ssd media", mediaSSD, 11, 0, "CT500MX500SSD1", "SSD"},
		{"hdd media", mediaHDD, 11, 7200, "ST2000DM008", "HDD"},
		{"name has ssd", mediaUnspecified, 11, 0, "KIOXIA-EXCERIA G2 SSD", "SSD"},
		{"nvme bus", mediaUnspecified, busNVMe, 0, "Samsung 980 PRO", "SSD"},
		{"spindle rpm", mediaUnspecified, 11, 7200, "ST1000DM003", "HDD"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifyMSFTDrive(tt.media, tt.bus, tt.spindle, tt.model, tt.model)
			if got != tt.wantKind {
				t.Fatalf("got %q, want %q", got, tt.wantKind)
			}
		})
	}
}

func TestSameDriveModel(t *testing.T) {
	if !sameDriveModel("WDC WD1001FALS-00J7B1", "WD1001FALS-00J7B1") {
		t.Fatal("expected WD prefix variants to match")
	}
	if sameDriveModel("CT500MX500SSD1", "KIOXIA-EXCERIA G2 SSD") {
		t.Fatal("different disks must not match")
	}
}

func TestMergeMissingDrives(t *testing.T) {
	primary := []Drive{
		{Kind: "SSD", Model: "CT500MX500SSD1", Size: "480 GB"},
		{Kind: "SSD", Model: "KIOXIA-EXCERIA G2 SSD", Size: "1 TB"},
	}
	extra := []Drive{
		{Kind: "SSD", Model: "CT500MX500SSD1", Size: "480 GB"},
		{Kind: "HDD", Model: "WDC WD1001FALS-00J7B1", Size: "1 TB"},
	}
	got := mergeMissingDrives(primary, extra)
	if len(got) != 3 {
		t.Fatalf("len=%d, want 3: %+v", len(got), got)
	}
	if got[2].Kind != "HDD" || !strings.Contains(got[2].Model, "WD1001FALS") {
		t.Fatalf("missing HDD not merged: %+v", got[2])
	}
}
