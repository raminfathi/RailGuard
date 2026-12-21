package ui

import (
	"errors"
	"fmt"
	"image/color"
	"railguard/internal/adapter/report"
	"railguard/internal/core/domain"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

var wagonTypeMap = map[string]string{
	"1": "Covered / Car Carrier",
	"2": "Open-Short",
	"3": "Open-High",
	"4": "Flat",
	"5": "Tank",
	"6": "Rail Carrier",
	"7": "Fridge",
	"8": "Ballast / Special",
	"9": "Bulk",
}

var axleMap = map[string]string{
	"0": "3 Axles", "1": "2 Axles",
	"2": "4 Axles", "3": "4 Axles", "4": "4 Axles", "5": "4 Axles", "6": "4 Axles", "7": "4 Axles",
	"8": "6 Axles", "9": "6 Axles",
}

func cleanDigits(s string) string {
	r := strings.NewReplacer(" ", "", "-", "", "_", "",
		"۰", "0", "۱", "1", "۲", "2", "۳", "3", "۴", "4",
		"۵", "5", "۶", "6", "۷", "7", "۸", "8", "۹", "9")
	return r.Replace(strings.TrimSpace(s))
}

func decodeWagonInfo(raw string) string {
	s := cleanDigits(raw)
	if len(s) == 0 {
		return "Enter 6/7-digit Wagon No or 13-digit RIV"
	}
	if len(s) > 7 {
		return fmt.Sprintf("RIV / UIC Mode (%d digits)...", len(s))
	}
	if len(s) == 7 && strings.HasPrefix(s, "877") {
		return "Type: Refrigerator | Axles: 4 Axles"
	}
	var parts []string
	if val, ok := wagonTypeMap[string(s[0])]; ok {
		parts = append(parts, "Type: "+val)
	}
	if len(s) >= 3 {
		if val, ok := axleMap[string(s[2])]; ok {
			parts = append(parts, "Axles: "+val)
		}
	}
	if len(parts) == 0 {
		return "..."
	}
	return strings.Join(parts, " | ")
}

// makeCard wraps content inside a sleek dark slate panel with a colored top accent bar.
func makeCard(accent color.Color, content fyne.CanvasObject) fyne.CanvasObject {
	bg := canvas.NewRectangle(colCard)
	bar := canvas.NewRectangle(accent)
	bar.SetMinSize(fyne.NewSize(0, 3))
	body := container.NewBorder(bar, nil, nil, nil, container.NewPadded(content))
	return container.NewStack(bg, body)
}

// makeKPICard builds a compact dashboard metric tile.
func makeKPICard(title string, accent color.Color, compact bool) (fyne.CanvasObject, *canvas.Text, *widget.Label, *canvas.Rectangle) {
	bg := canvas.NewRectangle(colCard)
	bar := canvas.NewRectangle(accent)
	bar.SetMinSize(fyne.NewSize(0, 3))

	lblTitle := canvas.NewText(title, colMuted)
	lblTitle.TextSize = 11
	if compact {
		lblTitle.TextSize = 10
	}
	lblTitle.TextStyle = fyne.TextStyle{Bold: true}

	lblValue := canvas.NewText("—", colText)
	lblValue.TextSize = 18
	if compact {
		lblValue.TextSize = 16
	}
	lblValue.TextStyle = fyne.TextStyle{Bold: true}

	lblSub := widget.NewLabel("")
	lblSub.Wrapping = fyne.TextWrapWord

	inner := container.NewPadded(container.NewVBox(lblTitle, lblValue, lblSub))
	card := container.NewStack(bg, container.NewBorder(bar, nil, nil, nil, inner))
	return card, lblValue, lblSub, bar
}

func (a *App) makeLegend(isMobile bool) fyne.CanvasObject {
	makeBadge := func(c color.Color, text string) fyne.CanvasObject {
		dot := canvas.NewRectangle(c)
		dot.SetMinSize(fyne.NewSize(10, 10))
		lbl := canvas.NewText(text, colMuted)
		lbl.TextSize = 11
		return container.NewHBox(container.NewCenter(dot), lbl)
	}

	if isMobile {
		row1 := container.NewHBox(
			makeBadge(colSuccess, "Loco"),
			layout.NewSpacer(),
			makeBadge(colPrimary, "Loaded"),
			layout.NewSpacer(),
			makeBadge(colBtn, "Empty"),
		)
		row2 := container.NewHBox(
			makeBadge(colWarning, "Broken Brake"),
			layout.NewSpacer(),
			makeBadge(colDanger, "Danger / Conflict"),
		)
		return container.NewVBox(row1, row2)
	}

	return container.NewHBox(
		makeBadge(colSuccess, "Loco"),
		widget.NewLabel("  "),
		makeBadge(colPrimary, "Loaded"),
		widget.NewLabel("  "),
		makeBadge(colBtn, "Empty"),
		widget.NewLabel("  "),
		makeBadge(colWarning, "Broken Brake"),
		widget.NewLabel("  "),
		makeBadge(colDanger, "Danger / Conflict"),
	)
}

func (a *App) lookupWagon(raw string) (*domain.Wagon, error) {
	s := cleanDigits(raw)
	if len(s) == 6 || len(s) == 7 {
		num, err := strconv.Atoi(s)
		if err != nil {
			return nil, errors.New("invalid wagon number")
		}
		return a.WagonRepo.GetWagonByNumber(num)
	}
	if len(s) >= 12 && len(s) <= 13 {
		riv, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return nil, errors.New("invalid RIV number")
		}
		return a.WagonRepo.GetWagonByRIV(riv)
	}
	return nil, errors.New("enter a 6/7-digit wagon number or 12/13-digit RIV number")
}

