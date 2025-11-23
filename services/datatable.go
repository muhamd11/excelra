package services

import (
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/muhamd11/excelra/interfaces"
	"github.com/muhamd11/excelra/models"
)

// DataTableService implements the DataTableService interface
type DataTableService struct{}

// NewDataTableService creates a new DataTableService instance
func NewDataTableService() interfaces.DataTableService {
	return &DataTableService{}
}

// Create creates a new datatable
func (dts *DataTableService) Create(name string) *models.DataTable {
	return models.NewDataTable(name)
}

// AddColumn adds a new column to the datatable
func (dts *DataTableService) AddColumn(table *models.DataTable, name string) *models.Column {
	col := models.NewColumn(len(table.Columns), name)
	table.Columns = append(table.Columns, col)
	return col
}

// GetColumn returns the column at the specified index
func (dts *DataTableService) GetColumn(table *models.DataTable, index int) *models.Column {
	if index >= 0 && index < len(table.Columns) {
		return table.Columns[index]
	}
	return nil
}

// GetColumnByName returns the column with the specified name
func (dts *DataTableService) GetColumnByName(table *models.DataTable, name string) *models.Column {
	for _, col := range table.Columns {
		if col.Name == name {
			return col
		}
	}
	return nil
}

// RemoveColumn removes a column at the specified index
func (dts *DataTableService) RemoveColumn(table *models.DataTable, index int) error {
	if index < 0 || index >= len(table.Columns) {
		return fmt.Errorf("column index out of range: %d", index)
	}

	// Remove column from columns slice
	table.Columns = append(table.Columns[:index], table.Columns[index+1:]...)

	// Update column indices
	for i := index; i < len(table.Columns); i++ {
		table.Columns[i].Index = i
	}

	// Remove cells from all rows at this column index
	for _, row := range table.Rows {
		if index < len(row.Cells) {
			row.Cells = append(row.Cells[:index], row.Cells[index+1:]...)
			// Update cell column indices
			for j := index; j < len(row.Cells); j++ {
				if row.Cells[j] != nil {
					row.Cells[j].ColIndex = j
				}
			}
		}
	}

	return nil
}

// GetColumnCount returns the number of columns
func (dts *DataTableService) GetColumnCount(table *models.DataTable) int {
	return len(table.Columns)
}

// SetColumnName sets the name of a column
func (dts *DataTableService) SetColumnName(table *models.DataTable, index int, name string) error {
	col := dts.GetColumn(table, index)
	if col == nil {
		return fmt.Errorf("column index out of range: %d", index)
	}
	col.Name = name
	return nil
}

// SetColumnWidth sets the width of a column
func (dts *DataTableService) SetColumnWidth(table *models.DataTable, index int, width int) error {
	col := dts.GetColumn(table, index)
	if col == nil {
		return fmt.Errorf("column index out of range: %d", index)
	}
	col.Width = width
	return nil
}

// SetColumnVisibility sets the visibility of a column
func (dts *DataTableService) SetColumnVisibility(table *models.DataTable, index int, visible bool) error {
	col := dts.GetColumn(table, index)
	if col == nil {
		return fmt.Errorf("column index out of range: %d", index)
	}
	col.IsVisible = visible
	return nil
}

// AddRow adds a new row to the datatable
func (dts *DataTableService) AddRow(table *models.DataTable, isHeader bool) *models.Row {
	row := models.NewRow(len(table.Rows), isHeader)
	table.Rows = append(table.Rows, row)
	if isHeader {
		table.HasHeader = true
	}
	return row
}

// InsertRow inserts a new row at the specified index
func (dts *DataTableService) InsertRow(table *models.DataTable, index int, isHeader bool) (*models.Row, error) {
	if index < 0 || index > len(table.Rows) {
		return nil, fmt.Errorf("row index out of range: %d", index)
	}

	row := models.NewRow(index, isHeader)
	table.Rows = append(table.Rows, nil)
	copy(table.Rows[index+1:], table.Rows[index:])
	table.Rows[index] = row

	// Update row indices
	for i := index; i < len(table.Rows); i++ {
		table.Rows[i].Index = i
		for _, cell := range table.Rows[i].Cells {
			if cell != nil {
				cell.RowIndex = i
			}
		}
	}

	if isHeader {
		table.HasHeader = true
	}

	return row, nil
}

