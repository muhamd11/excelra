package services

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/muhamd11/excelra/interfaces"
	"github.com/muhamd11/excelra/models"
	"github.com/xuri/excelize/v2"
)

// ExcelFileReader reads Excel files and converts them to structured data
type ExcelFileReader struct {
	dataTableService interfaces.DataTableService
}

// NewExcelFileReader creates a new ExcelFileReader instance
func NewExcelFileReader() interfaces.ExcelFileReader {
	return &ExcelFileReader{
		dataTableService: NewDataTableService(),
	}
}

// ReadExcelFileToDataTable reads an Excel file and returns its data as a DataTable
func (r *ExcelFileReader) ReadExcelFileToDataTable(file []byte) (*models.DataTable, error) {
	if len(file) == 0 {
		return nil, fmt.Errorf("file is empty")
	}

	// Validate file extension by checking magic bytes or trying to open
	reader := bytes.NewReader(file)
	f, err := excelize.OpenReader(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to read Excel file: %w", err)
	}
	defer f.Close()

	// Get the first sheet
	sheetList := f.GetSheetList()
	if len(sheetList) == 0 {
		return nil, fmt.Errorf("Excel file contains no sheets")
	}

	sheetName := sheetList[0]
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("failed to read rows from sheet: %w", err)
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("Excel file contains no data rows")
	}

	// Normalize rows
	normalizedRows := r.normalizeRows(rows)

	// Create DataTable
	table := r.dataTableService.Create("ImportedData")
	table.HasHeader = true

	// First row is headers
	if len(normalizedRows) > 0 {
		headers := normalizedRows[0]
		headerRow := r.dataTableService.AddRow(table, true)
		for i, header := range headers {
			r.dataTableService.SetCell(table, headerRow.Index, i, header)
			// Add column
			r.dataTableService.AddColumn(table, header)
		}

		// Add data rows
		for i := 1; i < len(normalizedRows); i++ {
			row := r.dataTableService.AddRow(table, false)
			for j, cellValue := range normalizedRows[i] {
				r.dataTableService.SetCell(table, row.Index, j, cellValue)
			}
		}
	}

	return table, nil
}

// ReadExcelFile reads an Excel file and returns its data as a 2D slice (legacy method)
func (r *ExcelFileReader) ReadExcelFile(file []byte) ([][]string, error) {
	if len(file) == 0 {
		return nil, fmt.Errorf("file is empty")
	}

	// Validate file extension by checking magic bytes or trying to open
	reader := bytes.NewReader(file)
	f, err := excelize.OpenReader(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to read Excel file: %w", err)
	}
	defer f.Close()

	// Get the first sheet
	sheetList := f.GetSheetList()
	if len(sheetList) == 0 {
		return nil, fmt.Errorf("Excel file contains no sheets")
	}

	sheetName := sheetList[0]
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("failed to read rows from sheet: %w", err)
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("Excel file contains no data rows")
	}

	// Clean up empty rows and normalize column count
	return r.normalizeRows(rows), nil
}

func (r *ExcelFileReader) normalizeRows(rows [][]string) [][]string {
	normalized := make([][]string, 0, len(rows))
	maxCols := 0

	// Find max columns
	for _, row := range rows {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}

	// Normalize all rows to have the same column count
	for _, row := range rows {
		normalizedRow := make([]string, maxCols)
		copy(normalizedRow, row)
		// Trim whitespace from cells
		for i := range normalizedRow {
			normalizedRow[i] = strings.TrimSpace(normalizedRow[i])
		}
		normalized = append(normalized, normalizedRow)
	}

	return normalized
}

