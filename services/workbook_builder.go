package services

import (
	"fmt"

	"github.com/muhamd11/excelra/interfaces"
	"github.com/muhamd11/excelra/models"
	"github.com/xuri/excelize/v2"
)

// ExcelWorkbookBuilder builds Excel workbooks from structured data with styling
type ExcelWorkbookBuilder struct {
	styleProvider interfaces.ExcelStyleProvider
}

// NewExcelWorkbookBuilder creates a new ExcelWorkbookBuilder instance
func NewExcelWorkbookBuilder(styleProvider interfaces.ExcelStyleProvider) interfaces.ExcelWorkbookBuilder {
	return &ExcelWorkbookBuilder{
		styleProvider: styleProvider,
	}
}

// CreateWorkbookFromDataTable creates an Excel workbook from a DataTable
func (b *ExcelWorkbookBuilder) CreateWorkbookFromDataTable(table *models.DataTable) (*excelize.File, error) {
	file := excelize.NewFile()

	sheetName := "Sheet1"
	// Delete default sheet and create new one
	file.DeleteSheet("Sheet1")
	index, err := file.NewSheet(sheetName)
	if err != nil {
		return nil, fmt.Errorf("failed to create sheet: %w", err)
	}
	file.SetActiveSheet(index)

	// Create styles
	headerStyleID, dataStyleID, alternateRowStyleID, err := b.styleProvider.CreateStyles(file)
	if err != nil {
		return nil, fmt.Errorf("failed to create styles: %w", err)
	}

	// Get header row
	var headerRow *models.Row
	startDataRow := 0
	if table.HasHeader && len(table.Rows) > 0 {
		headerRow = table.Rows[0]
		startDataRow = 1
	} else if len(table.Columns) > 0 {
		// Create header from column names
		headerRow = models.NewRow(0, true)
		for i, col := range table.Columns {
			cell := models.NewCell(col.Name, 0, i)
			headerRow.AddCell(cell)
		}
	}

	// Create header row in Excel
	if headerRow != nil {
		if err := b.createHeaderRowFromDataTable(file, sheetName, headerRow, headerStyleID); err != nil {
			return nil, err
		}
	}

	// Create data rows
	if err := b.createDataRowsFromDataTable(file, sheetName, table.Rows[startDataRow:], dataStyleID, alternateRowStyleID); err != nil {
		return nil, err
	}

	// Format sheet
	columnCount := len(table.Columns)
	if columnCount == 0 && len(table.Rows) > 0 {
		// Get max column count from rows
		for _, row := range table.Rows {
			if len(row.Cells) > columnCount {
				columnCount = len(row.Cells)
			}
		}
	}
	if err := b.formatSheet(file, sheetName, columnCount); err != nil {
		return nil, err
	}

	return file, nil
}

func (b *ExcelWorkbookBuilder) createHeaderRowFromDataTable(file *excelize.File, sheetName string, headerRow *models.Row, styleID int) error {
	// Set header row height
	if err := file.SetRowHeight(sheetName, 1, 30); err != nil {
		return err
	}

	// Write headers
	for i, cell := range headerRow.Cells {
		if cell == nil {
			continue
		}
		cellName, err := excelize.CoordinatesToCellName(i+1, 1)
		if err != nil {
			return err
		}

		if err := file.SetCellValue(sheetName, cellName, cell.GetValue()); err != nil {
			return err
		}

		if err := file.SetCellStyle(sheetName, cellName, cellName, styleID); err != nil {
			return err
		}
	}

	return nil
}

func (b *ExcelWorkbookBuilder) createDataRowsFromDataTable(file *excelize.File, sheetName string, rows []*models.Row, dataStyleID, alternateRowStyleID int) error {
	for rowIndex, row := range rows {
		excelRowIndex := rowIndex + 2 // Start from row 2 (row 1 is header)

		// Set row height
		if err := file.SetRowHeight(sheetName, excelRowIndex, 20); err != nil {
			return err
		}

		// Choose style based on row index (alternating)
		styleID := dataStyleID
		if rowIndex%2 == 1 {
			styleID = alternateRowStyleID
		}

		// Write cells
		for colIndex, cell := range row.Cells {
			if cell == nil {
				continue
			}
			cellName, err := excelize.CoordinatesToCellName(colIndex+1, excelRowIndex)
			if err != nil {
				return err
			}

			if err := file.SetCellValue(sheetName, cellName, cell.GetValue()); err != nil {
				return err
			}

			if err := file.SetCellStyle(sheetName, cellName, cellName, styleID); err != nil {
				return err
			}
		}
	}

	return nil
}