// GetRow returns the row at the specified index
func (dts *DataTableService) GetRow(table *models.DataTable, index int) *models.Row {
	if index >= 0 && index < len(table.Rows) {
		return table.Rows[index]
	}
	return nil
}

// RemoveRow removes a row at the specified index
func (dts *DataTableService) RemoveRow(table *models.DataTable, index int) error {
	if index < 0 || index >= len(table.Rows) {
		return fmt.Errorf("row index out of range: %d", index)
	}

	table.Rows = append(table.Rows[:index], table.Rows[index+1:]...)

	// Update row indices
	for i := index; i < len(table.Rows); i++ {
		table.Rows[i].Index = i
		for _, cell := range table.Rows[i].Cells {
			if cell != nil {
				cell.RowIndex = i
			}
		}
	}

	return nil
}

// GetRowCount returns the number of rows
func (dts *DataTableService) GetRowCount(table *models.DataTable) int {
	return len(table.Rows)
}

// ClearRows removes all rows from the datatable
func (dts *DataTableService) ClearRows(table *models.DataTable) {
	table.Rows = make([]*models.Row, 0)
	table.HasHeader = false
}

// GetHeaderRow returns the header row if it exists
func (dts *DataTableService) GetHeaderRow(table *models.DataTable) *models.Row {
	if table.HasHeader && len(table.Rows) > 0 && table.Rows[0].IsHeader {
		return table.Rows[0]
	}
	return nil
}

// SetCell sets the value of a cell at the specified position
func (dts *DataTableService) SetCell(table *models.DataTable, rowIndex, colIndex int, value interface{}) error {
	if rowIndex < 0 || rowIndex >= len(table.Rows) {
		return fmt.Errorf("row index out of range: %d", rowIndex)
	}

	row := table.Rows[rowIndex]
	cell := models.NewCell(value, rowIndex, colIndex)
	row.SetCell(colIndex, cell)

	// Ensure column exists if needed
	if colIndex >= len(table.Columns) {
		for i := len(table.Columns); i <= colIndex; i++ {
			dts.AddColumn(table, fmt.Sprintf("Column%d", i+1))
		}
	}

	return nil
}

// GetCell returns the cell at the specified position
func (dts *DataTableService) GetCell(table *models.DataTable, rowIndex, colIndex int) *models.Cell {
	row := dts.GetRow(table, rowIndex)
	if row == nil {
		return nil
	}
	return row.GetCell(colIndex)
}

// GetCellValue returns the value of a cell
func (dts *DataTableService) GetCellValue(table *models.DataTable, rowIndex, colIndex int) interface{} {
	cell := dts.GetCell(table, rowIndex, colIndex)
	if cell == nil {
		return nil
	}
	return cell.GetValue()
}

// GetCellString returns the string representation of a cell
func (dts *DataTableService) GetCellString(table *models.DataTable, rowIndex, colIndex int) string {
	cell := dts.GetCell(table, rowIndex, colIndex)
	if cell == nil {
		return ""
	}
	return cell.GetString()
}

// ClearCell clears the value of a cell
func (dts *DataTableService) ClearCell(table *models.DataTable, rowIndex, colIndex int) error {
	cell := dts.GetCell(table, rowIndex, colIndex)
	if cell == nil {
		return nil
	}
	cell.SetValue(nil)
	return nil
}

