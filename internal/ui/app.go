package ui

import (
	"railguard/internal/core/domain"
	"railguard/internal/core/ports"
	"railguard/internal/core/services"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
)

type App struct {
	FyneApp    fyne.App
	MainWindow fyne.Window

	WagonRepo   ports.WagonRepository
	HistoryRepo ports.HistoryRepository
	Calculator  *services.BrakeCalculatorService
	Validator   *services.SafetyValidatorService

	CurrentTrain []domain.SelectedWagon
	CurrentLocos []domain.Locomotive
	CurrentSlope int
}

func NewApp(
	fyneApp fyne.App,
	wRepo ports.WagonRepository,
	hRepo ports.HistoryRepository,
	calc *services.BrakeCalculatorService,
	val *services.SafetyValidatorService,
) *App {
	fyneApp.Settings().SetTheme(&MyTheme{})
	myWindow := fyneApp.NewWindow("RailGuard Pro - Train Safety System")

	application := &App{
		FyneApp:      fyneApp,
		MainWindow:   myWindow,
		WagonRepo:    wRepo,
		HistoryRepo:  hRepo,
		Calculator:   calc,
		Validator:    val,
		CurrentSlope: 10,
	}

	dashboard := application.makeDashboard()
	myWindow.SetContent(dashboard)
	myWindow.Resize(fyne.NewSize(1000, 750))

	return application
}

func (a *App) Run() {
	a.MainWindow.ShowAndRun()
}

func (a *App) ShowError(err error) {
	dialog.ShowError(err, a.MainWindow)
}

func (a *App) ShowInfo(title, message string) {
	dialog.ShowInformation(title, message, a.MainWindow)
}
