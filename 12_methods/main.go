package main

import "fmt"

type User struct {
	Name string
	Age  int
}

// Method (receiver = User)
func (u User) PrintInfo() {
	fmt.Println("Name:", u.Name)
	fmt.Println("Age:", u.Age)
}

func main() {
	u1 := User{Name: "Divyesh", Age: 25}
	u1.PrintInfo() // calling method
}