// SetRowData sets data for an entire row
func (dts *DataTableService) SetRowData(table *models.DataTable, rowIndex int, values []interface{}) error {
	if rowIndex < 0 || rowIndex >= len(table.Rows) {
		return fmt.Errorf("row index out of range: %d", rowIndex)
	}

	row := table.Rows[rowIndex]
	for i, value := range values {
		cell := models.NewCell(value, rowIndex, i)
		row.SetCell(i, cell)

		// Ensure column exists
		if i >= len(table.Columns) {
			dts.AddColumn(table, fmt.Sprintf("Column%d", i+1))
		}
	}

	return nil
}

// GetRowData returns all values from a row
func (dts *DataTableService) GetRowData(table *models.DataTable, rowIndex int) []interface{} {
	row := dts.GetRow(table, rowIndex)
	if row == nil {
		return nil
	}

	values := make([]interface{}, len(row.Cells))
	for i, cell := range row.Cells {
		if cell != nil {
			values[i] = cell.GetValue()
		} else {
			values[i] = nil
		}
	}
	return values
}

// SetColumnData sets data for an entire column
func (dts *DataTableService) SetColumnData(table *models.DataTable, colIndex int, values []interface{}) error {
	// Ensure column exists
	if colIndex >= len(table.Columns) {
		for i := len(table.Columns); i <= colIndex; i++ {
			dts.AddColumn(table, fmt.Sprintf("Column%d", i+1))
		}
	}

	// Ensure enough rows exist
	for len(table.Rows) < len(values) {
		dts.AddRow(table, false)
	}

	// Set values
	for i, value := range values {
		if err := dts.SetCell(table, i, colIndex, value); err != nil {
			return err
		}
	}

	return nil
}

// GetColumnData returns all values from a column
func (dts *DataTableService) GetColumnData(table *models.DataTable, colIndex int) []interface{} {
	values := make([]interface{}, len(table.Rows))
	for i, row := range table.Rows {
		cell := row.GetCell(colIndex)
		if cell != nil {
			values[i] = cell.GetValue()
		} else {
			values[i] = nil
		}
	}
	return values
}

// LoadFromSlice loads data from a slice of interfaces
func (dts *DataTableService) LoadFromSlice(table *models.DataTable, headers []string, data [][]interface{}) error {
	// Clear existing data
	dts.Clear(table)

	// Add columns
	for _, header := range headers {
		dts.AddColumn(table, header)
	}

	// Add header row if headers provided
	if len(headers) > 0 {
		dts.AddRow(table, true)
		for i, header := range headers {
			dts.SetCell(table, 0, i, header)
		}
	}

	// Add data rows
	for i, rowData := range data {
		rowIndex := i + 1 // Skip header row
		if len(headers) == 0 {
			rowIndex = i
		}
		dts.AddRow(table, false)
		for j, value := range rowData {
			dts.SetCell(table, rowIndex, j, value)
		}
	}

	return nil
}

// LoadFromStringSlice loads data from a slice of strings
func (dts *DataTableService) LoadFromStringSlice(table *models.DataTable, headers []string, data [][]string) error {
	// Convert string slice to interface slice
	interfaceData := make([][]interface{}, len(data))
	for i, row := range data {
		interfaceData[i] = make([]interface{}, len(row))
		for j, val := range row {
			interfaceData[i][j] = val
		}
	}
	return dts.LoadFromSlice(table, headers, interfaceData)
}

// ExportToSlice exports data to a slice of interfaces
func (dts *DataTableService) ExportToSlice(table *models.DataTable) ([]string, [][]interface{}) {
	headers := make([]string, len(table.Columns))
	for i, col := range table.Columns {
		headers[i] = col.Name
	}

	data := make([][]interface{}, 0)
	startIndex := 0
	if table.HasHeader {
		startIndex = 1
	}

	for i := startIndex; i < len(table.Rows); i++ {
		rowData := dts.GetRowData(table, i)
		data = append(data, rowData)
	}

	return headers, data
}

// ExportToStringSlice exports data to a slice of strings
func (dts *DataTableService) ExportToStringSlice(table *models.DataTable) ([]string, [][]string) {
	headers, data := dts.ExportToSlice(table)

	stringData := make([][]string, len(data))
	for i, row := range data {
		stringData[i] = make([]string, len(row))
		for j, val := range row {
			if val != nil {
				stringData[i][j] = fmt.Sprintf("%v", val)
			} else {
				stringData[i][j] = ""
			}
		}
	}

	return headers, stringData
}

