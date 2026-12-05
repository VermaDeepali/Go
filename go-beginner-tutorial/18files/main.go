package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	fmt.Println("Files in golang")

	content := "Hello world!!!"

	file, err := os.Create("./hello.txt") // give full file path

	if err != nil {
		panic(err)
	}

	length, err := io.WriteString(file, content)

	if err != nil {
		panic(err)
	}

	fmt.Println("length is :", length)

	defer file.Close()

	readFile("./hello.txt") // give full file path

}

func readFile(fileName string) {

	databyte, err := os.ReadFile(string(fileName))

	if err != nil {
		panic(err)
	}

	fmt.Println("Text data inside the file is \n", string(databyte))

}
