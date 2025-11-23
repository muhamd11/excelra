package interfaces

import (
	"github.com/muhamd11/excelra/models"
	"github.com/xuri/excelize/v2"
)

// ExcelWorkbookBuilder builds Excel workbooks from structured data with styling
type ExcelWorkbookBuilder interface {
	// CreateWorkbookFromDataTable creates an Excel workbook from a DataTable
	// table: DataTable containing headers and data
	// Returns: Excel workbook
	CreateWorkbookFromDataTable(table *models.DataTable) (*excelize.File, error)

	// CreateWorkbook creates an Excel workbook from structured data (legacy method)
	// headers: Column headers
	// data: 2D slice of data rows
	// Returns: Excel workbook
	CreateWorkbook(headers []string, data [][]string) (*excelize.File, error)
}

