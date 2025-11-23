package interfaces

// ExcelStyleProvider provides predefined cell styles for Excel workbooks
type ExcelStyleProvider interface {
	// CreateStyles creates cell styles for headers and data rows
	// file: Excel file to create styles in (interface{} to avoid import in interface)
	// Returns: Style IDs for header, data, and alternate row styles
	CreateStyles(file interface{}) (headerStyleID int, dataStyleID int, alternateRowStyleID int, err error)
}

