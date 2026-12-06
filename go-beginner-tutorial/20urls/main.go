package main

import (
	"fmt"
	"net/url"
)

const myurl string = "https://lco.dev:3000/learn?coursename=golang&payment=456dfg567"

func main() {
	fmt.Println("Welcome to urls in golang")
	fmt.Println(myurl)

	// parsing
	result, _ := url.Parse(myurl)
	fmt.Println("Scheme", result.Scheme)
	fmt.Println("Host", result.Host)
	fmt.Println("Path", result.Path)
	fmt.Println("Port", result.Port())
	fmt.Println("myQuery", result.Query())
	fmt.Println("Raw query", result.RawQuery)

	qparams := result.Query()
	fmt.Printf("The type of query params are: %T\n", qparams)
	fmt.Println(qparams["coursename"])
	fmt.Println(qparams["payment"])

	for _, val := range qparams {
		fmt.Println("Param is: ", val)
	}

	partsOfUrl := &url.URL{
		Scheme:  "https",
		Host:    "lco.dev",
		Path:    "/tutcss",
		RawPath: "user=deep",
	}

	fmt.Println("parts of the url", partsOfUrl)
}


// Scheme https
// Host lco.dev:3000
// Path /learn
// Port 3000
// myQuery map[coursename:[golang] payment:[456dfg567]]
// Raw query coursename=golang&payment=456dfg567
// The type of query params are: url.Values
// [golang]
// [456dfg567]
// Param is:  [golang]
// Param is:  [456dfg567]
// parts of the url https://lco.dev/tutcss
