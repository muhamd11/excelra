package models

import "fmt"

// Cell represents a single cell in the datatable
type Cell struct {
	Value     interface{} // The actual value stored in the cell
	RowIndex  int         // Row index (0-based)
	ColIndex  int         // Column index (0-based)
	DataType  string      // Data type: "string", "int", "float", "bool", etc.
	Formatted string      // Formatted string representation
}

// NewCell creates a new cell with the given value and position
func NewCell(value interface{}, rowIndex, colIndex int) *Cell {
	return &Cell{
		Value:     value,
		RowIndex:  rowIndex,
		ColIndex:  colIndex,
		DataType:  inferDataType(value),
		Formatted: formatValue(value),
	}
}

// GetValue returns the cell value
func (c *Cell) GetValue() interface{} {
	return c.Value
}

// SetValue sets the cell value and updates formatted string
func (c *Cell) SetValue(value interface{}) {
	c.Value = value
	c.DataType = inferDataType(value)
	c.Formatted = formatValue(value)
}

// GetString returns the string representation of the cell value
func (c *Cell) GetString() string {
	return c.Formatted
}

// Column represents a column in the datatable
type Column struct {
	Index     int    // Column index (0-based)
	Name      string // Column name/header
	DataType  string // Expected data type for this column
	Width     int    // Column width (for display purposes)
	IsVisible bool   // Whether the column is visible
	Tag       *ExcelColumnTag // Excel tag information (if created from struct tags)
}

// NewColumn creates a new column
func NewColumn(index int, name string) *Column {
	return &Column{
		Index:     index,
		Name:      name,
		DataType:  "string",
		Width:     10,
		IsVisible: true,
		Tag:       nil,
	}
}

// NewColumnWithTag creates a new column with tag information
func NewColumnWithTag(index int, name string, tag *ExcelColumnTag) *Column {
	return &Column{
		Index:     index,
		Name:      name,
		DataType:  "string",
		Width:     10,
		IsVisible: true,
		Tag:       tag,
	}
}

// Row represents a row in the datatable
type Row struct {
	Index     int             // Row index (0-based)
	Cells     []*Cell         // Cells in this row
	IsHeader  bool            // Whether this is a header row
	Metadata  map[string]interface{} // Additional metadata for the row
}

// NewRow creates a new row
func NewRow(index int, isHeader bool) *Row {
	return &Row{
		Index:    index,
		Cells:    make([]*Cell, 0),
		IsHeader: isHeader,
		Metadata: make(map[string]interface{}),
	}
}

// AddCell adds a cell to the row
func (r *Row) AddCell(cell *Cell) {
	r.Cells = append(r.Cells, cell)
}

// GetCell returns the cell at the specified column index
func (r *Row) GetCell(colIndex int) *Cell {
	if colIndex >= 0 && colIndex < len(r.Cells) {
		return r.Cells[colIndex]
	}
	return nil
}

// SetCell sets a cell at the specified column index
func (r *Row) SetCell(colIndex int, cell *Cell) {
	if colIndex >= 0 {
		// Extend cells slice if necessary
		for len(r.Cells) <= colIndex {
			r.Cells = append(r.Cells, nil)
		}
		r.Cells[colIndex] = cell
		if cell != nil {
			cell.RowIndex = r.Index
			cell.ColIndex = colIndex
		}
	}
}

// GetCellCount returns the number of cells in the row
func (r *Row) GetCellCount() int {
	return len(r.Cells)
}

// DataTable represents a complete datatable with rows, columns, and cells
type DataTable struct {
	Name        string             // Name of the datatable
	Columns     []*Column          // Column definitions
	Rows        []*Row             // Data rows (first row may be header)
	HasHeader   bool               // Whether the first row is a header
	Metadata    map[string]interface{} // Additional metadata
}

// NewDataTable creates a new empty datatable
func NewDataTable(name string) *DataTable {
	return &DataTable{
		Name:      name,
		Columns:   make([]*Column, 0),
		Rows:      make([]*Row, 0),
		HasHeader: false,
		Metadata:  make(map[string]interface{}),
	}
}

// Helper functions for data type inference and formatting

func inferDataType(value interface{}) string {
	if value == nil {
		return "nil"
	}
	switch value.(type) {
	case string:
		return "string"
	case int, int8, int16, int32, int64:
		return "int"
	case uint, uint8, uint16, uint32, uint64:
		return "uint"
	case float32, float64:
		return "float"
	case bool:
		return "bool"
	default:
		return "unknown"
	}
}

func formatValue(value interface{}) string {
	if value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return v
	case int, int8, int16, int32, int64:
		return fmt.Sprintf("%d", v)
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", v)
	case float32, float64:
		return fmt.Sprintf("%f", v)
	case bool:
		if v {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprintf("%v", v)
	}
}

