package app

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func Run() {
	defaultDest := ".bitiglauncher"
	if ucd, err := os.UserConfigDir(); err == nil {
		defaultDest = filepath.Join(ucd, ".bitiglauncher")
	}

	a := app.NewWithID(bootstrapperAppID)
	a.Settings().SetTheme(fyneLauncherTheme{})
	var w fyne.Window
	if d, ok := a.Driver().(desktop.Driver); ok {
		w = d.CreateSplashWindow()
	} else {
		w = a.NewWindow(fmt.Sprintf("%s — Bootstrap v%s", bootstrapperName, bootstrapperVersion))
	}
	w.SetTitle(fmt.Sprintf("%s — Bootstrap v%s", bootstrapperName, bootstrapperVersion))
	w.Resize(fyne.NewSize(480, 440))
	w.SetFixedSize(true)
	w.SetPadded(false)

	headerName := binding.NewString()
	headerName.Set(bootstrapperName)
	nameLbl := widget.NewLabelWithData(headerName)
	nameLbl.TextStyle = fyne.TextStyle{Bold: true}

	minCell := newSquareCell(36, newChromeIconButton("−", func() { fyne.Do(func() { platformMinimizeWindow(w) }) }))
	closeCell := newSquareCell(36, newChromeIconButton("✕", func() { fyne.Do(func() { a.Quit() }) }))

	titleBar := container.NewStack(nameLbl, newWindowDragLayer())
	titleRow := container.NewHBox(titleBar, newHSpacerDrag(), minCell, closeCell)

	status := binding.NewString()
	status.Set("Starting…")
	prog := binding.NewFloat()
	bar := newGoldProgressStrip(prog)
	lbl := widget.NewLabelWithData(status)
	lbl.Wrapping = fyne.TextWrapWord
	lbl.Truncation = fyne.TextTruncateClip
	lbl.Alignment = fyne.TextAlignCenter
	lbl.Selectable = true
	statusScroll := container.NewScroll(lbl)
	statusScroll.SetMinSize(fyne.NewSize(200, 120))
	iconPix := image.NewNRGBA(image.Rect(0, 0, bootstrapIconSide, bootstrapIconSide))
	iconImg := canvas.NewImageFromImage(iconPix)
	iconImg.FillMode = canvas.ImageFillContain
	iconUnderlay := canvas.NewRectangle(colorSurface)
	iconSlot := container.New(fixedIconSlotLayout{side: bootstrapIconSide}, iconUnderlay, iconImg)

	verLbl := widget.NewLabel(fmt.Sprintf("Bootstrap v%s", bootstrapperVersion))
	verLbl.Alignment = fyne.TextAlignTrailing
	verRow := container.NewHBox(layout.NewSpacer(), verLbl)
	gapStatusToBar := canvas.NewRectangle(colorTransparent)
	gapStatusToBar.SetMinSize(fyne.NewSize(1, gapStatusToProgress))
	gapBarToVer := canvas.NewRectangle(colorTransparent)
	gapBarToVer.SetMinSize(fyne.NewSize(1, gapProgressToVersion))
	statusLine := container.NewMax(statusScroll)
	bottomCol := container.New(layout.NewCustomPaddedVBoxLayout(0), statusLine, gapStatusToBar, bar, gapBarToVer, verRow)

	mid := container.New(layout.NewCenterLayout(), iconSlot)

	stack := container.New(threeRowLayout{}, titleRow, mid, bottomCol)
	rootBg := canvas.NewRectangle(colorSurface)
	root := container.NewMax(rootBg, container.NewPadded(stack))
	w.SetContent(root)

	go func() {
		time.Sleep(150 * time.Millisecond)
		runPipeline(a, w, iconImg, headerName, defaultDest, status, prog, func() {
			time.Sleep(400 * time.Millisecond)
			fyne.Do(func() { a.Quit() })
		})
	}()

	w.ShowAndRun()
}
