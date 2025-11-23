package interfaces

import "github.com/muhamd11/excelra/models"

// ExcelFileReader reads Excel files and converts them to structured data
type ExcelFileReader interface {
	// ReadExcelFileToDataTable reads an Excel file and returns its data as a DataTable
	// file: Excel file bytes
	// Returns: DataTable with headers and data rows
	ReadExcelFileToDataTable(file []byte) (*models.DataTable, error)

	// ReadExcelFile reads an Excel file and returns its data as a 2D slice (legacy method)
	// file: Excel file bytes
	// Returns: 2D slice where first row is headers, subsequent rows are data
	ReadExcelFile(file []byte) ([][]string, error)
}

