// Package excelra provides a powerful, easy-to-use library for importing and exporting Excel files
// with automatic object mapping using struct tags. It features a modern DataTable architecture
// for type-safe operations and supports Unicode characters for international use.
package excel

import (
	"fmt"

	"github.com/muhamd11/excelra/interfaces"
	"github.com/muhamd11/excelra/models"
	"github.com/muhamd11/excelra/services"
)

// ExcelService provides methods for importing and exporting Excel files with automatic object mapping
type ExcelService struct {
	fileReader    interfaces.ExcelFileReader
	fileManager   interfaces.ExcelFileManager
	workbookBuilder interfaces.ExcelWorkbookBuilder
	dataMapper    interfaces.DataMapper
}

// NewExcelService creates a new ExcelService instance
func NewExcelService(
	fileReader interfaces.ExcelFileReader,
	fileManager interfaces.ExcelFileManager,
	workbookBuilder interfaces.ExcelWorkbookBuilder,
	dataMapper interfaces.DataMapper,
) interfaces.ExcelService {
	return &ExcelService{
		fileReader:     fileReader,
		fileManager:    fileManager,
		workbookBuilder: workbookBuilder,
		dataMapper:     dataMapper,
	}
}

// ExportToExcelFromStructs exports a list of objects to an Excel file using struct tags (simplified method)
func (s *ExcelService) ExportToExcelFromStructs(data interface{}, fileName string) (string, error) {
	if s.dataMapper == nil {
		return "", fmt.Errorf("dataMapper is required for export")
	}
	if s.workbookBuilder == nil {
		return "", fmt.Errorf("workbookBuilder is required for export")
	}
	if s.fileManager == nil {
		return "", fmt.Errorf("fileManager is required for export")
	}

	// Convert data to DataTable using struct tags
	table, err := s.dataMapper.ConvertToDataTable(data)
	if err != nil {
		return "", fmt.Errorf("failed to convert data to DataTable: %w", err)
	}

	// Create workbook from DataTable
	workbook, err := s.workbookBuilder.CreateWorkbookFromDataTable(table)
	if err != nil {
		return "", fmt.Errorf("failed to create workbook: %w", err)
	}

	// Save workbook
	return s.fileManager.SaveWorkbook(workbook, fileName)
}

// ExportDataTable exports a DataTable to an Excel file
func (s *ExcelService) ExportDataTable(table *models.DataTable, fileName string) (string, error) {
	if s.workbookBuilder == nil {
		return "", fmt.Errorf("workbookBuilder is required for export")
	}
	if s.fileManager == nil {
		return "", fmt.Errorf("fileManager is required for export")
	}

	// Create workbook from DataTable
	workbook, err := s.workbookBuilder.CreateWorkbookFromDataTable(table)
	if err != nil {
		return "", fmt.Errorf("failed to create workbook: %w", err)
	}

	// Save workbook
	return s.fileManager.SaveWorkbook(workbook, fileName)
}

// ExportToExcel exports a list of objects to an Excel file with custom column names (legacy method)
func (s *ExcelService) ExportToExcel(data interface{}, tableName, fileName string) (string, error) {
	if s.dataMapper == nil {
		return "", fmt.Errorf("dataMapper is required for export")
	}
	if s.workbookBuilder == nil {
		return "", fmt.Errorf("workbookBuilder is required for export")
	}
	if s.fileManager == nil {
		return "", fmt.Errorf("fileManager is required for export")
	}

	// Convert data to Excel format
	headers, rows, err := s.dataMapper.ConvertToExcelData(data)
	if err != nil {
		return "", err
	}

	// Create workbook
	workbook, err := s.workbookBuilder.CreateWorkbook(headers, rows)
	if err != nil {
		return "", err
	}

	// Save workbook
	return s.fileManager.SaveWorkbook(workbook, fileName)
}

// ImportFromExcel imports data from an Excel file and maps it to a list of objects
func (s *ExcelService) ImportFromExcel(excelFile []byte, result interface{}) error {
	if s.fileReader == nil {
		return fmt.Errorf("fileReader is required for import")
	}
	if s.dataMapper == nil {
		return fmt.Errorf("dataMapper is required for import")
	}

	// Read Excel file to DataTable
	table, err := s.fileReader.ReadExcelFileToDataTable(excelFile)
	if err != nil {
		return fmt.Errorf("failed to read Excel file: %w", err)
	}

	if table == nil || len(table.Rows) == 0 {
		return nil
	}

	// Convert DataTable to objects using struct tags
	return s.dataMapper.ConvertToObjects(table, result)
}

// NewDefaultExcelService creates a new ExcelService with all default dependencies
// reportsDir: Directory to save exported Excel files (defaults to "Reports" if empty)
func NewDefaultExcelService(reportsDir string) interfaces.ExcelService {
	fileReader := services.NewExcelFileReader()
	fileManager := services.NewExcelFileManager(reportsDir)
	styleProvider := services.NewExcelStyleProvider()
	workbookBuilder := services.NewExcelWorkbookBuilder(styleProvider)
	dataMapper := services.NewDataMapper()

	return NewExcelService(fileReader, fileManager, workbookBuilder, dataMapper)
}

