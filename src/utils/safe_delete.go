package utils

import (
	"reflect"

	"gorm.io/gorm"
)

func IsEmpty(v interface{}) bool {
	if v == nil {
		return true
	}
	value := reflect.ValueOf(v)
	switch value.Kind() {
	case reflect.Map, reflect.Slice:
		return value.Len() == 0
	default:
		return reflect.ValueOf(v).IsZero()
	}
}

func IterateStruct(s interface{}, judge func(field reflect.StructField) bool) interface{} {
	r := reflect.TypeOf(s)
	value := reflect.ValueOf(s)

	if r.Kind() == reflect.Ptr {
		r = r.Elem()
		value = value.Elem()
	}

	var val interface{} = nil
	for i := 0; i < r.NumField(); i++ {
		field := r.Field(i)
		if judge(field) {
			val = value.Field(i).Interface()
		} else if field.Type.Kind() == reflect.Struct {
			val = IterateStruct(value.Field(i).Interface(), judge)
		}

		if val != nil {
			break
		}
	}
	return val
}

func SafeDelete(db *gorm.DB, s interface{}) bool {
	r := reflect.TypeOf(s)
	value := reflect.ValueOf(s)

	if r.Kind() == reflect.Ptr {
		r = r.Elem()
		value = value.Elem()
	}

	val := IterateStruct(s, func(field reflect.StructField) bool {
		if field.Name == "ID" {
			return true
		} else if conf, ok := field.Tag.Lookup("gorm"); ok {
			if conf == "primary_key" || conf == "primaryKey" {
				return true
			}
		}
		return false
	})

	if val == nil || IsEmpty(val) {
		return false
	}

	db.Delete(s)
	return true
}
