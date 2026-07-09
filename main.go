package main

import (
	"fmt"
)

func Sum(values ...any) any {
	var result any

	for _, value := range values {
		if result == nil {
			switch value := value.(type) {
			case int, float64, string:
				result = value
			default:
				return fmt.Errorf("this type is not supported: [%v]", value)
			}
			continue
		}

		switch value := value.(type) {
		case int:
			_, ok := result.(int)
			if !ok {
				return fmt.Errorf("there was an error trying to add [%v] to a [%T]", value, result)
			}
			result = result.(int) + value
		case float64:
			_, ok := result.(float64)
			if !ok {
				return fmt.Errorf("there was an error trying to add [%v] to a [%T]", value, result)
			}
			result = result.(float64) + value
		case string:
			_, ok := result.(string)
			if !ok {
				return fmt.Errorf("there was an error trying to add [%v] to a [%T]", value, result)
			}
			result = result.(string) + value
		default:
			return fmt.Errorf("this type is not supported: [%v]", value)
		}

	}
	return result
}
