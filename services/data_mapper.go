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

// DataMapper converts between Go structs and Excel data structures
type DataMapper struct {
	dataTableService interfaces.DataTableService
}

// NewDataMapper creates a new DataMapper instance
func NewDataMapper() interfaces.DataMapper {
	return &DataMapper{
		dataTableService: NewDataTableService(),
	}
}

// ConvertToDataTable converts a list of objects to DataTable format using Excel tags
func (dm *DataMapper) ConvertToDataTable(data interface{}) (*models.DataTable, error) {
	return dm.dataTableService.CreateFromStructs("ExportData", data)
}

// ConvertToObjects converts DataTable to a list of objects using Excel tags
func (dm *DataMapper) ConvertToObjects(table *models.DataTable, result interface{}) error {
	return dm.dataTableService.ConvertToStructs(table, result)
}

// ConvertToExcelData converts a list of objects to Excel-compatible format (legacy method)
func (dm *DataMapper) ConvertToExcelData(data interface{}) ([]string, [][]string, error) {
	// Validate input is a slice
	dataValue := reflect.ValueOf(data)
	if dataValue.Kind() != reflect.Slice {
		return nil, nil, fmt.Errorf("data must be a slice")
	}

	if dataValue.Len() == 0 {
		return []string{}, [][]string{}, nil
	}

	// Get struct type from first element
	firstElem := dataValue.Index(0)
	t := firstElem.Type()
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	// Get Excel properties with their tags
	excelFields := dm.getExcelFields(t)
	if len(excelFields) == 0 {
		return nil, nil, fmt.Errorf("no fields found with excel tag")
	}

	// Sort by index
	sort.Slice(excelFields, func(i, j int) bool {
		return excelFields[i].Index < excelFields[j].Index
	})

	// Build headers
	headers := make([]string, len(excelFields))
	for i, field := range excelFields {
		headers[i] = field.ColumnName
	}

	// Build data rows
	rows := make([][]string, dataValue.Len())
	for i := 0; i < dataValue.Len(); i++ {
		item := dataValue.Index(i)
		row := make([]string, len(excelFields))
		
		v := item
		if v.Kind() == reflect.Ptr {
			if v.IsNil() {
				continue
			}
			v = v.Elem()
		}

		for j, field := range excelFields {
			fieldValue := v.FieldByName(field.FieldName)
			if fieldValue.IsValid() {
				row[j] = dm.valueToString(fieldValue)
			}
		}
		rows[i] = row
	}

	return headers, rows, nil
}

// ConvertToObjectsLegacy converts Excel data to a list of objects (legacy method)
func (dm *DataMapper) ConvertToObjectsLegacy(headers []string, data [][]string, result interface{}) error {
	// Validate result is a pointer to slice
	resultValue := reflect.ValueOf(result)
	if resultValue.Kind() != reflect.Ptr {
		return fmt.Errorf("result must be a pointer to a slice")
	}

	sliceValue := resultValue.Elem()
	if sliceValue.Kind() != reflect.Slice {
		return fmt.Errorf("result must be a pointer to a slice")
	}

	if len(data) == 0 {
		return nil
	}

	// Get element type from the slice
	elemType := sliceValue.Type().Elem()
	if elemType.Kind() == reflect.Ptr {
		elemType = elemType.Elem()
	}

	// Create header to field mapping
	headerToField := dm.createHeaderToFieldMap(elemType, headers)

	// Convert each row
	for _, row := range data {
		obj := reflect.New(elemType).Elem()

		for i, header := range headers {
			if i >= len(row) {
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

			cellValue := strings.TrimSpace(row[i])
			if cellValue == "" {
				continue
			}

			if err := dm.setFieldValue(field, cellValue); err != nil {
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

type excelFieldInfo struct {
	FieldName  string
	ColumnName string
	Index      int
}

func (dm *DataMapper) getExcelFields(t reflect.Type) []excelFieldInfo {
	var fields []excelFieldInfo

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}

		excelTag := field.Tag.Get("excel")
		if excelTag == "" {
			continue
		}

		columnTag := dm.parseExcelTag(excelTag)
		if columnTag == nil {
			continue
		}

		fields = append(fields, excelFieldInfo{
			FieldName:  field.Name,
			ColumnName: columnTag.ColumnName,
			Index:      columnTag.Index,
		})
	}

	return fields
}

func (dm *DataMapper) parseExcelTag(tag string) *models.ExcelColumnTag {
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

func (dm *DataMapper) createHeaderToFieldMap(t reflect.Type, headers []string) map[string]excelFieldInfo {
	headerMap := make(map[string]excelFieldInfo)

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}

		excelTag := field.Tag.Get("excel")
		if excelTag == "" {
			continue
		}

		columnTag := dm.parseExcelTag(excelTag)
		if columnTag == nil {
			continue
		}

		// Check if this header exists in the Excel file
		for _, header := range headers {
			if header == columnTag.ColumnName {
				headerMap[header] = excelFieldInfo{
					FieldName:  field.Name,
					ColumnName: columnTag.ColumnName,
					Index:      columnTag.Index,
				}
				break
			}
		}
	}

	return headerMap
}

func (dm *DataMapper) valueToString(v reflect.Value) string {
	if !v.IsValid() {
		return ""
	}

	switch v.Kind() {
	case reflect.String:
		return v.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(v.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(v.Float(), 'f', -1, 64)
	case reflect.Bool:
		return strconv.FormatBool(v.Bool())
	case reflect.Ptr:
		if v.IsNil() {
			return ""
		}
		return dm.valueToString(v.Elem())
	case reflect.Interface:
		if v.IsNil() {
			return ""
		}
		return dm.valueToString(v.Elem())
	default:
		return fmt.Sprintf("%v", v.Interface())
	}
}

func (dm *DataMapper) setFieldValue(field reflect.Value, value string) error {
	if !field.CanSet() {
		return fmt.Errorf("field cannot be set")
	}

	fieldType := field.Type()
	if fieldType.Kind() == reflect.Ptr {
		// Handle pointer types
		elemType := fieldType.Elem()
		elemValue := reflect.New(elemType).Elem()
		if err := dm.setValue(elemValue, value, elemType); err != nil {
			return err
		}
		field.Set(elemValue.Addr())
		return nil
	}

	return dm.setValue(field, value, fieldType)
}

func (dm *DataMapper) setValue(field reflect.Value, value string, fieldType reflect.Type) error {
	switch fieldType.Kind() {
	case reflect.String:
		field.SetString(value)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if intVal, err := strconv.ParseInt(value, 10, 64); err == nil {
			field.SetInt(intVal)
		} else {
			return err
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if uintVal, err := strconv.ParseUint(value, 10, 64); err == nil {
			field.SetUint(uintVal)
		} else {
			return err
		}
	case reflect.Float32, reflect.Float64:
		if floatVal, err := strconv.ParseFloat(value, 64); err == nil {
			field.SetFloat(floatVal)
		} else {
			return err
		}
	case reflect.Bool:
		if boolVal, err := strconv.ParseBool(value); err == nil {
			field.SetBool(boolVal)
		} else {
			return err
		}
	default:
		return fmt.Errorf("unsupported type: %v", fieldType)
	}
	return nil
}

