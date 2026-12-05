package main

import (
	"fmt"
	"io"
	"net/http"
)

const url = "https://www.lipsum.com/"

func main() {
	fmt.Println("Web request in golang")

	response, err := http.Get(url)

	if err != nil {
		panic(err)
	}

	fmt.Printf("Response is of type: %T\n", response)

	defer response.Body.Close() // caller's responsibility to close the connection

	datatypes, err := io.ReadAll(response.Body)

	if err != nil {
		panic(err)
	}

	content := string(datatypes)

	fmt.Println(content)
}
