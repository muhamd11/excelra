package interfaces

import "github.com/muhamd11/excelra/models"

// ExcelService provides methods for importing and exporting Excel files with automatic object mapping
type ExcelService interface {
	// ExportToExcelFromStructs exports a list of objects to an Excel file using struct tags (simplified method)
	// data: List of objects to export (must be a slice with Excel tags)
	// fileName: Name of the output file (optional, defaults to auto-generated)
	// Returns: Relative path to the generated Excel file
	ExportToExcelFromStructs(data interface{}, fileName string) (string, error)

	// ExportToExcel exports a list of objects to an Excel file with custom column names (legacy method)
	// data: List of objects to export (must be a slice)
	// tableName: Name for the data table (optional, defaults to "ExportData")
	// fileName: Name of the output file (optional, defaults to auto-generated)
	// Returns: Relative path to the generated Excel file
	ExportToExcel(data interface{}, tableName, fileName string) (string, error)

	// ImportFromExcel imports data from an Excel file and maps it to a list of objects
	// excelFile: Excel file bytes to import
	// result: Pointer to slice where results will be stored (must have Excel tags)
	// Returns: Error if any
	ImportFromExcel(excelFile []byte, result interface{}) error

	// ExportDataTable exports a DataTable to an Excel file
	// table: DataTable to export
	// fileName: Name of the output file
	// Returns: Relative path to the generated Excel file
	ExportDataTable(table *models.DataTable, fileName string) (string, error)
}

