# Excelra - Excel Library for Go

A powerful, easy-to-use Go library for importing and exporting Excel files with automatic object mapping using struct tags. Built with a modern DataTable architecture for type-safe operations.

[![Go Reference](https://pkg.go.dev/badge/github.com/muhamd11/excelra.svg)](https://pkg.go.dev/github.com/muhamd11/excelra)
[![Go Report Card](https://goreportcard.com/badge/github.com/muhamd11/excelra)](https://goreportcard.com/report/github.com/muhamd11/excelra)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

## Features

- 🚀 **Simple API**: Export/import Excel files with just one method call
- 🏷️ **Tag-Based Mapping**: Automatic mapping using struct tags (no manual conversion needed!)
- 📊 **DataTable Structure**: Type-safe data structure with rows, columns, and cells
- 🎨 **Beautiful Styling**: Automatic header styling, alternating row colors, and borders
- 🔄 **Bidirectional**: Export structs to Excel and import Excel back to structs
- 🌍 **Unicode Support**: Full support for international characters (Arabic, Chinese, etc.)
- 🎯 **Type Safe**: Strong typing with Go's type system
- ⚡ **Zero Configuration**: Works out of the box with sensible defaults

## Installation

```bash
go get github.com/muhamd11/excelra
```

## Quick Start

### 1. Define Your Struct with Excel Tags

```go
type User struct {
    ID       int     `excel:"الرقم التسلسلي,index:0"`
    Name     string  `excel:"الاسم,index:1"`
    Email    string  `excel:"البريد الإلكتروني,index:2"`
    Age      int     `excel:"العمر,index:3"`
    Active   bool    `excel:"الحالة,index:4"`
    Salary   *float64 `excel:"الراتب,index:5"` // Optional field using pointer
}
```

### 2. Export to Excel (One Line!)

```go
package main

import (
    "fmt"
    "log"
    
    excel "github.com/muhamd11/excelra"
)

func main() {
    // Create service (one line!)
    excelService := excel.NewDefaultExcelService("Reports")
    
    // Your data
    users := []User{
        {ID: 1, Name: "John Doe", Email: "john@example.com", Age: 30, Active: true},
        {ID: 2, Name: "Jane Smith", Email: "jane@example.com", Age: 25, Active: true},
    }
    
    // Export to Excel (one line!)
    exportPath, err := excelService.ExportToExcelFromStructs(users, "users_export")
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Exported to: %s\n", exportPath)
}
```

### 3. Import from Excel (One Line!)

```go
package main

import (
    "fmt"
    "log"
    "os"
    
    excel "github.com/muhamd11/excelra"
)

func main() {
    excelService := excel.NewDefaultExcelService("Reports")
    
    // Read Excel file
    fileBytes, err := os.ReadFile("Reports/users_export.xlsx")
    if err != nil {
        log.Fatal(err)
    }
    
    // Import from Excel (one line!)
    var users []User
    err = excelService.ImportFromExcel(fileBytes, &users)
    if err != nil {
        log.Fatal(err)
    }
    
    // Use your data
    for _, user := range users {
        fmt.Printf("User: %+v\n", user)
    }
}
```

## Complete Example

```go
package main

import (
    "fmt"
    "log"
    "os"
    
    excel "github.com/muhamd11/excelra"
)

type User struct {
    ID       int      `excel:"ID,index:0"`
    Name     string   `excel:"Name,index:1"`
    Email    string   `excel:"Email,index:2"`
    Age      int      `excel:"Age,index:3"`
    Active   bool     `excel:"Active,index:4"`
    Salary   *float64 `excel:"Salary,index:5"`
}

func main() {
    // Create Excel service
    excelService := excel.NewDefaultExcelService("Reports")
    
    // Export example
    salary1 := 50000.0
    salary2 := 60000.0
    users := []User{
        {ID: 1, Name: "John Doe", Email: "john@example.com", Age: 30, Active: true, Salary: &salary1},
        {ID: 2, Name: "Jane Smith", Email: "jane@example.com", Age: 25, Active: true, Salary: &salary2},
        {ID: 3, Name: "Bob Johnson", Email: "bob@example.com", Age: 35, Active: false, Salary: nil},
    }
    
    exportPath, err := excelService.ExportToExcelFromStructs(users, "users_export")
    if err != nil {
        log.Fatalf("Failed to export: %v", err)
    }
    fmt.Printf("✓ Exported to: %s\n\n", exportPath)
    
    // Import example
    fileBytes, err := os.ReadFile("Reports/users_export.xlsx")
    if err != nil {
        log.Fatalf("Failed to read file: %v", err)
    }
    
    var importedUsers []User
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
```

## Excel Tag Format

The `excel` tag format is: `excel:"Column Name,index:N"`

- **Column Name**: The header name that will appear in Excel (supports Unicode)
- **index:N** (optional): Specifies the column order (0-based)

### Examples

```go
// Simple tag
Name string `excel:"Full Name"`

// With index
ID int `excel:"ID,index:0"`

// Unicode support
Name string `excel:"الاسم,index:1"`

// Optional field (use pointer)
Salary *float64 `excel:"Salary,index:5"`
```

## Advanced Usage

### Working with DataTable

The library uses a powerful DataTable structure internally. You can also work with it directly:

```go
import (
    "github.com/muhamd11/excelra/models"
    "github.com/muhamd11/excelra/services"
)

// Create DataTable service
dtService := services.NewDataTableService()

// Create DataTable from structs
table, err := dtService.CreateFromStructs("MyTable", users)
if err != nil {
    log.Fatal(err)
}

// Manipulate data
dtService.SetCell(table, 0, 0, "New Value")
cellValue := dtService.GetCellValue(table, 0, 0)

// Export DataTable to Excel
excelService := excel.NewDefaultExcelService("Reports")
exportPath, err := excelService.ExportDataTable(table, "my_export")
```

### Custom Service Configuration

```go
import (
    "github.com/muhamd11/excelra"
    "github.com/muhamd11/excelra/services"
)

// Create individual services
fileReader := services.NewExcelFileReader()
fileManager := services.NewExcelFileManager("CustomReports")
styleProvider := services.NewExcelStyleProvider()
workbookBuilder := services.NewExcelWorkbookBuilder(styleProvider)
dataMapper := services.NewDataMapper()

// Create custom Excel service
excelService := excel.NewExcelService(
    fileReader,
    fileManager,
    workbookBuilder,
    dataMapper,
)
```

## Supported Types

The library supports the following Go types for mapping:

- `string`
- `int`, `int8`, `int16`, `int32`, `int64`
- `uint`, `uint8`, `uint16`, `uint32`, `uint64`
- `float32`, `float64`
- `bool`
- Pointer types of the above (for optional fields)

## Architecture

The library follows a clean, modular architecture:

- **ExcelService**: Main service that orchestrates export/import operations
- **DataMapper**: Converts between Go structs and DataTable structures
- **DataTable**: Type-safe data structure with rows, columns, and cells
- **ExcelFileReader**: Reads Excel files into DataTable
- **ExcelFileManager**: Manages saving Excel files
- **ExcelWorkbookBuilder**: Creates Excel workbooks with styling
- **ExcelStyleProvider**: Provides cell styles

## Features Details

### Automatic Styling

- **Header Row**: Dark blue background with white text, bold font
- **Data Rows**: Alternating white and light gray backgrounds
- **Borders**: All cells have borders for clean appearance
- **Auto-sizing**: Columns automatically size to fit content
- **Frozen Panes**: First row is frozen for easy scrolling

### File Management

- Files are saved to a configurable directory (default: "Reports")
- Automatic cleanup of old files (configurable retention period)
- Unique file names with timestamps to prevent overwrites

## Requirements

- Go 1.21 or higher
- No external dependencies beyond `excelize` (already included)

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Acknowledgments

- Built with [excelize](https://github.com/xuri/excelize) - A powerful Excel library for Go
- Inspired by C# ExcelService implementations

## Support

If you encounter any issues or have questions, please open an issue on GitHub.

---

**Made with ❤️ for the Go community**
