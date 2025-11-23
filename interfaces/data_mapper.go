package interfaces

import "github.com/muhamd11/excelra/models"

// DataMapper converts between Go structs and Excel data structures
type DataMapper interface {
	// ConvertToDataTable converts a list of objects to DataTable format using Excel tags
	// data: List of objects to convert (must be a slice)
	// Returns: DataTable with headers and data rows
	ConvertToDataTable(data interface{}) (*models.DataTable, error)

	// ConvertToObjects converts DataTable to a list of objects using Excel tags
	// table: DataTable containing the data
	// result: Pointer to slice where results will be stored
	// Returns: Error if any
	ConvertToObjects(table *models.DataTable, result interface{}) error

	// Legacy methods for backward compatibility
	// ConvertToExcelData converts a list of objects to Excel-compatible format
	// data: List of objects to convert (must be a slice)
	// Returns: Headers and data rows
	ConvertToExcelData(data interface{}) ([]string, [][]string, error)

	// ConvertToObjectsLegacy converts Excel data to a list of objects (legacy method)
	// headers: Column headers
	// data: 2D slice of data rows
	// result: Pointer to slice where results will be stored
	// Returns: Error if any
	ConvertToObjectsLegacy(headers []string, data [][]string, result interface{}) error
}

