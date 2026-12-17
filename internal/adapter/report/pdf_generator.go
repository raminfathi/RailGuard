package report

import (
	"fmt"
	"io"
	"os"
	"railguard/internal/core/domain"
	"strings"
	"time"

	"github.com/jung-kurt/gofpdf"
)

type PDFGenerator struct{}

func NewPDFGenerator() *PDFGenerator {
	return &PDFGenerator{}
}

// SanitizeFilename builds a safe filename for Desktop & Android file dialogs.
func SanitizeFilename(trainNumber string) string {
	clean := strings.TrimSpace(trainNumber)
	replacer := strings.NewReplacer("/", "_", "\\", "_", ":", "_", "*", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "|", "_", " ", "_")
	clean = replacer.Replace(clean)
	if clean == "" {
		clean = time.Now().Format("20060102_1504")
	}
	return fmt.Sprintf("BrakeLicense_%s.pdf", clean)
}

// GenerateBrakeLicense writes the PDF to a file path.
func (g *PDFGenerator) GenerateBrakeLicense(
	filePath string,
	train *domain.Train,
	res *domain.CalculationResult,
	val domain.ValidationResult,
	slope int,
	info domain.TripInfo,
) error {
	f, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer f.Close()
	return g.GenerateBrakeLicenseToWriter(f, train, res, val, slope, info)
}

