//go:build !windows

package app

import "fyne.io/fyne/v2"

func platformBeginWindowDrag() {}

func platformMinimizeWindow(w fyne.Window) {
	w.Hide()
}
