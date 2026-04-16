package main

import "fmt"

type User struct {
	Name string
}

func (u *User) UpdateName(newName string) {
	u.Name = newName
}

func main() {
	u := User{Name: "Old"}
	u.UpdateName("New")

	fmt.Println(u.Name)
}
