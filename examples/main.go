package main

import (
	"fmt"
	"log"
	"os"

	excel "github.com/muhamd11/excelra"
)

// User represents a sample user entity
type User struct {
	ID       int    `excel:"الرقم التسلسلي,index:0"`
	Name     string `excel:"الاسم,index:1"`
	Email    string `excel:"البريد الإلكتروني,index:2"`
	Age      int    `excel:"العمر,index:3"`
	Active   bool   `excel:"الحالة,index:4"`
	Salary   *float64 `excel:"الراتب,index:5"` // Optional field using pointer
}

func main() {
	// Create Excel service with default dependencies (simplified!)
	excelService := excel.NewDefaultExcelService("Reports")

	// Example 1: Export to Excel (Simplified - just pass structs with tags!)
	fmt.Println("=== Simplified Export Example ===")
	salary1 := 50000.0
	salary2 := 60000.0
	users := []User{
		{ID: 1, Name: "John Doe", Email: "john@example.com", Age: 30, Active: true, Salary: &salary1},
		{ID: 2, Name: "Jane Smith", Email: "jane@example.com", Age: 25, Active: true, Salary: &salary2},
		{ID: 3, Name: "Bob Johnson", Email: "bob@example.com", Age: 35, Active: false, Salary: nil},
	}

	// Simple one-line export - no need to manually convert to 2D slices!
	// The DataTable structure handles everything internally
	exportPath, err := excelService.ExportToExcelFromStructs(users, "users_export")
	if err != nil {
		log.Fatalf("Failed to export: %v", err)
	}
	fmt.Printf("✓ Exported to: %s\n\n", exportPath)

	// Example 2: Import from Excel (Simplified - automatically maps using struct tags!)
	fmt.Println("=== Simplified Import Example ===")
	fileBytes, err := os.ReadFile("Reports/users_export.xlsx")
	if err != nil {
		log.Fatalf("Failed to read file: %v", err)
	}

	var importedUsers []User
	// Simple one-line import - DataTable structure handles the conversion internally
	err = excelService.ImportFromExcel(fileBytes, &importedUsers)
	if err != nil {
		log.Fatalf("Failed to import: %v", err)
	}

	fmt.Printf("✓ Imported %d users:\n", len(importedUsers))
	for _, user := range importedUsers {
		salaryStr := "N/A"
		if user.Salary != nil {
			salaryStr = fmt.Sprintf("$%.2f", *user.Salary)
		}
		fmt.Printf("  - %s (%s) - Age: %d, Active: %v, Salary: %s\n",
			user.Name, user.Email, user.Age, user.Active, salaryStr)
	}
}

