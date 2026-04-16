// Type Conversion in Go
// Go has strict type conversion rules - you must explicitly convert between types (except for some specific cases like numeric types).
// There is no implicit type conversion in Go.

package main

import (
	"fmt"
	"strconv"
)

func main() {

	//1. Numeric Type Conversions
	var i int = 42
	var f float64 = float64(i) // int to float64
	var u uint = uint(f)       // float64 to uint

	fmt.Printf("i = %v, type: %T\n", i, i) // i = 42, type: int
	fmt.Printf("f = %v, type: %T\n", f, f) // f = 42, type: float64
	fmt.Printf("u = %v, type: %T\n", u, u) // u = 42, type: uint

	//2. Integer to Float and vice versa

	// Integer to Float
	var x int = 10
	var y float64 = float64(x)
	fmt.Printf("int to float: %v -> %v\n", x, y)

	// Float to Integer (truncates decimal part)
	var a float64 = 3.14
	var b int = int(a) // Becomes 3 (truncated)
	fmt.Printf("float to int: %v -> %v\n", a, b)

	// Float to Integer with rounding
	var c float64 = 3.75
	var d int = int(c + 0.5) // Manual rounding
	fmt.Printf("rounded: %v -> %v\n", c, d)

	// 3. String Conversions
	// String to int
	s1 := "123"
	num, _ := strconv.Atoi(s1) // String to int
	fmt.Printf("String '%s' to int: %d\n", s1, num)

	s2 := "3.14"
	fl, _ := strconv.ParseFloat(s2, 64) // String to float64
	fmt.Printf("String '%s' to float: %f\n", s2, fl)

	// int to string
	k := 456
	str1 := strconv.Itoa(i) // Int to string
	fmt.Printf("Int %d to string: '%s'\n", k, str1)

	f2 := 2.718
	str2 := fmt.Sprintf("%f", f2) // Float to string using fmt
	fmt.Printf("Float %v to string: '%s'\n", f2, str2)

	str3 := strconv.FormatFloat(f2, 'f', 2, 64) // More control
	fmt.Printf("Float with 2 decimals: '%s'\n", str3)

	// 4. Byte and Rune Conversions

	// String to byte slice and back
	str := "Hello"
	bytes := []byte(str)  // String to []byte
	str4 := string(bytes) // []byte to string
	fmt.Printf("Original: %s\nBytes: %v\nBack to string: %s\n", str, bytes, str4)

	// String to rune slice (for Unicode)
	runes := []rune(str)  // String to []rune
	str5 := string(runes) // []rune to string
	fmt.Printf("Runes: %v\nBack to string: %s\n", runes, str5)

	// Individual character conversion
	ch := 'A'           // rune type
	byteVal := byte(ch) // rune to byte (if ASCII)
	fmt.Printf("Rune '%c' to byte: %v\n", ch, byteVal)
}
