package interfaces

import "github.com/xuri/excelize/v2"

// ExcelFileManager manages saving Excel workbooks to files
type ExcelFileManager interface {
	// SaveWorkbook saves a workbook to a file
	// workbook: The Excel workbook to save
	// fileName: Optional file name (if empty, auto-generates)
	// Returns: Relative path to the saved file
	SaveWorkbook(workbook *excelize.File, fileName string) (string, error)
}

