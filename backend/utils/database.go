package utils

import "reflect"

func StructToMap(obj any) (map[string]any, error) {
	updates := make(map[string]any)
	val := reflect.ValueOf(obj)

	for i := 0; i < val.NumField(); i++ {
		fieldValue := val.Field(i)
		tag := val.Type().Field(i).Tag.Get("json")

		if fieldValue.Kind() == reflect.Ptr && !fieldValue.IsNil() {
			updates[tag] = fieldValue.Elem().Interface()
		}
	}

	return updates, nil
}
