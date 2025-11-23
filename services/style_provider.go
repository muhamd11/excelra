package services

import (
	"fmt"

	"github.com/muhamd11/excelra/interfaces"
	"github.com/xuri/excelize/v2"
)

// ExcelStyleProvider provides predefined cell styles for Excel workbooks
type ExcelStyleProvider struct{}

// NewExcelStyleProvider creates a new ExcelStyleProvider instance
func NewExcelStyleProvider() interfaces.ExcelStyleProvider {
	return &ExcelStyleProvider{}
}

// CreateStyles creates cell styles for headers and data rows
func (sp *ExcelStyleProvider) CreateStyles(file interface{}) (headerStyleID int, dataStyleID int, alternateRowStyleID int, err error) {
	excelFile, ok := file.(*excelize.File)
	if !ok {
		return 0, 0, 0, fmt.Errorf("file must be *excelize.File")
	}
	// Header style - bold, white text, dark blue background
	headerStyleID, err = excelFile.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:   true,
			Size:   12,
			Family: "Calibri",
			Color:  "#FFFFFF",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"#1F4E78"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Border: []excelize.Border{
			{Type: "left", Color: "#1F4E78", Style: 2},
			{Type: "top", Color: "#1F4E78", Style: 2},
			{Type: "bottom", Color: "#1F4E78", Style: 2},
			{Type: "right", Color: "#1F4E78", Style: 2},
		},
	})
	if err != nil {
		return 0, 0, 0, err
	}

	// Data style - normal text, light borders
	dataStyleID, err = excelFile.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Size:   11,
			Family: "Calibri",
		},
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "center",
		},
		Border: []excelize.Border{
			{Type: "left", Color: "#D3D3D3", Style: 1},
			{Type: "top", Color: "#D3D3D3", Style: 1},
			{Type: "bottom", Color: "#D3D3D3", Style: 1},
			{Type: "right", Color: "#D3D3D3", Style: 1},
		},
	})
	if err != nil {
		return 0, 0, 0, err
	}

	// Alternate row style - light gray background
	alternateRowStyleID, err = excelFile.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Size:   11,
			Family: "Calibri",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"#D3D3D3"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "center",
		},
		Border: []excelize.Border{
			{Type: "left", Color: "#D3D3D3", Style: 1},
			{Type: "top", Color: "#D3D3D3", Style: 1},
			{Type: "bottom", Color: "#D3D3D3", Style: 1},
			{Type: "right", Color: "#D3D3D3", Style: 1},
		},
	})
	if err != nil {
		return 0, 0, 0, err
	}

	return headerStyleID, dataStyleID, alternateRowStyleID, nil
}

