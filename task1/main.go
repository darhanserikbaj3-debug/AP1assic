package main

import "fmt"

var depth int

func trace(name string) func() {
	indent := ""
	for i := 0; i < depth; i++ {
		indent += "  "
	}
	fmt.Printf("%s-> %s\n", indent, name)
	depth++

	return func() {
		depth--
		indent := ""
		for i := 0; i < depth; i++ {
			indent += "  "
		}
		fmt.Printf("%s<- %s\n", indent, name)
	}
}

func fib(n int) int {
	defer trace(fmt.Sprintf("fib(%d)", n))()
	if n <= 1 {
		return n
	}
	return fib(n-1) + fib(n-2)
}

func copyBook(id int) (status string) {
	defer trace(fmt.Sprintf("copyBook(%d)", id))()
	defer func() {
		status += " (cleanup done)"
	}()

	fmt.Println("open source")
	defer fmt.Println("close source")

	if id <= 0 {
		return "invalid id"
	}

	fmt.Println("open target")
	defer fmt.Println("close target")

	return "copied"
}

func main() {
	res := fib(3)
	fmt.Printf("fib(3) = %d\n", res)

	s1 := copyBook(7)
	fmt.Printf("status: %s\n", s1)

	s2 := copyBook(0)
	fmt.Printf("status: %s\n", s2)
}
