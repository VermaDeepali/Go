package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

func main() {
	fmt.Println("Welcome to the web request verbs")
	// PerformGetRequest()
	PerformPostJsonRequest()
}

func PerformGetRequest() {
	const myurl = "http://localhost:3000/users"

	response, err := http.Get(myurl)
	if err != nil {
		panic(err)
	}
	defer response.Body.Close()

	fmt.Println("Status Code: ", response.StatusCode)
	fmt.Println("Content length is: ", response.ContentLength)

	var responseString strings.Builder
	content, _ := ioutil.ReadAll(response.Body)
	byteCount, _ := responseString.Write(content)

	fmt.Println("ByteCount is: ", byteCount)
	fmt.Println(responseString.String())

	// fmt.Println(content)
	// fmt.Println(string(content))

	// output
	/*Welcome to the web request verbs
	  Status Code:  200
	  Content length is:  40
	  ByteCount is:  40
	  {"message":"Users fetched successfully"}
	*/
}

func PerformPostJsonRequest() {
	const myurl = "http://localhost:3000/users"

	// fake payload json
	requestBody := strings.NewReader(`
	{
	"courseName": "Let's go with golang",
	"price": 0,
	"platform": "learnCodeOnline.in"
	}`)

	response, err := http.Post(myurl, "application/json", requestBody)

	if err != nil {
		panic(err)
	}

	defer response.Body.Close()

	content, _ := ioutil.ReadAll(response.Body)

	fmt.Println(string(content))

	/* output
		Welcome to the web request verbs
	{"message":"User created successfully","data":{"courseName":"Let's go with golang","price":0,"platform":"learnCodeOnline.in"}}
	*/

}