// CreateWorkbook creates an Excel workbook from structured data (legacy method)
func (b *ExcelWorkbookBuilder) CreateWorkbook(headers []string, data [][]string) (*excelize.File, error) {
	file := excelize.NewFile()

	sheetName := "Sheet1"
	// Delete default sheet and create new one
	file.DeleteSheet("Sheet1")
	index, err := file.NewSheet(sheetName)
	if err != nil {
		return nil, fmt.Errorf("failed to create sheet: %w", err)
	}
	file.SetActiveSheet(index)

	// Create styles
	headerStyleID, dataStyleID, alternateRowStyleID, err := b.styleProvider.CreateStyles(file)
	if err != nil {
		return nil, fmt.Errorf("failed to create styles: %w", err)
	}

	// Create header row
	if err := b.createHeaderRow(file, sheetName, headers, headerStyleID); err != nil {
		return nil, err
	}

	// Create data rows
	if err := b.createDataRows(file, sheetName, data, dataStyleID, alternateRowStyleID); err != nil {
		return nil, err
	}

	// Format sheet
	if err := b.formatSheet(file, sheetName, len(headers)); err != nil {
		return nil, err
	}

	return file, nil
}

func (b *ExcelWorkbookBuilder) createHeaderRow(file *excelize.File, sheetName string, headers []string, styleID int) error {
	// Set header row height
	if err := file.SetRowHeight(sheetName, 1, 30); err != nil {
		return err
	}

	// Write headers
	for i, header := range headers {
		cellName, err := excelize.CoordinatesToCellName(i+1, 1)
		if err != nil {
			return err
		}

		if err := file.SetCellValue(sheetName, cellName, header); err != nil {
			return err
		}

		if err := file.SetCellStyle(sheetName, cellName, cellName, styleID); err != nil {
			return err
		}
	}

	return nil
}

func (b *ExcelWorkbookBuilder) createDataRows(file *excelize.File, sheetName string, data [][]string, dataStyleID, alternateRowStyleID int) error {
	for rowIndex, row := range data {
		excelRowIndex := rowIndex + 2 // Start from row 2 (row 1 is header)

		// Set row height
		if err := file.SetRowHeight(sheetName, excelRowIndex, 20); err != nil {
			return err
		}

		// Choose style based on row index (alternating)
		styleID := dataStyleID
		if rowIndex%2 == 1 {
			styleID = alternateRowStyleID
		}

		// Write cells
		for colIndex, cellValue := range row {
			cellName, err := excelize.CoordinatesToCellName(colIndex+1, excelRowIndex)
			if err != nil {
				return err
			}

			if err := file.SetCellValue(sheetName, cellName, cellValue); err != nil {
				return err
			}

			if err := file.SetCellStyle(sheetName, cellName, cellName, styleID); err != nil {
				return err
			}
		}
	}

	return nil
}

func (b *ExcelWorkbookBuilder) formatSheet(file *excelize.File, sheetName string, columnCount int) error {
	// Auto-size columns by calculating approximate width based on content
	for i := 1; i <= columnCount; i++ {
		colName, err := excelize.ColumnNumberToName(i)
		if err != nil {
			return err
		}

		// Calculate max width needed for this column
		maxWidth := 10.0 // Minimum width
		
		// Check header
		cellName, _ := excelize.CoordinatesToCellName(i, 1)
		headerValue, _ := file.GetCellValue(sheetName, cellName)
		if len(headerValue) > int(maxWidth) {
			maxWidth = float64(len(headerValue))
		}

		// Check data cells (sample first 100 rows for performance)
		rows, _ := file.GetRows(sheetName)
		for rowIdx := 1; rowIdx < len(rows) && rowIdx < 101; rowIdx++ {
			if i-1 < len(rows[rowIdx]) {
				cellValue := rows[rowIdx][i-1]
				if len(cellValue) > int(maxWidth) {
					maxWidth = float64(len(cellValue))
				}
			}
		}

		// Set width with some padding (add 2 for padding)
		width := maxWidth + 2
		if width < 10 {
			width = 10
		}
		if width > 50 {
			width = 50 // Cap at 50 to avoid extremely wide columns
		}

		if err := file.SetColWidth(sheetName, colName, colName, width); err != nil {
			return err
		}
	}

	// Freeze panes (freeze first row)
	if err := file.SetPanes(sheetName, &excelize.Panes{
		Freeze:      true,
		Split:       false,
		XSplit:      0,
		YSplit:      1,
		TopLeftCell: "A2",
		ActivePane:  "bottomLeft",
		Selection: []excelize.Selection{
			{SQRef: "A2", ActiveCell: "A2"},
		},
	}); err != nil {
		return err
	}

	return nil
}

