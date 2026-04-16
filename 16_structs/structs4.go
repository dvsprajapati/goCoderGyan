package main

import "fmt"

func main() {
	// Anonymous struct
	person := struct {
		Name string
		Age  int
		Tags []string
	}{
		Name: "Bob",
		Age:  40,
		Tags: []string{"golang", "backend", "devops"},
	}

	fmt.Printf("Anonymous struct: %+v\n", person)
	fmt.Printf("Type: %T\n", person)

	// Inline anonymous struct
	config := struct {
		Host     string
		Port     int
		Timeout  int
		Features map[string]bool
	}{
		Host:    "localhost",
		Port:    8080,
		Timeout: 30,
		Features: map[string]bool{
			"logging": true,
			"metrics": true,
			"tracing": false,
		},
	}

	fmt.Printf("\nConfig: %+v\n", config)

	// Anonymous struct as parameter
	printPerson := func(p struct {
		Name string
		Age  int
		Tags []string
	}) {
		fmt.Printf("\n Name: %s, Age: %d, tags: %v \n", p.Name, p.Age, p.Tags)
	}

	printPerson(person)

	// Anonymous struct in return type
	getUser := func(id int) struct {
		ID   int
		Name string
		Role string
	} {
		return struct {
			ID   int
			Name string
			Role string
		}{
			ID:   id,
			Name: "Anonymous User",
			Role: "guest",
		}
	}

	user := getUser(1)
	fmt.Printf("\n User: %+v\n", user)
}
