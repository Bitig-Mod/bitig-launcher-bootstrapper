//go:build windows

package app

import (
	"syscall"

	"fyne.io/fyne/v2"
)

var (
	user32                  = syscall.NewLazyDLL("user32.dll")
	procGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	procReleaseCapture      = user32.NewProc("ReleaseCapture")
	procSendMessageW        = user32.NewProc("SendMessageW")
	procShowWindow          = user32.NewProc("ShowWindow")
)

const (
	wmNCLButtonDown = 0x00A1
	htCaption       = 2
	swMinimize      = 6
)

func platformBeginWindowDrag() {
	procReleaseCapture.Call()
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return
	}
	procSendMessageW.Call(hwnd, wmNCLButtonDown, htCaption, 0)
}

func platformMinimizeWindow(_ fyne.Window) {
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return
	}
	procShowWindow.Call(hwnd, swMinimize)
}
