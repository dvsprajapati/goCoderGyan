package main

import (
	"fmt"
	"sync"
)

type singleton struct {
	Name string
}

var instance *singleton
var once sync.Once

func GetInstance() *singleton {
	once.Do(func() {
		instance = &singleton{Name: "Go Singleton"}
	})
	return instance
}
func main() {
	s1 := GetInstance()
	s2 := GetInstance()

	fmt.Println(s1 == s2) // true, both point to the same instance
}
