package main

import "fmt"

//enumerated type

// Go's approach to enums using constants and iota provides flexibility while maintaining type safety and performance.
// The lack of built-in enums is compensated by the ability to create rich, type-safe enums with custom behavior.

// Key Points Summary:
// 1.iota - Auto-incrementing constant generator
// 2.String Representation - Always implement String() method
// 3.Validation - Create ParseXxx() functions for safe parsing
// 4.Iteration - Provide AllXxx() function to get all values
// 5.JSON Support - Implement MarshalJSON() and UnmarshalJSON()
// 6.Bitmask Enums - Use 1 << iota for flags
// 7.Type Safety - Use unexported types for compile-time safety
// 8.Rich Enums - Use structs for enums with additional data

type OrderStatus int // user defined custom type

// type OrderStatus string // if you want used as string

const (
	Received OrderStatus = iota
	Confirmed
	Prepared
	Delivered
)

// const (
// 	Received  OrderStatus = "received"
// 	Confirmed             = "confirmed"
// 	Prepared              = "prepared"
// 	Delivered             = "Delivered"
// )

func changeOrderStatus(status OrderStatus) {
	fmt.Println("Changing order status to:", status)
}

func main() {
	changeOrderStatus(Prepared)
}