func (a *App) hasWagonNumber(num int) bool {
	for _, w := range a.CurrentTrain {
		if w.WagonSpec.Number == num {
			return true
		}
	}
	return false
}

func (a *App) makeDashboard() fyne.CanvasObject {
	isMobile := fyne.CurrentDevice().IsMobile()

	// --- 1. TOP HEADER BAR ---
	appTitle := canvas.NewText("RAILGUARD PRO", colPrimary)
	appTitle.TextSize = 18
	if isMobile {
		appTitle.TextSize = 16
	}
	appTitle.TextStyle = fyne.TextStyle{Bold: true}

	slopeEntry := widget.NewEntry()
	slopeEntry.SetText(strconv.Itoa(a.CurrentSlope))
	slopeEntry.SetPlaceHolder("0-30")
	slopeWidth := float32(85)
	if isMobile {
		slopeWidth = 68
	}
	slopeWrap := container.NewGridWrap(fyne.NewSize(slopeWidth, 36), slopeEntry)
	slopeBox := container.NewHBox(
		widget.NewLabelWithStyle("Slope (‰):", fyne.TextAlignTrailing, fyne.TextStyle{Bold: true}),
		slopeWrap,
	)

	var headerBar fyne.CanvasObject
	if isMobile {
		headerBar = container.NewBorder(nil, nil,
			container.NewCenter(appTitle),
			container.NewCenter(slopeBox),
		)
	} else {
		appSub := canvas.NewText("Railway Brake & Dangerous Goods Dispatch Console", colMuted)
		appSub.TextSize = 11
		headerBar = container.NewBorder(nil, nil,
			container.NewVBox(appTitle, appSub),
			container.NewCenter(slopeBox),
		)
	}

	// --- 2. FOUR LIVE KPI TELEMETRY CARDS (2x2 on Mobile, 4x1 on Desktop) ---
	cardWeight, valWeight, subWeight, _ := makeKPICard("WEIGHT & LENGTH", colPrimary, isMobile)
	cardBrake, valBrake, subBrake, _ := makeKPICard("BRAKING POWER", colWarning, isMobile)
	cardSpeed, valSpeed, subSpeed, barSpeed := makeKPICard("MAX SAFE SPEED", colSuccess, isMobile)
	cardSafety, valSafety, subSafety, barSafety := makeKPICard("DISPATCH STATUS", colSuccess, isMobile)

	valWeight.Text = "0.0 t"
	subWeight.SetText("0.0 m | 0 Axles")
	valBrake.Text = "0 %"
	subBrake.SetText("Hand: 0 %")
	valSpeed.Text = "— km/h"
	subSpeed.SetText("Slope: 10‰")
	valSafety.Text = "READY"
	subSafety.SetText("Add loco & wagons")

	kpiCols := 4
	if isMobile {
		kpiCols = 2
	}
	kpiGrid := container.NewGridWithColumns(kpiCols, cardWeight, cardBrake, cardSpeed, cardSafety)

	// --- 3. VISUAL TRAIN COMPOSITION TRACK ---
	trainObjectsBox := container.NewHBox()
	visualScroll := container.NewHScroll(container.NewVBox(layout.NewSpacer(), trainObjectsBox, layout.NewSpacer()))
	visualScroll.SetMinSize(fyne.NewSize(0, 74))

	parseSlope := func() (int, error) {
		s, err := strconv.Atoi(cleanDigits(slopeEntry.Text))
		if err != nil || s < 0 {
			return 0, errors.New("please enter a valid slope (0-30 permil)")
		}
		return s, nil
	}

	var refreshVisuals func()
	refreshVisuals = func() {
		trainObjectsBox.Objects = nil
		valRes := a.Validator.ValidateCompositionDetailed(a.CurrentTrain)

		// Render Locomotives
		for i, l := range a.CurrentLocos {
			currentLoco := l
			idx := i
			tag := l.ID
			if l.Number > 0 {
				tag = fmt.Sprintf("#%d", l.Number)
			}
			state := "HOT"
			if !l.IsHot {
				state = "COLD"
			}
			btn := widget.NewButton(fmt.Sprintf("🚂 %s (%s)", tag, state), func() {
				a.showLocoActions(currentLoco, idx, refreshVisuals)
			})
			btn.Importance = widget.SuccessImportance
			trainObjectsBox.Add(container.NewCenter(btn))

			if i < len(a.CurrentLocos)-1 || len(a.CurrentTrain) > 0 {
				line := canvas.NewLine(colMuted)
				line.StrokeWidth = 2
				line.Position2 = fyne.NewPos(12, 0)
				trainObjectsBox.Add(container.NewCenter(line))
			}
		}

		// Render Wagons
		for i, w := range a.CurrentTrain {
			currentWagon := w
			idx := i

			prefix := "🚃 "
			if valRes.ConflictingIndices[i] {
				prefix = "🚨 "
			} else if w.HasDangerousGoods {
				prefix = "⚠️ "
			}
			label := fmt.Sprintf("%s%d", prefix, w.WagonSpec.Number)
			if w.HasDangerousGoods && w.DangerousGoodsCode != "" {
				label += fmt.Sprintf(" [%s]", w.DangerousGoodsCode)
			}

			btn := widget.NewButton(label, func() {
				a.openWagonEditForm(currentWagon, idx, refreshVisuals)
			})

			if valRes.ConflictingIndices[i] || w.HasDangerousGoods {
				btn.Importance = widget.DangerImportance
			} else if !w.IsMainBrakeHealthy {
				btn.Importance = widget.WarningImportance
			} else if !w.IsLoaded {
				btn.Importance = widget.MediumImportance
			} else {
				btn.Importance = widget.HighImportance
			}
			trainObjectsBox.Add(container.NewCenter(btn))

			if i < len(a.CurrentTrain)-1 {
				line := canvas.NewLine(colMuted)
				line.StrokeWidth = 2
				line.Position2 = fyne.NewPos(12, 0)
				trainObjectsBox.Add(container.NewCenter(line))
			}
		}

		if len(a.CurrentLocos) == 0 && len(a.CurrentTrain) == 0 {
			hintTxt := "  No vehicles yet — add a locomotive or wagon."
			if !isMobile {
				hintTxt = "  No vehicles in composition yet — add a locomotive or wagon above."
			}
			emptyHint := canvas.NewText(hintTxt, colMuted)
			emptyHint.TextSize = 12
			trainObjectsBox.Add(container.NewCenter(emptyHint))
		}
		trainObjectsBox.Refresh()

		// Update Live KPI Cards
		if len(a.CurrentLocos) == 0 && len(a.CurrentTrain) == 0 {
			valWeight.Text = "0.0 t"
			subWeight.SetText("0.0 m | 0 Axles")
			valBrake.Text = "0 %"
			subBrake.SetText("Hand: 0 %")
			valSpeed.Text = "— km/h"
			valSpeed.Color = colText
			subSpeed.SetText(fmt.Sprintf("Slope: %d‰", a.CurrentSlope))
			valSafety.Text = "READY"
			valSafety.Color = colPrimary
			barSafety.FillColor = colPrimary
			subSafety.SetText("Add loco & wagons")
			valWeight.Refresh()
			valBrake.Refresh()
			valSpeed.Refresh()
			valSafety.Refresh()
			barSafety.Refresh()
			return
		}

		slope, err := parseSlope()
		if err != nil {
			valSafety.Text = "INVALID"
			valSafety.Color = colWarning
			barSafety.FillColor = colWarning
			subSafety.SetText("Slope must be 0-30")
			valSafety.Refresh()
			barSafety.Refresh()
			return
		}
		a.CurrentSlope = slope

		res, train, err := a.Calculator.CalculateTrainParameters(a.CurrentLocos, a.CurrentTrain, slope)
		if err != nil {
			valSafety.Text = "ERROR"
			valSafety.Color = colDanger
			barSafety.FillColor = colDanger
			subSafety.SetText(err.Error())
			valSafety.Refresh()
			barSafety.Refresh()
			return
		}

		valWeight.Text = fmt.Sprintf("%.1f t", train.TotalWeight)
		subWeight.SetText(fmt.Sprintf("%.1fm | %d Axles | %d Wg", train.TotalLength, train.AxleCount, len(train.Wagons)))
		valBrake.Text = fmt.Sprintf("%d %%", res.BrakePercentage)
		subBrake.SetText(fmt.Sprintf("Air: %.0ft | Hand: %d%%", train.TotalBrake, res.HandBrakePercentage))

		valSpeed.Text = fmt.Sprintf("%d km/h", res.MaxSpeed)
		subSpeed.SetText(fmt.Sprintf("Slope: %d‰ | Broken: %d", slope, train.BrokenBrakeCount))
		if res.MaxSpeed > 0 {
			valSpeed.Color = colSuccess
			barSpeed.FillColor = colSuccess
		} else {
			valSpeed.Color = colDanger
			barSpeed.FillColor = colDanger
		}

		if !valRes.IsSafe {
			valSafety.Text = "CONFLICT"
			valSafety.Color = colDanger
			barSafety.FillColor = colDanger
			subSafety.SetText(fmt.Sprintf("%d danger issue(s)", len(valRes.Conflicts)))
		} else if !res.IsSafe {
			valSafety.Text = "UNSAFE"
			valSafety.Color = colDanger
			barSafety.FillColor = colDanger
			subSafety.SetText("Low braking power")
		} else {
			valSafety.Text = "SAFE"
			valSafety.Color = colSuccess
			barSafety.FillColor = colSuccess
			subSafety.SetText("Cleared to depart")
		}

		valWeight.Refresh()
		valBrake.Refresh()
		valSpeed.Refresh()
		barSpeed.Refresh()
		valSafety.Refresh()
		barSafety.Refresh()
	}

	slopeEntry.OnChanged = func(_ string) {
		refreshVisuals()
	}

	// --- 4. WAGON & RIV SEARCH PANEL ---
	wagonNumEntry := widget.NewEntry()
	if isMobile {
		wagonNumEntry.SetPlaceHolder("Wagon (6-7 digits) or RIV (13 digits)")
	} else {
		wagonNumEntry.SetPlaceHolder("Wagon No (6-7 digits, e.g. 140001) or RIV No (13 digits, e.g. 2300962910001)")
	}
	searchFeedback := widget.NewLabel("Enter 6/7-digit Wagon No or 13-digit RIV")
	searchFeedback.Wrapping = fyne.TextWrapWord

	var matchedWagon *domain.Wagon

	addWagonBtn := widget.NewButtonWithIcon("Add Wagon", theme.ContentAddIcon(), nil)
	addWagonBtn.Importance = widget.HighImportance
	addWagonBtn.Disable()

	infoBtn := widget.NewButtonWithIcon("Tech Specs", theme.InfoIcon(), func() {
		w := matchedWagon
		if w == nil {
			var err error
			w, err = a.lookupWagon(wagonNumEntry.Text)
			if err != nil {
				a.ShowError(err)
				return
			}
		}

		rivDisplay := "-"
		if w.RIVNumber > 0 {
			rivDisplay = fmt.Sprintf("%d", w.RIVNumber)
		}

		details := fmt.Sprintf(`[ FULL SPECIFICATIONS ]
Wagon No: %d | RIV No: %s
Class: %s | RIV Code: %s
Manufacturer: %s (%s) | Axles: %d
Length: %.2f m
--------------------------------------
[ WEIGHTS ]
Empty: %.1f t | Max Load: %.1f t
Full: %.1f t | Volume: %.1f m3
--------------------------------------
[ BRAKING ]
Triple Valve: %s | Auto Brake: %s
Empty Brake: %.1f t | Loaded Brake: %.1f t
Hand Brake: %s (%.1f t)
--------------------------------------
[ MECHANICAL ]
Bogie: %s | Springs: %s
Bearing: %s | Coupling: %s
Wheel: %.0f mm | Pivot Dist: %.2f m`,
			w.Number, rivDisplay, w.Type, w.RIVCode, w.Manufacturer, w.Year, w.Axles, w.Length,
			w.WeightEmpty, w.MaxCapacity, w.WeightLoaded, w.LoadVolume,
			w.ControlValveType, w.BrakeCylinderType, w.BrakeWeightEmpty, w.BrakeWeightLoaded,
			w.HandBrakeType, w.HandBrakeWeight,
			w.BogieType, w.SpringType, w.BearingType, w.CouplingType,
			w.WheelDiameter, w.BogiePivotDistance)

		lbl := widget.NewLabel(details)
		lbl.Wrapping = fyne.TextWrapWord
		scroll := container.NewVScroll(lbl)
		if isMobile {
			scroll.SetMinSize(fyne.NewSize(280, 360))
		} else {
			scroll.SetMinSize(fyne.NewSize(420, 420))
		}
		dialog.ShowCustom("Wagon Technical Sheet", "Close", scroll, a.MainWindow)
	})
	infoBtn.Disable()

	wagonNumEntry.OnChanged = func(s string) {
		matchedWagon = nil
		digits := cleanDigits(s)
		searchFeedback.SetText(decodeWagonInfo(s))

		if len(digits) == 6 || len(digits) == 7 || len(digits) == 12 || len(digits) == 13 {
			w, err := a.lookupWagon(digits)
			if err == nil {
				matchedWagon = w
				rivTag := ""
				if w.RIVNumber > 0 {
					rivTag = fmt.Sprintf(" | RIV: %d", w.RIVNumber)
				}
				searchFeedback.SetText(fmt.Sprintf("✅ #%d%s — %s | %d Axles | Full: %.1ft | Len: %.2fm",
					w.Number, rivTag, w.Type, w.Axles, w.WeightLoaded, w.Length))
				addWagonBtn.Enable()
				infoBtn.Enable()
				return
			}
			searchFeedback.SetText("❌ Not found in fleet registry")
		}
		addWagonBtn.Disable()
		infoBtn.Disable()
	}

	addWagonBtn.OnTapped = func() {
		w := matchedWagon
		if w == nil {
			var err error
			w, err = a.lookupWagon(wagonNumEntry.Text)
			if err != nil {
				a.ShowError(err)
				return
			}
		}
		if a.hasWagonNumber(w.Number) {
			a.ShowError(fmt.Errorf("wagon #%d is already in the train composition", w.Number))
			return
		}
		a.openWagonEditForm(domain.SelectedWagon{WagonSpec: *w}, -1, func() {
			wagonNumEntry.SetText("")
			matchedWagon = nil
			refreshVisuals()
		})
	}

	// --- 5. LOCOMOTIVE PANEL ---
	addLocoBtn := widget.NewButtonWithIcon("Add Loco", theme.ContentAddIcon(), func() {
		presets := domain.PresetLocomotives()
		presetNames := make([]string, 0, len(presets)+1)
		for _, p := range presets {
			presetNames = append(presetNames, p.ID)
		}
		presetNames = append(presetNames, "Custom")

		idEntry := widget.NewEntry()
		numEntry := widget.NewEntry()
		numEntry.SetPlaceHolder("e.g. 204")
		weightEntry := widget.NewEntry()
		brakeEntry := widget.NewEntry()
		lengthEntry := widget.NewEntry()
		axlesEntry := widget.NewEntry()
		hotCheck := widget.NewCheck("Hot", nil)
		hotCheck.SetChecked(true)
		brakeCheck := widget.NewCheck("Brake OK", nil)
		brakeCheck.SetChecked(true)

		applyPreset := func(name string) {
			for _, p := range presets {
				if p.ID == name {
					idEntry.SetText(p.ID)
					weightEntry.SetText(fmt.Sprintf("%.1f", p.Weight))
					brakeEntry.SetText(fmt.Sprintf("%.1f", p.BrakeWeight))
					lengthEntry.SetText(fmt.Sprintf("%.1f", p.Length))
					axlesEntry.SetText(strconv.Itoa(p.Axles))
					return
				}
			}
		}

		presetSelect := widget.NewSelect(presetNames, applyPreset)
		presetSelect.SetSelected(presets[0].ID)

		dialog.ShowForm("Add Locomotive", "Add", "Cancel", []*widget.FormItem{
			widget.NewFormItem("Preset:", presetSelect),
			widget.NewFormItem("Model:", idEntry),
			widget.NewFormItem("Number:", numEntry),
			widget.NewFormItem("Weight (t):", weightEntry),
			widget.NewFormItem("Brake (t):", brakeEntry),
			widget.NewFormItem("Length (m):", lengthEntry),
			widget.NewFormItem("Axles:", axlesEntry),
			widget.NewFormItem("Status:", container.NewHBox(hotCheck, brakeCheck)),
		}, func(ok bool) {
			if !ok {
				return
			}
			w, err := strconv.ParseFloat(cleanDigits(weightEntry.Text), 64)
			if err != nil || w <= 0 {
				a.ShowError(errors.New("invalid locomotive weight"))
				return
			}
			br, _ := strconv.ParseFloat(cleanDigits(brakeEntry.Text), 64)
			if !brakeCheck.Checked {
				br = 0
			}
			length, _ := strconv.ParseFloat(cleanDigits(lengthEntry.Text), 64)
			axles, _ := strconv.Atoi(cleanDigits(axlesEntry.Text))
			n, _ := strconv.Atoi(cleanDigits(numEntry.Text))

			newLoco := domain.Locomotive{
				ID:             strings.TrimSpace(idEntry.Text),
				Number:         n,
				Weight:         w,
				BrakeWeight:    br,
				Length:         length,
				Axles:          axles,
				IsHot:          hotCheck.Checked,
				IsBrakeHealthy: brakeCheck.Checked,
			}
			a.CurrentLocos = append(a.CurrentLocos, newLoco)
			refreshVisuals()
		}, a.MainWindow)
	})
	addLocoBtn.Importance = widget.SuccessImportance

	clearBtn := widget.NewButtonWithIcon("Clear Train", theme.DeleteIcon(), func() {
		if len(a.CurrentLocos) == 0 && len(a.CurrentTrain) == 0 {
			return
		}
		dialog.ShowConfirm("Clear Train", "Remove all locomotives and wagons?", func(ok bool) {
			if ok {
				a.CurrentLocos = nil
				a.CurrentTrain = nil
				refreshVisuals()
			}
		}, a.MainWindow)
	})
	clearBtn.Importance = widget.DangerImportance

	// --- 6. ACTION BUTTONS ---
	calcBtn := widget.NewButtonWithIcon("REPORT", theme.ConfirmIcon(), func() {
		slope, err := parseSlope()
		if err != nil {
			a.ShowError(err)
			return
		}
		a.CurrentSlope = slope

		valRes := a.Validator.ValidateCompositionDetailed(a.CurrentTrain)
		if !valRes.IsSafe {
			dialog.ShowError(errors.New("DANGEROUS GOODS CONFLICT:\n\n"+valRes.Summary), a.MainWindow)
			return
		}

		res, train, err := a.Calculator.CalculateTrainParameters(a.CurrentLocos, a.CurrentTrain, slope)
		if err != nil {
			a.ShowError(err)
			return
		}

		statusText := "✅ SAFETY PASSED"
		if !res.IsSafe {
			statusText = "❌ SAFETY FAILED"
		}
		body := fmt.Sprintf(
			"%s\n\nMax Safe Speed: %d km/h\nAir Brake: %d%% (%.1f t)\nHand Brake: %d%% (%.1f t)\nTotal Weight: %.1f t\nTotal Length: %.2f m\nTotal Axles: %d",
			statusText, res.MaxSpeed, res.BrakePercentage, train.TotalBrake,
			res.HandBrakePercentage, train.TotalHandBrake,
			train.TotalWeight, train.TotalLength, train.AxleCount,
		)
		if len(res.Warnings) > 0 {
			body += "\n\n⚠️ Warnings:\n• " + strings.Join(res.Warnings, "\n• ")
		}
		dialog.ShowInformation("Safety Report", body, a.MainWindow)
	})
	calcBtn.Importance = widget.HighImportance

	saveBtn := widget.NewButtonWithIcon("SAVE", theme.DocumentSaveIcon(), func() {
		if len(a.CurrentTrain) == 0 && len(a.CurrentLocos) == 0 {
			a.ShowError(errors.New("nothing to save: add locomotives or wagons first"))
			return
		}
		slope, err := parseSlope()
		if err != nil {
			a.ShowError(err)
			return
		}
		a.CurrentSlope = slope

		res, train, err := a.Calculator.CalculateTrainParameters(a.CurrentLocos, a.CurrentTrain, slope)
		if err != nil {
			a.ShowError(err)
			return
		}
		a.showSaveDialog(train.TotalWeight, res.MaxSpeed)
	})

	historyBtn := widget.NewButtonWithIcon("HISTORY", theme.HistoryIcon(), func() {
		a.showHistoryDialog(func() {
			slopeEntry.SetText(strconv.Itoa(a.CurrentSlope))
			refreshVisuals()
		})
	})

	pdfBtn := widget.NewButtonWithIcon("PDF", theme.FileIcon(), func() {
		if len(a.CurrentTrain) == 0 {
			a.ShowError(errors.New("add at least one wagon before generating a brake license"))
			return
		}
		slope, err := parseSlope()
		if err != nil {
			a.ShowError(err)
			return
		}
		a.CurrentSlope = slope

		valRes := a.Validator.ValidateCompositionDetailed(a.CurrentTrain)
		if !valRes.IsSafe {
			dialog.ShowError(errors.New("Cannot issue Brake License! Resolve dangerous goods conflicts first:\n\n"+valRes.Summary), a.MainWindow)
			return
		}

		res, train, err := a.Calculator.CalculateTrainParameters(a.CurrentLocos, a.CurrentTrain, slope)
		if err != nil {
			a.ShowError(err)
			return
		}

		tn := widget.NewEntry()
		dr := widget.NewEntry()
		bs := widget.NewEntry()
		org := widget.NewEntry()
		dst := widget.NewEntry()

		dialog.ShowForm("Brake License PDF", "Save PDF", "Cancel", []*widget.FormItem{
			widget.NewFormItem("Train No:", tn),
			widget.NewFormItem("Driver:", dr),
			widget.NewFormItem("Train Boss:", bs),
			widget.NewFormItem("Origin:", org),
			widget.NewFormItem("Destination:", dst),
		}, func(ok bool) {
			if !ok {
				return
			}
			info := domain.TripInfo{
				TrainNumber:   strings.TrimSpace(tn.Text),
				DriverName:    strings.TrimSpace(dr.Text),
				TrainBossName: strings.TrimSpace(bs.Text),
				Origin:        strings.TrimSpace(org.Text),
				Destination:   strings.TrimSpace(dst.Text),
			}

			saveDlg := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
				if err != nil {
					a.ShowError(err)
					return
				}
				if writer == nil {
					return
				}
				defer writer.Close()

				if err := report.NewPDFGenerator().GenerateBrakeLicenseToWriter(writer, train, res, valRes, slope, info); err != nil {
					a.ShowError(err)
					return
				}
				a.ShowInfo("Success", "PDF Brake License saved successfully!")
			}, a.MainWindow)
			saveDlg.SetFileName(report.SanitizeFilename(info.TrainNumber))
			saveDlg.Show()
		}, a.MainWindow)
	})

	// --- 7. RESPONSIVE LAYOUT ASSEMBLY (Mobile vs Desktop) ---
	var wagonCard, locoCard, trackCard, actionBar fyne.CanvasObject

	if isMobile {
		wagonCard = makeCard(colPrimary, container.NewVBox(
			widget.NewLabelWithStyle("Add Wagon (Wagon No / RIV)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			wagonNumEntry,
			container.NewGridWithColumns(2, infoBtn, addWagonBtn),
			searchFeedback,
		))

		locoCard = makeCard(colSuccess, container.NewGridWithColumns(2, addLocoBtn, clearBtn))

		trackTitle := canvas.NewText("TRAIN COMPOSITION (Tap vehicle to edit)", colMuted)
		trackTitle.TextSize = 11
		trackTitle.TextStyle = fyne.TextStyle{Bold: true}
		trackCard = makeCard(colWarning, container.NewVBox(
			trackTitle,
			a.makeLegend(true),
			widget.NewSeparator(),
			visualScroll,
		))

		actionBar = container.NewGridWithColumns(2, historyBtn, saveBtn, pdfBtn, calcBtn)

		refreshVisuals()

		// Scrollable body on mobile so everything stays crisp even with virtual keyboard open
		mobileBody := container.NewVScroll(container.NewPadded(container.NewVBox(
			headerBar,
			widget.NewSeparator(),
			kpiGrid,
			wagonCard,
			locoCard,
			trackCard,
		)))
		return container.NewBorder(nil, container.NewPadded(actionBar), nil, nil, mobileBody)
	}

	// Desktop layout (4-column KPI & action bar)
	pdfBtn.SetText("PDF LICENSE")
	calcBtn.SetText("FULL REPORT")
	addLocoBtn.SetText("Add Locomotive")

	searchRow := container.NewBorder(nil, nil, nil,
		container.NewHBox(infoBtn, addWagonBtn),
		wagonNumEntry,
	)
	wagonCard = makeCard(colPrimary, container.NewVBox(
		widget.NewLabelWithStyle("Add Wagon (by Wagon Number or 13-digit RIV)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		searchRow,
		searchFeedback,
	))

	locoCard = makeCard(colSuccess, container.NewHBox(
		widget.NewLabelWithStyle("Locomotives & Reset:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		layout.NewSpacer(),
		addLocoBtn,
		clearBtn,
	))

	trackTitle := canvas.NewText("TRAIN COMPOSITION DIAGRAM (Click any vehicle to edit / reorder)", colMuted)
	trackTitle.TextSize = 11
	trackTitle.TextStyle = fyne.TextStyle{Bold: true}
	trackCard = makeCard(colWarning, container.NewBorder(
		container.NewVBox(trackTitle, a.makeLegend(false), widget.NewSeparator()),
		nil, nil, nil,
		visualScroll,
	))

	actionBar = container.NewGridWithColumns(4, historyBtn, saveBtn, pdfBtn, calcBtn)

	topSection := container.NewVBox(
		headerBar,
		widget.NewSeparator(),
		kpiGrid,
		wagonCard,
		locoCard,
	)

	refreshVisuals()

	return container.NewPadded(container.NewBorder(
		topSection,
		actionBar,
		nil, nil,
		trackCard,
	))
}

// --- SAVE, HISTORY & EDIT DIALOGS ---

func (a *App) showSaveDialog(currentWeight float64, maxSpeed int) {
	tnEntry := widget.NewEntry()
	tnEntry.SetPlaceHolder("e.g. 4055")
	driverEntry := widget.NewEntry()

	dialog.ShowForm("Save Train Composition", "Save", "Cancel", []*widget.FormItem{
		widget.NewFormItem("Train Number:", tnEntry),
		widget.NewFormItem("Driver Name:", driverEntry),
	}, func(confirm bool) {
		if !confirm {
			return
		}
		item := domain.HistoryItem{
			TrainNumber: strings.TrimSpace(tnEntry.Text),
			DriverName:  strings.TrimSpace(driverEntry.Text),
			Slope:       a.CurrentSlope,
			TotalWeight: currentWeight,
			MaxSpeed:    maxSpeed,
			Locos:       a.CurrentLocos,
			Wagons:      a.CurrentTrain,
		}
		if err := a.HistoryRepo.SaveTrainComposition(item); err != nil {
			a.ShowError(err)
			return
		}
		a.ShowInfo("Success", "Train saved to history!")
	}, a.MainWindow)
}

func (a *App) showHistoryDialog(loadCallback func()) {
	history, err := a.HistoryRepo.GetAllHistory()
	if err != nil {
		a.ShowError(err)
		return
	}
	if len(history) == 0 {
		a.ShowInfo("History", "No saved trains yet.")
		return
	}

	var d dialog.Dialog
	var list *widget.List
	list = widget.NewList(
		func() int { return len(history) },
		func() fyne.CanvasObject {
			return container.NewBorder(nil, nil, nil,
				widget.NewButtonWithIcon("", theme.DeleteIcon(), nil),
				container.NewVBox(
					widget.NewLabelWithStyle("Train No", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
					widget.NewLabel("Details"),
				),
			)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			h := history[i]
			row := o.(*fyne.Container)
			delBtn := row.Objects[1].(*widget.Button)
			textBox := row.Objects[0].(*fyne.Container)

			lblTitle := textBox.Objects[0].(*widget.Label)
			lblDetails := textBox.Objects[1].(*widget.Label)

			dateStr := h.CreatedAt.Format("2006-01-02 15:04")
			lblTitle.SetText(fmt.Sprintf("Train #%s | %s", h.TrainNumber, h.DriverName))
			lblDetails.SetText(fmt.Sprintf("%s | %d‰ | %.0ft | %d km/h", dateStr, h.Slope, h.TotalWeight, h.MaxSpeed))

			itemID := h.ID
			delBtn.Importance = widget.DangerImportance
			delBtn.OnTapped = func() {
				dialog.ShowConfirm("Delete Record", fmt.Sprintf("Delete Train #%s from history?", h.TrainNumber), func(ok bool) {
					if ok {
						if err := a.HistoryRepo.DeleteHistory(itemID); err != nil {
							a.ShowError(err)
							return
						}
						if updated, err := a.HistoryRepo.GetAllHistory(); err == nil {
							history = updated
							list.Refresh()
						}
					}
				}, a.MainWindow)
			}
		},
	)

	list.OnSelected = func(id widget.ListItemID) {
		if id < 0 || id >= len(history) {
			return
		}
		selected := history[id]
		dialog.ShowConfirm("Load Train?", fmt.Sprintf("Load Train #%s?\nCurrent unsaved changes will be lost.", selected.TrainNumber), func(b bool) {
			if b {
				a.CurrentLocos = selected.Locos
				a.CurrentTrain = selected.Wagons
				a.CurrentSlope = selected.Slope
				loadCallback()
				if d != nil {
					d.Hide()
				}
			}
			list.Unselect(id)
		}, a.MainWindow)
	}

	d = dialog.NewCustom("Saved Trains History", "Close", container.NewMax(list), a.MainWindow)
	if !fyne.CurrentDevice().IsMobile() {
		d.Resize(fyne.NewSize(520, 600))
	} else {
		d.Resize(fyne.NewSize(340, 500))
	}
	d.Show()
}

func (a *App) openWagonEditForm(wagon domain.SelectedWagon, index int, refresh func()) {
	var d dialog.Dialog

	dangerCodes := []string{"1", "2b", "2a", "2at", "3a", "3bc", "4-1", "4-2", "4-3", "5-1", "5-2", "6-1", "6-1 HCN", "6-2", "7", "8", "9"}
	descs := a.Validator.GetDangerDescriptions()
	dangerDescLbl := widget.NewLabel("")
	dangerDescLbl.Wrapping = fyne.TextWrapWord

	checkDangerous := widget.NewCheck("Dangerous Goods", nil)
	dangerSelect := widget.NewSelect(dangerCodes, func(code string) {
		if desc, ok := descs[code]; ok && desc != "" {
			dangerDescLbl.SetText("Cargo: " + desc)
		} else {
			dangerDescLbl.SetText("")
		}
	})

	syncDangerControls := func(loaded, dangerous bool) {
		if !loaded {
			checkDangerous.SetChecked(false)
			checkDangerous.Disable()
			dangerSelect.Disable()
			dangerDescLbl.SetText("")
			return
		}
		checkDangerous.Enable()
		if dangerous {
			dangerSelect.Enable()
		} else {
			dangerSelect.Disable()
			dangerDescLbl.SetText("")
		}
	}

	loadRadio := widget.NewRadioGroup([]string{"Empty", "Loaded"}, func(s string) {
		syncDangerControls(s == "Loaded", checkDangerous.Checked)
	})
	checkDangerous.OnChanged = func(b bool) {
		syncDangerControls(loadRadio.Selected == "Loaded", b)
	}

	checkMainBrake := widget.NewCheck("Air Brake Healthy", nil)
	checkHandBrake := widget.NewCheck("Hand Brake Healthy", nil)
	checkHandle := widget.NewCheck("Brake Handle Healthy", nil)

	if index >= 0 {
		if wagon.IsLoaded {
			loadRadio.SetSelected("Loaded")
		} else {
			loadRadio.SetSelected("Empty")
		}
		checkMainBrake.SetChecked(wagon.IsMainBrakeHealthy)
		checkHandBrake.SetChecked(wagon.IsHandBrakeHealthy)
		checkHandle.SetChecked(wagon.IsBrakeHandleHealthy)
		checkDangerous.SetChecked(wagon.HasDangerousGoods)
		if wagon.DangerousGoodsCode != "" {
			dangerSelect.SetSelected(wagon.DangerousGoodsCode)
		}
		syncDangerControls(wagon.IsLoaded, wagon.HasDangerousGoods)
	} else {
		loadRadio.SetSelected("Loaded")
		checkMainBrake.SetChecked(true)
		checkHandBrake.SetChecked(true)
		checkHandle.SetChecked(true)
		checkDangerous.SetChecked(false)
		syncDangerControls(true, false)
	}

	closeDialog := func() {
		if d != nil {
			d.Hide()
		}
	}

	var extraButtons []fyne.CanvasObject
	if index >= 0 {
		btnDelete := widget.NewButtonWithIcon("Remove", theme.DeleteIcon(), func() {
			a.CurrentTrain = append(a.CurrentTrain[:index], a.CurrentTrain[index+1:]...)
			refresh()
			closeDialog()
		})
		btnDelete.Importance = widget.DangerImportance

		btnLeft := widget.NewButtonWithIcon("", theme.NavigateBackIcon(), func() {
			if index > 0 {
				a.CurrentTrain[index], a.CurrentTrain[index-1] = a.CurrentTrain[index-1], a.CurrentTrain[index]
				refresh()
				closeDialog()
			}
		})
		btnRight := widget.NewButtonWithIcon("", theme.NavigateNextIcon(), func() {
			if index < len(a.CurrentTrain)-1 {
				a.CurrentTrain[index], a.CurrentTrain[index+1] = a.CurrentTrain[index+1], a.CurrentTrain[index]
				refresh()
				closeDialog()
			}
		})
		extraButtons = append(extraButtons, btnLeft, btnRight, layout.NewSpacer(), btnDelete)
	}

	saveBtn := widget.NewButtonWithIcon("Apply Changes", theme.DocumentSaveIcon(), func() {
		if checkDangerous.Checked && strings.TrimSpace(dangerSelect.Selected) == "" {
			a.ShowError(errors.New("please select a dangerous goods hazard code"))
			return
		}
		updated := wagon
		updated.IsLoaded = loadRadio.Selected == "Loaded"
		updated.IsMainBrakeHealthy = checkMainBrake.Checked
		updated.IsHandBrakeHealthy = checkHandBrake.Checked
		updated.IsBrakeHandleHealthy = checkHandle.Checked
		updated.HasDangerousGoods = updated.IsLoaded && checkDangerous.Checked
		if updated.HasDangerousGoods {
			updated.DangerousGoodsCode = dangerSelect.Selected
		} else {
			updated.DangerousGoodsCode = ""
		}
		updated.RecalculateEffective()

		if index == -1 {
			a.CurrentTrain = append(a.CurrentTrain, updated)
		} else {
			a.CurrentTrain[index] = updated
		}
		refresh()
		closeDialog()
	})
	saveBtn.Importance = widget.HighImportance

	form := widget.NewForm(
		widget.NewFormItem("Load:", loadRadio),
		widget.NewFormItem("Brakes:", container.NewVBox(checkMainBrake, checkHandBrake, checkHandle)),
		widget.NewFormItem("Hazard:", container.NewVBox(checkDangerous, dangerSelect, dangerDescLbl)),
	)

	content := container.NewVScroll(container.NewVBox(form, widget.NewSeparator(), container.NewHBox(extraButtons...), widget.NewSeparator(), saveBtn))
	d = dialog.NewCustom("Wagon #"+strconv.Itoa(wagon.WagonSpec.Number), "Cancel", content, a.MainWindow)
	if !fyne.CurrentDevice().IsMobile() {
		d.Resize(fyne.NewSize(420, 560))
	} else {
		d.Resize(fyne.NewSize(330, 480))
	}
	d.Show()
}

func (a *App) showLocoActions(loco domain.Locomotive, index int, refresh func()) {
	var d dialog.Dialog
	btnDelete := widget.NewButtonWithIcon("Remove Locomotive", theme.DeleteIcon(), func() {
		a.CurrentLocos = append(a.CurrentLocos[:index], a.CurrentLocos[index+1:]...)
		refresh()
		if d != nil {
			d.Hide()
		}
	})
	btnDelete.Importance = widget.DangerImportance

	status := "Active (Hot)"
	if !loco.IsHot {
		status = "Towed (Cold)"
	}
	info := widget.NewLabel(fmt.Sprintf(
		"Locomotive #%d\nModel: %s\nStatus: %s\nWeight: %.1f t | Brake: %.1f t\nLength: %.1f m | Axles: %d",
		loco.Number, loco.ID, status, loco.Weight, loco.BrakeWeight, loco.EffectiveLength(), loco.EffectiveAxles(),
	))
	d = dialog.NewCustom("Locomotive Options", "Close", container.NewVBox(info, widget.NewSeparator(), btnDelete), a.MainWindow)
	d.Show()
}