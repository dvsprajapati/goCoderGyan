package main

import "fmt"

// Base interfaces
type Reader interface {
	Read() string
}

type Writer interface {
	Write(string)
}

type Closer interface {
	Close()
}

// Composed/Embedding interfaces
type ReadWriter interface {
	Reader
	Writer
}

// Composed/Embedding interfaces
type ReadWriteCloser interface {
	Reader
	Writer
	Closer
}

// Implementations
type File struct {
	name    string
	content string
	open    bool
}

func (f *File) Read() string {
	if !f.open {
		return ""
	}
	return f.content
}

func (f *File) Write(data string) {
	if f.open {
		f.content += data
	}
}

func (f *File) Close() {
	f.open = false
	fmt.Printf("File %s closed\n", f.name)
}

func OpenFile(name string) *File {
	return &File{
		name:    name,
		content: "",
		open:    true,
	}
}

// Another implementation
type Buffer struct {
	data []string
}

func (b *Buffer) Read() string {
	if len(b.data) == 0 {
		return ""
	}
	result := b.data[0]
	b.data = b.data[1:]
	return result
}

func (b *Buffer) Write(data string) {
	b.data = append(b.data, data)
}

func process(rw ReadWriter) {
	rw.Write("Hello, ")
	rw.Write("World!")
	fmt.Println("Read:", rw.Read())
}

// Moved Document and AdvancedReader outside main()
type AdvancedReader interface {
	Reader
	ReadAll() []string
}

type Document struct {
	lines []string
}

func (d *Document) Read() string {
	if len(d.lines) == 0 {
		return ""
	}
	return d.lines[0]
}

func (d *Document) ReadAll() []string {
	return d.lines
}

func main() {
	// Using composed interfaces
	file := OpenFile("test.txt")
	var rwc ReadWriteCloser = file

	rwc.Write("Data line 1\n")
	rwc.Write("Data line 2\n")
	fmt.Println("File content:", rwc.Read())
	rwc.Close()

	// Using ReadWriter interface
	buffer := &Buffer{}
	process(buffer)

	// Interface embedding
	doc := &Document{lines: []string{"Line 1", "Line 2", "Line 3"}}
	var ar AdvancedReader = doc
	fmt.Println("\nDocument first line:", ar.Read())
	fmt.Println("All lines:", ar.ReadAll())
}