// GenerateBrakeLicenseToWriter writes the PDF to any io.Writer (works with Fyne FileSave on Android & Desktop).
func (g *PDFGenerator) GenerateBrakeLicenseToWriter(
	w io.Writer,
	train *domain.Train,
	res *domain.CalculationResult,
	val domain.ValidationResult,
	slope int,
	info domain.TripInfo,
) error {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(10, 12, 10)
	pdf.AddPage()

	// --- 1. Header ---
	pdf.SetFont("Arial", "B", 16)
	pdf.CellFormat(190, 10, "RAILWAY BRAKE LICENSE & SAFETY CERTIFICATE", "0", 1, "C", false, 0, "")
	pdf.SetFont("Arial", "", 10)
	pdf.CellFormat(190, 6, "Islamic Republic of Iran Railways - RailGuard Pro", "0", 1, "C", false, 0, "")
	pdf.Ln(6)

	// --- 2. Trip Information ---
	locoNums := make([]string, 0, len(train.Locomotives))
	for _, l := range train.Locomotives {
		locoNums = append(locoNums, fmt.Sprintf("%s #%d", l.ID, l.Number))
	}
	locoStr := "-"
	if len(locoNums) > 0 {
		locoStr = strings.Join(locoNums, ", ")
	}

	writePair := func(k1, v1, k2, v2 string) {
		pdf.SetFont("Arial", "B", 9)
		pdf.Cell(28, 7, k1)
		pdf.SetFont("Arial", "", 9)
		pdf.Cell(67, 7, v1)
		pdf.SetFont("Arial", "B", 9)
		pdf.Cell(28, 7, k2)
		pdf.SetFont("Arial", "", 9)
		pdf.Cell(67, 7, v2)
		pdf.Ln(7)
	}

	writePair("Date:", time.Now().Format("2006-01-02"), "Time:", time.Now().Format("15:04:05"))
	writePair("Train No:", info.TrainNumber, "Track Slope:", fmt.Sprintf("%d permil", slope))
	writePair("Origin:", info.Origin, "Destination:", info.Destination)
	writePair("Driver:", info.DriverName, "Train Boss:", info.TrainBossName)
	writePair("Locomotives:", locoStr, "Broken Brakes:", fmt.Sprintf("%d wagon(s)", train.BrokenBrakeCount))
	pdf.Ln(5)

	// --- 3. Technical Summary Table ---
	colW := []float64{32, 32, 42, 42, 42}
	headers := []string{"Total Axles", "Total Wagons", "Total Weight (t)", "Total Length (m)", "Max Speed (km/h)"}
	pdf.SetFont("Arial", "B", 9)
	pdf.SetFillColor(225, 228, 235)
	for i, h := range headers {
		pdf.CellFormat(colW[i], 9, h, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)

	pdf.SetFont("Arial", "", 11)
	pdf.CellFormat(colW[0], 10, fmt.Sprintf("%d", train.AxleCount), "1", 0, "C", false, 0, "")
	pdf.CellFormat(colW[1], 10, fmt.Sprintf("%d", len(train.Wagons)), "1", 0, "C", false, 0, "")
	pdf.CellFormat(colW[2], 10, fmt.Sprintf("%.2f", train.TotalWeight), "1", 0, "C", false, 0, "")
	pdf.CellFormat(colW[3], 10, fmt.Sprintf("%.2f", train.TotalLength), "1", 0, "C", false, 0, "")
	pdf.SetFont("Arial", "B", 11)
	pdf.CellFormat(colW[4], 10, fmt.Sprintf("%d", res.MaxSpeed), "1", 0, "C", false, 0, "")
	pdf.Ln(14)

	// --- 4. Brake & Safety Performance ---
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(190, 7, "BRAKE & DANGEROUS GOODS COMPLIANCE:", "0", 1, "L", false, 0, "")
	pdf.SetFont("Arial", "", 9)
	pdf.CellFormat(95, 6, fmt.Sprintf("Total Air Brake Weight: %.2f t (%d%%)", train.TotalBrake, res.BrakePercentage), "0", 0, "L", false, 0, "")
	pdf.CellFormat(95, 6, fmt.Sprintf("Total Hand Brake Weight: %.2f t (%d%%)", train.TotalHandBrake, res.HandBrakePercentage), "0", 1, "L", false, 0, "")

	dangerStatus := "PASSED (NO CONFLICTS)"
	if !val.IsSafe {
		dangerStatus = "FAILED (CONFLICTS DETECTED)"
	}
	pdf.CellFormat(190, 6, fmt.Sprintf("Dangerous Goods Check: %s", dangerStatus), "0", 1, "L", false, 0, "")

	overallSafe := res.IsSafe && val.IsSafe
	status := "REJECTED (UNSAFE TO DEPART)"
	if overallSafe {
		status = "ACCEPTED (SAFE TO DEPART)"
		pdf.SetTextColor(0, 128, 0)
	} else {
		pdf.SetTextColor(200, 0, 0)
	}
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(190, 7, fmt.Sprintf("Final Dispatch Status: %s", status), "0", 1, "L", false, 0, "")
	pdf.SetTextColor(0, 0, 0)
	pdf.Ln(4)

	// --- 5. Wagon Consist Table ---
	if len(train.Wagons) > 0 {
		pdf.SetFont("Arial", "B", 10)
		pdf.CellFormat(190, 7, "TRAIN CONSIST (WAGON LIST):", "0", 1, "L", false, 0, "")

		cw := []float64{12, 28, 16, 22, 24, 24, 32, 32}
		ch := []string{"#", "Wagon No", "Axles", "Load", "Air Brake", "Hazard", "Weight (t)", "Brake (t)"}

		drawHeader := func() {
			pdf.SetFont("Arial", "B", 8)
			pdf.SetFillColor(235, 238, 242)
			for i, h := range ch {
				pdf.CellFormat(cw[i], 7, h, "1", 0, "C", true, 0, "")
			}
			pdf.Ln(-1)
		}

		drawHeader()
		pdf.SetFont("Arial", "", 8)
		for idx, sw := range train.Wagons {
			if pdf.GetY() > 265 {
				pdf.AddPage()
				drawHeader()
				pdf.SetFont("Arial", "", 8)
			}

			loadStr := "Empty"
			if sw.IsLoaded {
				loadStr = "Loaded"
			}
			brakeStr := "OK"
			if !sw.IsMainBrakeHealthy {
				brakeStr = "ISOLATED"
			}
			hazardStr := "-"
			if sw.HasDangerousGoods {
				hazardStr = sw.DangerousGoodsCode
			}

			pdf.CellFormat(cw[0], 6, fmt.Sprintf("%d", idx+1), "1", 0, "C", false, 0, "")
			pdf.CellFormat(cw[1], 6, fmt.Sprintf("%d", sw.WagonSpec.Number), "1", 0, "C", false, 0, "")
			pdf.CellFormat(cw[2], 6, fmt.Sprintf("%d", sw.WagonSpec.Axles), "1", 0, "C", false, 0, "")
			pdf.CellFormat(cw[3], 6, loadStr, "1", 0, "C", false, 0, "")
			pdf.CellFormat(cw[4], 6, brakeStr, "1", 0, "C", false, 0, "")
			pdf.CellFormat(cw[5], 6, hazardStr, "1", 0, "C", false, 0, "")
			pdf.CellFormat(cw[6], 6, fmt.Sprintf("%.1f", sw.EffectiveWeight), "1", 0, "C", false, 0, "")
			pdf.CellFormat(cw[7], 6, fmt.Sprintf("%.1f", sw.EffectiveBrakeWeight), "1", 0, "C", false, 0, "")
			pdf.Ln(-1)
		}
		pdf.Ln(8)
	}

	// --- 6. Signatures ---
	if pdf.GetY() > 255 {
		pdf.AddPage()
	}
	pdf.SetFont("Arial", "I", 8)
	pdf.CellFormat(190, 5, "I certify that the brake test and dangerous goods inspection have been performed according to regulations.", "0", 1, "C", false, 0, "")
	pdf.Ln(12)

	y := pdf.GetY()
	pdf.Line(20, y, 85, y)
	pdf.Line(125, y, 190, y)
	pdf.Ln(2)
	pdf.SetFont("Arial", "B", 9)
	pdf.CellFormat(95, 5, "Train Examiner / Technical Officer", "0", 0, "C", false, 0, "")
	pdf.CellFormat(95, 5, "Train Boss / Station Master", "0", 1, "C", false, 0, "")

	return pdf.Output(w)
}
