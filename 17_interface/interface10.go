package main

import (
	"fmt"
	"reflect"
)

// 8. Advanced Interface Concepts

// 1. Self-referential interface
type Node interface {
	GetValue() interface{}
	GetChildren() []Node
	AddChild(Node)
}

type TreeNode struct {
	value    interface{}
	children []Node
}

func (tn *TreeNode) GetValue() interface{} {
	return tn.value
}

func (tn *TreeNode) GetChildren() []Node {
	return tn.children
}

func (tn *TreeNode) AddChild(child Node) {
	tn.children = append(tn.children, child)
}

// 2. Interface with unexported methods
type internal interface {
	internalMethod()
	ExportedMethod()
}

type Implementation struct{}

func (i Implementation) internalMethod() {
	fmt.Println("Internal method called")
}

func (i Implementation) ExportedMethod() {
	fmt.Println("Exported method called")
}

// 3. Reflection with interfaces
func inspectInterface(i interface{}) {
	v := reflect.ValueOf(i)
	t := reflect.TypeOf(i)

	fmt.Printf("\nInspecting interface: %v\n", i)
	fmt.Printf("Type: %v\n", t)
	fmt.Printf("Kind: %v\n", v.Kind())

	if v.Kind() == reflect.Ptr {
		v = v.Elem()
		t = t.Elem()
	}

	if v.Kind() == reflect.Struct {
		fmt.Printf("Number of fields: %d\n", v.NumField())

		for i := 0; i < v.NumField(); i++ {
			field := t.Field(i)
			value := v.Field(i)
			fmt.Printf("  Field %d: %s = %v\n", i, field.Name, value.Interface())
		}
	}
}

// 4. Type constraints with generics (Go 1.18+)
type Comparable interface {
	~int | ~float64 | ~string // Type constraint
}

func Max[T Comparable](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// 5. Interface embedding with method overriding
type Base interface {
	DoSomething()
}

type Extended interface {
	Base
	DoSomethingElse()
}

type MyImplementation struct{}

func (mi MyImplementation) DoSomething() {
	fmt.Println("Doing something")
}

func (mi MyImplementation) DoSomethingElse() {
	fmt.Println("Doing something else")
}

func main() {
	// Self-referential interface
	root := &TreeNode{value: "root"}
	child1 := &TreeNode{value: "child1"}
	child2 := &TreeNode{value: "child2"}

	root.AddChild(child1)
	root.AddChild(child2)

	fmt.Println("Tree root value:", root.GetValue())
	fmt.Println("Number of children:", len(root.GetChildren()))

	// Interface with unexported methods
	var impl internal = Implementation{}
	impl.ExportedMethod()
	// impl.internalMethod() // Can't call unexported method from outside package

	// Reflection inspection
	inspectInterface(Implementation{})
	inspectInterface(&TreeNode{value: "test", children: nil})

	// Generics with interfaces
	fmt.Println("\nGeneric Max function:")
	fmt.Println("Max(10, 20):", Max(10, 20))
	fmt.Println("Max(3.14, 2.71):", Max(3.14, 2.71))
	fmt.Println("Max('apple', 'banana'):", Max("apple", "banana"))

	// Interface embedding
	var ext Extended = MyImplementation{}
	ext.DoSomething()
	ext.DoSomethingElse()
}
