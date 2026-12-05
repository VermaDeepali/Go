package main

import (
    "fmt"
    "os"
)

func main() {
    file, err := os.Open("example.txt")

    if err != nil {
        fmt.Println("Error opening file:", err)
        return
    }

    defer file.Close()

    fmt.Println("File opened successfully")
}

/*
In Go (Golang), defer is used to postpone the execution of a function until the surrounding function finishes executing.

It is commonly used for:
- Closing files.
- Closing database connections.
- Releasing resources.

// It run in LIFO manner
- Unlocking mutexes.
- Closing HTTP response bodies.
*/


/*
func main() {
	fmt.Println("Defer in golang")

	defer fmt.Println("World")
	defer fmt.Println("One")
	defer fmt.Println("Two")

	fmt.Println("Hello")

	myDefer()
}

func myDefer() {
	for i := 0; i < 5; i++ {
		defer fmt.Println(i)
	}
}

// output

Defer in golang
Hello
4
3
2
1
0
Two
One
World

*/

// It run in LIFO manner