// FindCells finds all cells with the specified value
func (dts *DataTableService) FindCells(table *models.DataTable, value interface{}) []*models.Cell {
	var results []*models.Cell
	for _, row := range table.Rows {
		for _, cell := range row.Cells {
			if cell != nil && reflect.DeepEqual(cell.GetValue(), value) {
				results = append(results, cell)
			}
		}
	}
	return results
}

// FindRows finds all rows where the specified column contains the value
func (dts *DataTableService) FindRows(table *models.DataTable, colIndex int, value interface{}) []*models.Row {
	var results []*models.Row
	for _, row := range table.Rows {
		cell := row.GetCell(colIndex)
		if cell != nil && reflect.DeepEqual(cell.GetValue(), value) {
			results = append(results, row)
		}
	}
	return results
}

// FilterRows filters rows based on a predicate function
func (dts *DataTableService) FilterRows(table *models.DataTable, predicate func(*models.Row) bool) []*models.Row {
	var results []*models.Row
	for _, row := range table.Rows {
		if predicate(row) {
			results = append(results, row)
		}
	}
	return results
}

// GetDimensions returns the number of rows and columns
func (dts *DataTableService) GetDimensions(table *models.DataTable) (rows, cols int) {
	rows = len(table.Rows)
	cols = len(table.Columns)
	if rows > 0 {
		// Get max column count from rows
		for _, row := range table.Rows {
			if len(row.Cells) > cols {
				cols = len(row.Cells)
			}
		}
	}
	return rows, cols
}

// IsEmpty checks if the datatable is empty
func (dts *DataTableService) IsEmpty(table *models.DataTable) bool {
	return len(table.Rows) == 0 && len(table.Columns) == 0
}

// Clear clears all data from the datatable
func (dts *DataTableService) Clear(table *models.DataTable) {
	table.Columns = make([]*models.Column, 0)
	table.Rows = make([]*models.Row, 0)
	table.HasHeader = false
	table.Metadata = make(map[string]interface{})
}

// Copy creates a deep copy of the datatable
func (dts *DataTableService) Copy(table *models.DataTable) *models.DataTable {
	newTable := models.NewDataTable(table.Name + "_copy")
	newTable.HasHeader = table.HasHeader

	// Copy columns
	for _, col := range table.Columns {
		var newCol *models.Column
		if col.Tag != nil {
			newCol = models.NewColumnWithTag(col.Index, col.Name, col.Tag)
		} else {
			newCol = models.NewColumn(col.Index, col.Name)
		}
		newCol.DataType = col.DataType
		newCol.Width = col.Width
		newCol.IsVisible = col.IsVisible
		newTable.Columns = append(newTable.Columns, newCol)
	}

	// Copy rows
	for _, row := range table.Rows {
		newRow := models.NewRow(row.Index, row.IsHeader)
		for k, v := range row.Metadata {
			newRow.Metadata[k] = v
		}
		for _, cell := range row.Cells {
			if cell != nil {
				newCell := models.NewCell(cell.GetValue(), cell.RowIndex, cell.ColIndex)
				newCell.DataType = cell.DataType
				newCell.Formatted = cell.Formatted
				newRow.AddCell(newCell)
			}
		}
		newTable.Rows = append(newTable.Rows, newRow)
	}

	// Copy metadata
	for k, v := range table.Metadata {
		newTable.Metadata[k] = v
	}

	return newTable
}

