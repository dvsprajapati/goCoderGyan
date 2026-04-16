package main

import "fmt"

type Writer interface {
	Write(data string)
}

type ConsoleWriter struct{}

func (c ConsoleWriter) Write(data string) {
	fmt.Println("Writing to console:", data)
}

type FileWriter struct {
	filename string
}

func (f FileWriter) Write(data string) {
	fmt.Printf("Writing to file '%s': %s\n", f.filename, data)
}

func SaveData(w Writer, data string) {
	w.Write(data)
}

func main() {
	console := ConsoleWriter{}
	file := FileWriter{"output.txt"}

	// Create interface variables
	//var writer1 Writer = console
	//var writer2 Writer = file

	// Pass interface variables
	SaveData(console, "Hello Console")
	SaveData(file, "Hello File")

	// Can reassign
	//writer1 = file
	SaveData(file, "Reassigned to file")
}

//Writing to console: Hello Console
//Writing to file 'output.txt': Hello File
//Writing to file 'output.txt': Reassigned to file
