package main

import (
	"fmt"

	"github.com/muhamd11/excelra/models"
	"github.com/muhamd11/excelra/services"
)

// RunDataTableDemo demonstrates the DataTable functionality
func RunDataTableDemo() {
	fmt.Println("\n=== DataTable Demo ===\n")

	// Create a new DataTableService
	dtService := services.NewDataTableService()

	// Create a new datatable
	table := dtService.Create("Sample DataTable")

	// Add columns
	dtService.AddColumn(table, "ID")
	dtService.AddColumn(table, "Name")
	dtService.AddColumn(table, "Age")
	dtService.AddColumn(table, "Email")

	// Add header row
	headerRow := dtService.AddRow(table, true)
	dtService.SetCell(table, headerRow.Index, 0, "ID")
	dtService.SetCell(table, headerRow.Index, 1, "Name")
	dtService.SetCell(table, headerRow.Index, 2, "Age")
	dtService.SetCell(table, headerRow.Index, 3, "Email")

	// Add data rows
	row1 := dtService.AddRow(table, false)
	dtService.SetCell(table, row1.Index, 0, 1)
	dtService.SetCell(table, row1.Index, 1, "John Doe")
	dtService.SetCell(table, row1.Index, 2, 30)
	dtService.SetCell(table, row1.Index, 3, "john@example.com")

	row2 := dtService.AddRow(table, false)
	dtService.SetCell(table, row2.Index, 0, 2)
	dtService.SetCell(table, row2.Index, 1, "Jane Smith")
	dtService.SetCell(table, row2.Index, 2, 25)
	dtService.SetCell(table, row2.Index, 3, "jane@example.com")

	row3 := dtService.AddRow(table, false)
	dtService.SetCell(table, row3.Index, 0, 3)
	dtService.SetCell(table, row3.Index, 1, "Bob Johnson")
	dtService.SetCell(table, row3.Index, 2, 35)
	dtService.SetCell(table, row3.Index, 3, "bob@example.com")

	// Display table information
	fmt.Printf("Table Name: %s\n", table.Name)
	fmt.Printf("Rows: %d, Columns: %d\n", dtService.GetRowCount(table), dtService.GetColumnCount(table))
	fmt.Println()

	// Get and display cell values
	fmt.Println("Cell Operations:")
	fmt.Printf("Cell(1,1): %v\n", dtService.GetCellValue(table, 1, 1))
	fmt.Printf("Cell(2,2): %v\n", dtService.GetCellValue(table, 2, 2))
	fmt.Println()

	// Get row data
	fmt.Println("Row Data:")
	for i := 0; i < dtService.GetRowCount(table); i++ {
		rowData := dtService.GetRowData(table, i)
		fmt.Printf("Row %d: %v\n", i, rowData)
	}
	fmt.Println()

	// Get column data
	fmt.Println("Column Data:")
	for i := 0; i < dtService.GetColumnCount(table); i++ {
		colData := dtService.GetColumnData(table, i)
		fmt.Printf("Column %s: %v\n", dtService.GetColumn(table, i).Name, colData)
	}
	fmt.Println()

	// Find cells
	fmt.Println("Find Operations:")
	cells := dtService.FindCells(table, "John Doe")
	fmt.Printf("Found %d cells with value 'John Doe'\n", len(cells))
	for _, cell := range cells {
		fmt.Printf("  Found at Row %d, Col %d\n", cell.RowIndex, cell.ColIndex)
	}
	fmt.Println()

	// Find rows
	rows := dtService.FindRows(table, 2, 30) // Find rows where Age (col 2) = 30
	fmt.Printf("Found %d rows with Age = 30\n", len(rows))
	for _, row := range rows {
		fmt.Printf("  Row %d: %v\n", row.Index, dtService.GetRowData(table, row.Index))
	}
	fmt.Println()

	// Filter rows
	fmt.Println("Filter Operations:")
	filteredRows := dtService.FilterRows(table, func(row *models.Row) bool {
		if row.IsHeader {
			return false
		}
		ageCell := row.GetCell(2) // Age column
		if ageCell != nil {
			if age, ok := ageCell.GetValue().(int); ok {
				return age > 28
			}
		}
		return false
	})
	fmt.Printf("Rows with Age > 28: %d\n", len(filteredRows))
	for _, row := range filteredRows {
		fmt.Printf("  Row %d: %v\n", row.Index, dtService.GetRowData(table, row.Index))
	}
	fmt.Println()

	// Export to slice
	fmt.Println("Export Operations:")
	headers, data := dtService.ExportToStringSlice(table)
	fmt.Printf("Headers: %v\n", headers)
	fmt.Println("Data:")
	for i, row := range data {
		fmt.Printf("  Row %d: %v\n", i, row)
	}
	fmt.Println()

	// Load from slice
	fmt.Println("Load from Slice:")
	newTable := dtService.Create("Loaded Table")
	newHeaders := []string{"Product", "Price", "Quantity"}
	newData := [][]string{
		{"Laptop", "999.99", "5"},
		{"Mouse", "29.99", "20"},
		{"Keyboard", "79.99", "15"},
	}
	dtService.LoadFromStringSlice(newTable, newHeaders, newData)

	newHeaders2, newData2 := dtService.ExportToStringSlice(newTable)
	fmt.Printf("Headers: %v\n", newHeaders2)
	for i, row := range newData2 {
		fmt.Printf("  Row %d: %v\n", i, row)
	}
	fmt.Println()

	// Column operations
	fmt.Println("Column Operations:")
	col := dtService.GetColumnByName(table, "Age")
	if col != nil {
		fmt.Printf("Column 'Age' found at index %d\n", col.Index)
		dtService.SetColumnWidth(table, col.Index, 15)
		dtService.SetColumnVisibility(table, col.Index, true)
		fmt.Printf("Column width set to: %d\n", col.Width)
	}
	fmt.Println()

	// Metadata operations
	fmt.Println("Metadata Operations:")
	dtService.SetTableMetadata(table, "created_by", "admin")
	dtService.SetTableMetadata(table, "version", "1.0")
	fmt.Printf("Table metadata - created_by: %v\n", dtService.GetTableMetadata(table, "created_by"))
	fmt.Printf("Table metadata - version: %v\n", dtService.GetTableMetadata(table, "version"))

	dtService.SetRowMetadata(table, 1, "status", "active")
	fmt.Printf("Row 1 metadata - status: %v\n", dtService.GetRowMetadata(table, 1, "status"))
	fmt.Println()

	// Copy table
	fmt.Println("Copy Operations:")
	copiedTable := dtService.Copy(table)
	fmt.Printf("Original table name: %s\n", table.Name)
	fmt.Printf("Copied table name: %s\n", copiedTable.Name)
	fmt.Printf("Copied table rows: %d\n", dtService.GetRowCount(copiedTable))
	fmt.Println()

	// Dimensions
	rowCount, colCount := dtService.GetDimensions(table)
	fmt.Printf("Table dimensions: %d rows x %d columns\n", rowCount, colCount)
	fmt.Printf("Is empty: %v\n", dtService.IsEmpty(table))
}