// Merge merges another datatable into this one
func (dts *DataTableService) Merge(table *models.DataTable, other *models.DataTable) error {
	// Merge columns (add new ones if they don't exist)
	colMap := make(map[string]int)
	for i, col := range table.Columns {
		colMap[col.Name] = i
	}

	for _, col := range other.Columns {
		if _, exists := colMap[col.Name]; !exists {
			dts.AddColumn(table, col.Name)
			colMap[col.Name] = len(table.Columns) - 1
		}
	}

	// Merge rows
	for _, otherRow := range other.Rows {
		newRow := dts.AddRow(table, otherRow.IsHeader)
		for _, cell := range otherRow.Cells {
			if cell != nil {
				colName := ""
				if cell.ColIndex < len(other.Columns) {
					colName = other.Columns[cell.ColIndex].Name
				}
				if colIndex, exists := colMap[colName]; exists {
					dts.SetCell(table, newRow.Index, colIndex, cell.GetValue())
				}
			}
		}
	}

	return nil
}

// SetRowMetadata sets metadata for a row
func (dts *DataTableService) SetRowMetadata(table *models.DataTable, rowIndex int, key string, value interface{}) error {
	row := dts.GetRow(table, rowIndex)
	if row == nil {
		return fmt.Errorf("row index out of range: %d", rowIndex)
	}
	row.Metadata[key] = value
	return nil
}

// GetRowMetadata gets metadata for a row
func (dts *DataTableService) GetRowMetadata(table *models.DataTable, rowIndex int, key string) interface{} {
	row := dts.GetRow(table, rowIndex)
	if row == nil {
		return nil
	}
	return row.Metadata[key]
}

// SetTableMetadata sets metadata for the table
func (dts *DataTableService) SetTableMetadata(table *models.DataTable, key string, value interface{}) {
	table.Metadata[key] = value
}

// GetTableMetadata gets metadata for the table
func (dts *DataTableService) GetTableMetadata(table *models.DataTable, key string) interface{} {
	return table.Metadata[key]
}

// AddColumnWithTag adds a new column with tag information
func (dts *DataTableService) AddColumnWithTag(table *models.DataTable, name string, tag *models.ExcelColumnTag) *models.Column {
	col := models.NewColumnWithTag(len(table.Columns), name, tag)
	table.Columns = append(table.Columns, col)
	return col
}

// GetColumnTag returns the tag information for a column
func (dts *DataTableService) GetColumnTag(table *models.DataTable, index int) *models.ExcelColumnTag {
	col := dts.GetColumn(table, index)
	if col == nil {
		return nil
	}
	return col.Tag
}

// CreateFromStructs creates a DataTable from a slice of structs using Excel tags
func (dts *DataTableService) CreateFromStructs(name string, data interface{}) (*models.DataTable, error) {
	// Validate input is a slice
	dataValue := reflect.ValueOf(data)
	if dataValue.Kind() != reflect.Slice {
		return nil, fmt.Errorf("data must be a slice")
	}

	table := dts.Create(name)

	if dataValue.Len() == 0 {
		return table, nil
	}

	// Get struct type from first element
	firstElem := dataValue.Index(0)
	t := firstElem.Type()
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	// Get Excel properties with their tags
	excelFields := dts.getExcelFields(t)
	if len(excelFields) == 0 {
		return nil, fmt.Errorf("no fields found with excel tag")
	}

	// Sort by index
	sort.Slice(excelFields, func(i, j int) bool {
		return excelFields[i].Index < excelFields[j].Index
	})

	// Add columns with tags
	for _, field := range excelFields {
		tag := &models.ExcelColumnTag{
			ColumnName: field.ColumnName,
			Index:      field.Index,
		}
		dts.AddColumnWithTag(table, field.ColumnName, tag)
	}

	// Add header row
	headerRow := dts.AddRow(table, true)
	for i, field := range excelFields {
		dts.SetCell(table, headerRow.Index, i, field.ColumnName)
	}

	// Add data rows
	for i := 0; i < dataValue.Len(); i++ {
		item := dataValue.Index(i)
		rowIndex := i + 1 // Skip header row

		v := item
		if v.Kind() == reflect.Ptr {
			if v.IsNil() {
				continue
			}
			v = v.Elem()
		}

		dts.AddRow(table, false)
		for j, field := range excelFields {
			fieldValue := v.FieldByName(field.FieldName)
			if fieldValue.IsValid() {
				value := dts.valueToInterface(fieldValue)
				dts.SetCell(table, rowIndex, j, value)
			}
		}
	}

	return table, nil
}

