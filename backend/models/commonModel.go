package models

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/iancoleman/strcase"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/modules/common"
	"gorm.io/gorm"
)

type CommonModel struct{}

func (CommonModel) ApplySorting(query *gorm.DB, sortings []common.SearchRequestSorting, def string) *gorm.DB {
	if len(sortings) == 0 {
		if def == "" {
			return query
		} else {
			return query.Order(def)
		}
	} else {
		for _, s := range sortings {
			direction := "ASC"
			if s.Desc {
				direction = "DESC"
			}
			query = query.Order(fmt.Sprintf("%s %s", strcase.ToSnake(s.ID), direction))
		}
		return query
	}
}

func (CommonModel) ApplyPagination(query *gorm.DB, pagination *common.SearchRequestPagination) *gorm.DB {
	if pagination != nil {
		pageIndex := pagination.PageIndex
		pageSize := pagination.PageSize

		offset := pageIndex * pageSize
		query = query.Offset(offset).Limit(pageSize)
	}
	return query
}

func (q CommonModel) ApplyFilters(query *gorm.DB, filters []common.SearchRequestFilter, model any, extra map[string]interface{}, columnPrefix string) (*gorm.DB, *common.ErrorResponse) {
	for _, filter := range filters {
		column, typ, err := GetModelColumnName(initializers.DB, model, CapitalizeFirstLetter(filter.ID))

		if err != nil {
			continue
		}

		// Resolve the pointer: if typ is *uint, realType becomes uint
		realType := typ
		if realType.Kind() == reflect.Ptr {
			realType = realType.Elem()
		}

		kind := realType.Kind()
		value := filter.Value

		// Check for all common numeric types
		isNumeric := (kind >= reflect.Int && kind <= reflect.Uint64) || (kind == reflect.Float32 || kind == reflect.Float64)

		if isNumeric {
			query = query.Where(fmt.Sprintf(columnPrefix+"%s = ?", column), value)
		} else {
			query = query.Where(fmt.Sprintf(columnPrefix+"%s like ?", column), fmt.Sprintf("%%%v%%", value))
		}
	}
	return query, nil
}

func (CommonModel) GetCount(query *gorm.DB) int64 {
	var totalCount int64 = 0
	query.Count(&totalCount)
	return totalCount
}

func GetModelColumnName(db *gorm.DB, model any, fieldName string) (string, reflect.Type, error) {
	stmt := &gorm.Statement{DB: db}
	if err := stmt.Parse(model); err != nil {
		return "", nil, err
	}

	// Replace only the last "Id" with "ID"
	if len(fieldName) >= 2 && fieldName[len(fieldName)-2:] == "Id" {
		fieldName = fieldName[:len(fieldName)-2] + "ID"
	}

	field := stmt.Schema.LookUpField(fieldName)
	if field == nil {
		return "", nil, fmt.Errorf("field %s not found in schema", fieldName)
	}
	return field.DBName, field.FieldType, nil
}

func CapitalizeFirstLetter(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
