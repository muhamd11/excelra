package interfaces

import "github.com/muhamd11/excelra/models"

// DataTableService provides methods for manipulating datatables
type DataTableService interface {
	// Create a new datatable
	Create(name string) *models.DataTable

	// Column operations
	AddColumn(table *models.DataTable, name string) *models.Column
	GetColumn(table *models.DataTable, index int) *models.Column
	GetColumnByName(table *models.DataTable, name string) *models.Column
	RemoveColumn(table *models.DataTable, index int) error
	GetColumnCount(table *models.DataTable) int
	SetColumnName(table *models.DataTable, index int, name string) error
	SetColumnWidth(table *models.DataTable, index int, width int) error
	SetColumnVisibility(table *models.DataTable, index int, visible bool) error

	// Row operations
	AddRow(table *models.DataTable, isHeader bool) *models.Row
	InsertRow(table *models.DataTable, index int, isHeader bool) (*models.Row, error)
	GetRow(table *models.DataTable, index int) *models.Row
	RemoveRow(table *models.DataTable, index int) error
	GetRowCount(table *models.DataTable) int
	ClearRows(table *models.DataTable)
	GetHeaderRow(table *models.DataTable) *models.Row

	// Cell operations
	SetCell(table *models.DataTable, rowIndex, colIndex int, value interface{}) error
	GetCell(table *models.DataTable, rowIndex, colIndex int) *models.Cell
	GetCellValue(table *models.DataTable, rowIndex, colIndex int) interface{}
	GetCellString(table *models.DataTable, rowIndex, colIndex int) string
	ClearCell(table *models.DataTable, rowIndex, colIndex int) error

	// Bulk operations
	SetRowData(table *models.DataTable, rowIndex int, values []interface{}) error
	GetRowData(table *models.DataTable, rowIndex int) []interface{}
	SetColumnData(table *models.DataTable, colIndex int, values []interface{}) error
	GetColumnData(table *models.DataTable, colIndex int) []interface{}

	// Data import/export
	LoadFromSlice(table *models.DataTable, headers []string, data [][]interface{}) error
	LoadFromStringSlice(table *models.DataTable, headers []string, data [][]string) error
	ExportToSlice(table *models.DataTable) ([]string, [][]interface{})
	ExportToStringSlice(table *models.DataTable) ([]string, [][]string)

	// Search and filter
	FindCells(table *models.DataTable, value interface{}) []*models.Cell
	FindRows(table *models.DataTable, colIndex int, value interface{}) []*models.Row
	FilterRows(table *models.DataTable, predicate func(*models.Row) bool) []*models.Row

	// Utility operations
	GetDimensions(table *models.DataTable) (rows, cols int)
	IsEmpty(table *models.DataTable) bool
	Clear(table *models.DataTable)
	Copy(table *models.DataTable) *models.DataTable
	Merge(table *models.DataTable, other *models.DataTable) error

	// Column/Row metadata
	SetRowMetadata(table *models.DataTable, rowIndex int, key string, value interface{}) error
	GetRowMetadata(table *models.DataTable, rowIndex int, key string) interface{}
	SetTableMetadata(table *models.DataTable, key string, value interface{})
	GetTableMetadata(table *models.DataTable, key string) interface{}

	// Tag-based operations (Excel struct tags)
	CreateFromStructs(name string, data interface{}) (*models.DataTable, error)
	ConvertToStructs(table *models.DataTable, result interface{}) error
	AddColumnWithTag(table *models.DataTable, name string, tag *models.ExcelColumnTag) *models.Column
	GetColumnTag(table *models.DataTable, index int) *models.ExcelColumnTag
}

