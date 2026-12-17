package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

type MyTheme struct{}

var (
	colBg      = color.RGBA{R: 15, G: 23, B: 42, A: 255}   // Deep Slate #0F172A
	colCard    = color.RGBA{R: 30, G: 41, B: 59, A: 255}   // Slate Card #1E293B
	colInput   = color.RGBA{R: 22, G: 32, B: 50, A: 255}   // Crisp Input #162032
	colBtn     = color.RGBA{R: 51, G: 65, B: 85, A: 255}   // Slate Button #334155
	colPrimary = color.RGBA{R: 14, G: 165, B: 233, A: 255} // Sky Blue #0EA5E9
	colSuccess = color.RGBA{R: 16, G: 185, B: 129, A: 255} // Emerald #10B981
	colDanger  = color.RGBA{R: 239, G: 68, B: 68, A: 255}  // Rose Red #EF4444
	colWarning = color.RGBA{R: 245, G: 158, B: 11, A: 255} // Amber #F59E0B
	colText    = color.RGBA{R: 241, G: 245, B: 249, A: 255}
	colMuted   = color.RGBA{R: 148, G: 163, B: 184, A: 255}
	colSep     = color.RGBA{R: 51, G: 65, B: 85, A: 180}
)

func (m MyTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return colBg
	case theme.ColorNameOverlayBackground, theme.ColorNameMenuBackground:
		return colCard
	case theme.ColorNameForeground:
		return colText
	case theme.ColorNameButton:
		return colBtn
	case theme.ColorNamePrimary:
		return colPrimary
	case theme.ColorNameSuccess:
		return colSuccess
	case theme.ColorNameError:
		return colDanger
	case theme.ColorNameWarning:
		return colWarning
	case theme.ColorNameInputBackground:
		return colInput
	case theme.ColorNamePlaceHolder:
		return colMuted
	case theme.ColorNameSeparator:
		return colSep
	case theme.ColorNameScrollBar:
		return colPrimary
	default:
		return theme.DarkTheme().Color(name, variant)
	}
}

func (m MyTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (m MyTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (m MyTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return 13
	case theme.SizeNamePadding:
		return 6
	case theme.SizeNameInnerPadding:
		return 8
	default:
		return theme.DefaultTheme().Size(name)
	}
}
