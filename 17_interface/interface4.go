package main

import "fmt"

// Empty Interface and Type Assertion

type Any interface{}

func processAnything(value Any) {
	fmt.Printf("Value:%v, Type:%T\n", value, value)

	switch v := value.(type) {
	case int:
		fmt.Printf("It's an integer:%d\n", v*2)
	case string:
		fmt.Printf("It's a string:%s(length:%d)\n", v, len(v))
	case bool:
		fmt.Printf("It's a boolean:%v\n", !v)
	case []int:
		fmt.Printf("It's Slice of Integer:%v\n", v)
	default:
		fmt.Println("Unknow Data Type!")
	}

}

func main() {

	var anything Any

	anything = 42
	processAnything(anything)

	anything = "Hello GO!"
	processAnything(anything)

	anything = []int{1, 2, 3, 4, 5, 6}
	processAnything(anything)

	// Type assertion with comma-ok idiom
	fmt.Println("\nType assertions:")

	var val Any = "golang"

	// Safe type assertion
	if str, ok := val.(string); ok {
		fmt.Printf("It's a string: %s\n", str)
	} else {
		fmt.Println("Not a string!")
	}

	// This will fail safely
	if num, ok := val.(int); ok {
		fmt.Printf("It's an int: %d\n", num)
	} else {
		fmt.Println("Not an int!")
	}

}
