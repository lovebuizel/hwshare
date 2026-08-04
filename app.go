package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	"hwshare/hw"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.design/x/clipboard"
)

// App is the Wails backend bound to the frontend.
type App struct {
	ctx            context.Context
	clipboardReady bool
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if err := clipboard.Init(); err == nil {
		a.clipboardReady = true
	}
}

// GetHardwareInfo returns a concise hardware snapshot.
func (a *App) GetHardwareInfo() hw.Info {
	return hw.Collect()
}

// GetShareText returns plain-text specs ready to paste.
func (a *App) GetShareText() string {
	return hw.Collect().ShareText()
}

// CopyShareText copies the share text to the system clipboard.
func (a *App) CopyShareText() (string, error) {
	text := hw.Collect().ShareText()
	err := runtime.ClipboardSetText(a.ctx, text)
	return text, err
}

// CopyShareImage copies a PNG (base64, with or without data-URL prefix) to the clipboard.
func (a *App) CopyShareImage(pngBase64 string) error {
	if !a.clipboardReady {
		if err := clipboard.Init(); err != nil {
			return fmt.Errorf("clipboard init: %w", err)
		}
		a.clipboardReady = true
	}

	raw := pngBase64
	if i := strings.Index(raw, ","); i >= 0 {
		raw = raw[i+1:]
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return fmt.Errorf("decode png: %w", err)
	}
	if len(data) == 0 {
		return fmt.Errorf("empty image")
	}
	clipboard.Write(clipboard.FmtImage, data)
	return nil
}