// ConvertToStructs converts a DataTable to a slice of structs using Excel tags
func (dts *DataTableService) ConvertToStructs(table *models.DataTable, result interface{}) error {
	// Validate result is a pointer to slice
	resultValue := reflect.ValueOf(result)
	if resultValue.Kind() != reflect.Ptr {
		return fmt.Errorf("result must be a pointer to a slice")
	}

	sliceValue := resultValue.Elem()
	if sliceValue.Kind() != reflect.Slice {
		return fmt.Errorf("result must be a pointer to a slice")
	}

	if len(table.Rows) == 0 {
		return nil
	}

	// Get element type from the slice
	elemType := sliceValue.Type().Elem()
	if elemType.Kind() == reflect.Ptr {
		elemType = elemType.Elem()
	}

	// Get header row
	headerRow := dts.GetHeaderRow(table)
	if headerRow == nil && len(table.Rows) > 0 {
		// Use first row as headers if no header row exists
		headerRow = table.Rows[0]
	}

	// Extract headers
	headers := make([]string, 0)
	if headerRow != nil {
		for _, cell := range headerRow.Cells {
			if cell != nil {
				headers = append(headers, cell.GetString())
			}
		}
	}

	// Create header to field mapping
	headerToField := dts.createHeaderToFieldMap(elemType, headers)

	// Determine start index for data rows
	startIndex := 0
	if table.HasHeader {
		startIndex = 1
	}

	// Convert each row
	for i := startIndex; i < len(table.Rows); i++ {
		row := table.Rows[i]
		obj := reflect.New(elemType).Elem()

		for j, header := range headers {
			if j >= len(row.Cells) {
				continue
			}

			fieldInfo, exists := headerToField[header]
			if !exists {
				continue
			}

			field := obj.FieldByName(fieldInfo.FieldName)
			if !field.IsValid() || !field.CanSet() {
				continue
			}

			cell := row.GetCell(j)
			if cell == nil {
				continue
			}

			cellValue := cell.GetValue()
			if cellValue == nil {
				continue
			}

			if err := dts.setFieldValueFromInterface(field, cellValue); err != nil {
				// Skip fields that can't be converted
				continue
			}
		}

		// Append to result slice
		if sliceValue.Type().Elem().Kind() == reflect.Ptr {
			sliceValue.Set(reflect.Append(sliceValue, obj.Addr()))
		} else {
			sliceValue.Set(reflect.Append(sliceValue, obj))
		}
	}

	return nil
}

// Helper types and methods for tag parsing

type datatableFieldInfo struct {
	FieldName  string
	ColumnName string
	Index      int
	Tag        *models.ExcelColumnTag
}

func (dts *DataTableService) getExcelFields(t reflect.Type) []datatableFieldInfo {
	var fields []datatableFieldInfo

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}

		excelTag := field.Tag.Get("excel")
		if excelTag == "" {
			continue
		}

		columnTag := dts.parseExcelTag(excelTag)
		if columnTag == nil {
			continue
		}

		fields = append(fields, datatableFieldInfo{
			FieldName:  field.Name,
			ColumnName: columnTag.ColumnName,
			Index:      columnTag.Index,
			Tag:        columnTag,
		})
	}

	return fields
}

func (dts *DataTableService) parseExcelTag(tag string) *models.ExcelColumnTag {
	parts := strings.Split(tag, ",")
	if len(parts) == 0 {
		return nil
	}

	columnName := strings.TrimSpace(parts[0])
	if columnName == "" {
		return nil
	}

	index := 0
	for i := 1; i < len(parts); i++ {
		part := strings.TrimSpace(parts[i])
		if strings.HasPrefix(part, "index:") {
			if idx, err := strconv.Atoi(strings.TrimPrefix(part, "index:")); err == nil {
				index = idx
			}
		}
	}

	return &models.ExcelColumnTag{
		ColumnName: columnName,
		Index:      index,
	}
}

