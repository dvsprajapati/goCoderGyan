// https://www.youtube.com/watch?v=MmcBtpVH3t4&list=PLm-0VhU-Ztlq36F4yYBbmAqq81M1NuWE3&index=19

package main

import "fmt"

type PrinterI interface {
	Printers()
}

type ScannerI interface {
	Scanner()
}

// Interface Embedding
type PrinScanI interface {
	PrinterI
	ScannerI
}

type PrintScan struct{}

func (p PrintScan) Printers() {
	fmt.Println("Printed successfully")
}

func (p PrintScan) Scanner() {
	fmt.Println("Scanned succefully")
}

func PrintScanner(ps PrinScanI) {
	ps.Printers()
	ps.Scanner()

}

func main() {
	obj := PrintScan{}
	PrintScanner(obj)

}
