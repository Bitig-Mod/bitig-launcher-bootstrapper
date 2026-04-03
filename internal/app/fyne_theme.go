package app

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

type fyneLauncherTheme struct{}

func (fyneLauncherTheme) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNameBackground:
		return colorSurface
	case theme.ColorNameForeground:
		return colorOnSurface
	case theme.ColorNameDisabled:
		return color.NRGBA{R: 0x8a, G: 0x8a, B: 0x8a, A: 0xff}
	case theme.ColorNamePrimary:
		return colorAccentGold
	case theme.ColorNameForegroundOnPrimary:
		return colorOnPrimary
	case theme.ColorNameHover:
		return color.NRGBA{R: 0xff, G: 0xec, B: 0x70, A: 0xff}
	case theme.ColorNamePressed:
		return color.NRGBA{R: 0xe6, G: 0xc2, B: 0x00, A: 0xff}
	case theme.ColorNameFocus:
		return colorAccentGold
	case theme.ColorNameSelection:
		return color.NRGBA{R: 0x2a, G: 0x2a, B: 0x2a, A: 0xff}
	case theme.ColorNameInputBackground:
		return colorPanel
	case theme.ColorNameInputBorder:
		return color.NRGBA{R: 0x2a, G: 0x2a, B: 0x2a, A: 0xff}
	case theme.ColorNameButton:
		return colorAccentGold
	case theme.ColorNameDisabledButton:
		return color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3a, A: 0xff}
	case theme.ColorNameShadow:
		return color.NRGBA{R: 0, G: 0, B: 0, A: 0x66}
	case theme.ColorNameScrollBar:
		return color.NRGBA{R: 0x5a, G: 0x5a, B: 0x5a, A: 0xff}
	case theme.ColorNameMenuBackground:
		return colorPanel
	case theme.ColorNameOverlayBackground:
		return color.NRGBA{R: 0x14, G: 0x14, B: 0x14, A: 0xee}
	default:
		return theme.DefaultTheme().Color(n, v)
	}
}

func (fyneLauncherTheme) Font(s fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(s)
}

func (fyneLauncherTheme) Icon(n fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(n)
}

func (fyneLauncherTheme) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case theme.SizeNamePadding:
		return 8
	case theme.SizeNameInnerPadding:
		return 8
	case theme.SizeNameScrollBar:
		return 6
	case theme.SizeNameScrollBarSmall:
		return 4
	default:
		return theme.DefaultTheme().Size(n)
	}
}
