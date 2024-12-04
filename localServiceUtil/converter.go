package localServiceUtil

import (
	"encoding/json"
	"reflect"
	"strings"
)

func MapToStruct(input interface{}, output interface{}, mapping map[interface{}]interface{}) error {
	inputVal := reflect.ValueOf(input).Elem()
	outputVal := reflect.ValueOf(output).Elem()

	for srcField, dstField := range mapping {
		srcPath := getFieldPath(inputVal, reflect.ValueOf(srcField).Elem())
		dstPath := getFieldPath(outputVal, reflect.ValueOf(dstField).Elem())

		if srcPath == "" || dstPath == "" {
			continue
		}

		value, found := getValueByPath(inputVal.Interface(), srcPath)
		if !found {
			continue
		}

		setPathValue(outputVal.Interface(), dstPath, value)
	}

	return nil
}

func getFieldPath(base reflect.Value, field reflect.Value) string {
	baseType := base.Type()
	fieldType := field.Type()

	for i := 0; i < baseType.NumField(); i++ {
		if baseType.Field(i).Type == fieldType {
			return baseType.Field(i).Tag.Get("json")
		}
	}
	return ""
}

// 递归获取值
func getValueByPath(data interface{}, path string) (interface{}, bool) {
	dataMap := structToMap(data)
	keys := strings.Split(path, ".")
	current := dataMap
	for _, key := range keys {
		value, ok := current[key]
		if !ok {
			return nil, false
		}
		if reflect.TypeOf(value).Kind() == reflect.Map {
			current = value.(map[string]interface{})
		} else {
			return value, true
		}
	}
	return current, true
}

func structToMap(data interface{}) map[string]interface{} {
	dataBytes, _ := json.Marshal(data)
	var dataMap map[string]interface{}
	json.Unmarshal(dataBytes, &dataMap)
	return dataMap
}

// 递归设置值，并初始化嵌套结构体
func setPathValue(data interface{}, path string, value interface{}) {
	keys := strings.Split(path, ".")
	current := reflect.ValueOf(data).Elem()
	for i, key := range keys {
		if i == len(keys)-1 {
			if current.FieldByName(camelCase(key)).Kind() == reflect.Slice && reflect.TypeOf(value).Kind() == reflect.Slice {
				srcSlice := reflect.ValueOf(value)
				elemType := current.FieldByName(camelCase(key)).Type().Elem()

				slice := reflect.MakeSlice(reflect.SliceOf(elemType), srcSlice.Len(), srcSlice.Len())
				for j := 0; j < srcSlice.Len(); j++ {
					item := reflect.New(elemType).Elem()
					setFields(srcSlice.Index(j), &item)
					slice.Index(j).Set(item)
				}
				current.FieldByName(camelCase(key)).Set(slice)
			} else {
				current.FieldByName(camelCase(key)).Set(reflect.ValueOf(value))
			}
		} else {
			field := current.FieldByName(camelCase(key))
			if field.Kind() == reflect.Ptr {
				if field.IsNil() {
					field.Set(reflect.New(field.Type().Elem()))
				}
				current = field.Elem()
			} else if field.Kind() == reflect.Struct {
				current = field
			}
		}
	}
}

func setFields(src reflect.Value, dst *reflect.Value) {
	dstFields := make(map[string]reflect.Value)
	for i := 0; i < dst.NumField(); i++ {
		field := dst.Type().Field(i)
		dstFields[field.Name] = dst.Field(i)
	}

	for i := 0; i < src.NumField(); i++ {
		field := src.Type().Field(i)
		srcField := src.Field(i)
		if dstField, ok := dstFields[field.Name]; ok && srcField.Type().AssignableTo(dstField.Type()) {
			dstField.Set(srcField)
		}
	}
}

// 驼峰命名转换
func camelCase(s string) string {
	parts := strings.Split(s, "_")
	for i := range parts {
		if i > 0 {
			parts[i] = strings.Title(parts[i])
		}
	}
	return strings.Join(parts, "")
}
