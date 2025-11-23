package services

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/muhamd11/excelra/interfaces"
	"github.com/xuri/excelize/v2"
)

// ExcelFileManager manages saving Excel workbooks to files
type ExcelFileManager struct {
	reportsDir string
}

// NewExcelFileManager creates a new ExcelFileManager instance
func NewExcelFileManager(reportsDir string) interfaces.ExcelFileManager {
	if reportsDir == "" {
		reportsDir = "Reports"
	}
	return &ExcelFileManager{
		reportsDir: reportsDir,
	}
}

// SaveWorkbook saves a workbook to a file
func (fm *ExcelFileManager) SaveWorkbook(workbook *excelize.File, fileName string) (string, error) {
	// Generate file name if not provided
	if fileName == "" {
		fileName = fmt.Sprintf("%s.xlsx", uuid.New().String())
	} else {
		// Ensure .xlsx extension
		if filepath.Ext(fileName) != ".xlsx" {
			fileName = fmt.Sprintf("%s.xlsx", fileName)
		}
	}

	// Ensure reports directory exists
	if err := os.MkdirAll(fm.reportsDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create reports directory: %w", err)
	}

	// Cleanup old files (older than 24 hours)
	if err := fm.cleanupOldFiles(); err != nil {
		// Log error but don't fail
		_ = err
	}

	// Save file
	fullPath := filepath.Join(fm.reportsDir, fileName)
	if err := workbook.SaveAs(fullPath); err != nil {
		return "", fmt.Errorf("failed to save workbook: %w", err)
	}

	// Return relative path
	relativePath := filepath.Join("/", fm.reportsDir, fileName)
	return relativePath, nil
}

func (fm *ExcelFileManager) cleanupOldFiles() error {
	entries, err := os.ReadDir(fm.reportsDir)
	if err != nil {
		return err
	}

	now := time.Now()
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		// Delete files older than 24 hours
		if now.Sub(info.ModTime()) > 24*time.Hour {
			filePath := filepath.Join(fm.reportsDir, entry.Name())
			_ = os.Remove(filePath)
		}
	}

	return nil
}