func (dts *DataTableService) createHeaderToFieldMap(t reflect.Type, headers []string) map[string]datatableFieldInfo {
	headerMap := make(map[string]datatableFieldInfo)

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}

		excelTag := field.Tag.Get("excel")
		if excelTag == "" {
			continue
		}

		columnTag := dts.parseExcelTag(excelTag)
		if columnTag == nil {
			continue
		}

		// Check if this header exists in the headers
		for _, header := range headers {
			if header == columnTag.ColumnName {
				headerMap[header] = datatableFieldInfo{
					FieldName:  field.Name,
					ColumnName: columnTag.ColumnName,
					Index:      columnTag.Index,
					Tag:        columnTag,
				}
				break
			}
		}
	}

	return headerMap
}

func (dts *DataTableService) valueToInterface(v reflect.Value) interface{} {
	if !v.IsValid() {
		return nil
	}

	switch v.Kind() {
	case reflect.String:
		return v.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint()
	case reflect.Float32, reflect.Float64:
		return v.Float()
	case reflect.Bool:
		return v.Bool()
	case reflect.Ptr:
		if v.IsNil() {
			return nil
		}
		return dts.valueToInterface(v.Elem())
	case reflect.Interface:
		if v.IsNil() {
			return nil
		}
		return dts.valueToInterface(v.Elem())
	default:
		return v.Interface()
	}
}

func (dts *DataTableService) setFieldValueFromInterface(field reflect.Value, value interface{}) error {
	if !field.CanSet() {
		return fmt.Errorf("field cannot be set")
	}

	fieldType := field.Type()
	if fieldType.Kind() == reflect.Ptr {
		// Handle pointer types
		elemType := fieldType.Elem()
		elemValue := reflect.New(elemType).Elem()
		if err := dts.setValueFromInterface(elemValue, value, elemType); err != nil {
			return err
		}
		field.Set(elemValue.Addr())
		return nil
	}

	return dts.setValueFromInterface(field, value, fieldType)
}

func (dts *DataTableService) setValueFromInterface(field reflect.Value, value interface{}, fieldType reflect.Type) error {
	if value == nil {
		return nil
	}

	switch fieldType.Kind() {
	case reflect.String:
		field.SetString(fmt.Sprintf("%v", value))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		switch v := value.(type) {
		case int64:
			field.SetInt(v)
		case int:
			field.SetInt(int64(v))
		case float64:
			field.SetInt(int64(v))
		default:
			if intVal, ok := value.(int64); ok {
				field.SetInt(intVal)
			}
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		switch v := value.(type) {
		case uint64:
			field.SetUint(v)
		case uint:
			field.SetUint(uint64(v))
		case float64:
			field.SetUint(uint64(v))
		default:
			if uintVal, ok := value.(uint64); ok {
				field.SetUint(uintVal)
			}
		}
	case reflect.Float32, reflect.Float64:
		switch v := value.(type) {
		case float64:
			field.SetFloat(v)
		case float32:
			field.SetFloat(float64(v))
		case int:
			field.SetFloat(float64(v))
		default:
			if floatVal, ok := value.(float64); ok {
				field.SetFloat(floatVal)
			}
		}
	case reflect.Bool:
		if boolVal, ok := value.(bool); ok {
			field.SetBool(boolVal)
		} else if strVal, ok := value.(string); ok {
			if boolVal, err := strconv.ParseBool(strVal); err == nil {
				field.SetBool(boolVal)
			}
		}
	default:
		// Try direct assignment
		valueReflect := reflect.ValueOf(value)
		if valueReflect.Type().AssignableTo(fieldType) {
			field.Set(valueReflect)
		} else {
			return fmt.Errorf("unsupported type conversion: %v to %v", valueReflect.Type(), fieldType)
		}
	}
	return nil
}

