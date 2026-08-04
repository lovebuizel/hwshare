//go:build windows

package hw

import (
	"strings"

	"github.com/yusufpapurcu/wmi"
)

type win32BaseBoard struct {
	Manufacturer string
	Product      string
}

func collectBoard() string {
	var boards []win32BaseBoard
	err := wmi.Query("SELECT Manufacturer, Product FROM Win32_BaseBoard", &boards)
	if err != nil || len(boards) == 0 {
		return "—"
	}

	mfr := scrubPlaceholder(boards[0].Manufacturer)
	product := scrubPlaceholder(boards[0].Product)

	switch {
	case mfr != "" && product != "" && !strings.EqualFold(mfr, product):
		return mfr + " " + product
	case product != "":
		return product
	case mfr != "":
		return mfr
	default:
		return "—"
	}
}
