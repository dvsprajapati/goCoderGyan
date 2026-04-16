package main

import (
	"fmt"
	"os"
)

// func main() {

// 	f, err := os.Open("example.txt")

// 	if err != nil {
// 		// log the error
// 		panic(err)
// 	}

// 	fileInfo, err := f.Stat()
// 	if err != nil {
// 		// log the error
// 		panic(err)
// 	}
// 	fmt.Println("FileName:", fileInfo.Name())
// 	fmt.Println("File or folder:", fileInfo.IsDir())
// 	fmt.Println("File Size:", fileInfo.Size())
// 	fmt.Println("File Permission:", fileInfo.Mode())
// 	fmt.Println("File modified:", fileInfo.ModTime())
// }

// Read file
// func main() {
// 	f, err := os.Open("example.txt")

// 	if err != nil {
// 		// log the error
// 		panic(err)
// 	}
// 	defer f.Close()
// 	fileInfo, err := f.Stat()
// 	buf := make([]byte, fileInfo.Size())
// 	d, err := f.Read(buf)
// 	if err != nil {
// 		panic(err)
// 	}
// 	for i := 0; i < len(buf); i++ {
// 		fmt.Println("Data:", d, string(buf[i]))
// 	}
// }

// func main() {
// 	// read file return all content and load into memory which is not good for large file size
// 	f, err := os.ReadFile("example.txt")
// 	if err != nil {
// 		panic(err)
// 	}
// 	fmt.Println(string(f))
// }

// read folders
// func main() {
// 	dir, err := os.Open("../")
// 	if err != nil {
// 		panic(err)
// 	}
// 	defer dir.Close()

// 	fileInfo, err := dir.ReadDir(-1)
// 	if err != nil {
// 		panic(err)
// 	}

// 	for _, fi := range fileInfo {
// 		fmt.Println(fi.Name(), fi.IsDir())
// 	}
// }

// create a file

// func main() {
// 	f, err := os.Create("example2.txt")
// 	if err != nil {
// 		panic(err)
// 	}
// 	defer f.Close()

// 	// f.WriteString("Hello go write. ")
// 	// f.WriteString("Go is nice Lang")

// 	// bytes := []byte("Hello Lang")
// 	// f.Write(bytes)
// }

// copy data from one file to another file using streamline

// func main() {
// 	sourceFile, err := os.Open("example.txt")
// 	if err != nil {
// 		panic(err)
// 	}

// 	defer sourceFile.Close()

// 	destFile, err := os.Create("example2.txt")
// 	if err != nil {
// 		panic(err)
// 	}
// 	defer destFile.Close()

// 	reader := bufio.NewReader(sourceFile)
// 	writer := bufio.NewWriter(destFile)

// 	for {
// 		b, err := reader.ReadByte()
// 		if err != nil {
// 			if err.Error() != "EOF" {
// 				panic(err)
// 			}
// 			break
// 		}

// 		errb := writer.WriteByte(b)
// 		if errb != nil {
// 			panic(errb)
// 		}

// 	}
// 	writer.Flush()
// 	fmt.Println("Written to file successfully")

// 	// also we can used copy function

// }

// How to Delete file
func main() {

	err := os.Remove("example2.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println("Deleted Successfully")

}
