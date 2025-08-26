package export

import (
	"fmt"
	"net/http"
	"time"

	"oracle-object-finder/internal/oracle"

	"github.com/xuri/excelize/v2"
)

type Meta struct {
	ObjectType string
	Pattern    string
	Targets    []string
	Errors     []string
}

func WriteXLSX(w http.ResponseWriter, rows []oracle.Row, meta Meta) error {
	filename := fmt.Sprintf("oracle_find_%s.xlsx", time.Now().Format("20060102_150405"))
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	f := excelize.NewFile()
	const sheet = "Results"
	f.SetSheetName("Sheet1", sheet)

	headers := []string{"DB", "TYPE", "OWNER/USER", "NAME", "HOST"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}
	for i, r := range rows {
		_ = f.SetCellValue(sheet, fmt.Sprintf("A%d", i+2), r.DB)
		_ = f.SetCellValue(sheet, fmt.Sprintf("B%d", i+2), r.Type)
		_ = f.SetCellValue(sheet, fmt.Sprintf("C%d", i+2), r.Owner)
		_ = f.SetCellValue(sheet, fmt.Sprintf("D%d", i+2), r.Name)
		_ = f.SetCellValue(sheet, fmt.Sprintf("E%d", i+2), r.Host)
	}
	if style, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}}); err == nil {
		_ = f.SetCellStyle(sheet, "A1", "E1", style)
	}
	_ = f.SetPanes(sheet, &excelize.Panes{Freeze: true, Split: true, YSplit: 1})
	_ = f.SetColWidth(sheet, "A", "A", 16)
	_ = f.SetColWidth(sheet, "B", "B", 14)
	_ = f.SetColWidth(sheet, "C", "C", 24)
	_ = f.SetColWidth(sheet, "D", "D", 36)
	_ = f.SetColWidth(sheet, "E", "E", 34)

	// Errors
	if len(meta.Errors) > 0 {
		const es = "Errors"
		_, _ = f.NewSheet(es)
		_ = f.SetCellValue(es, "A1", "Errors")
		for i, e := range meta.Errors {
			_ = f.SetCellValue(es, fmt.Sprintf("A%d", i+2), e)
		}
	}

	// Meta
	const ms = "Meta"
	_, _ = f.NewSheet(ms)
	_ = f.SetCellValue(ms, "A1", "ObjectType")
	_ = f.SetCellValue(ms, "B1", meta.ObjectType)
	_ = f.SetCellValue(ms, "A2", "Pattern")
	_ = f.SetCellValue(ms, "B2", meta.Pattern)
	_ = f.SetCellValue(ms, "A3", "Targets")
	for i, t := range meta.Targets {
		_ = f.SetCellValue(ms, fmt.Sprintf("B%d", i+3), t)
	}

	return f.Write(w)
}
