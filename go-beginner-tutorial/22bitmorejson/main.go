package main

import (
	"encoding/json"
	"fmt"
)

type course struct {
	Name     string `json:"coursename"`
	Price    int
	Platform string   `json:"website"`
	Password string   `json:"-"`
	Tags     []string `json:"tags,omitempty"`
}

func main() {
	fmt.Println("Welcome to JSON videos.")
	EncodedJson()
}

func EncodedJson() {
	lcoCourses := []course{
		{"Reactjs Bootcamp", 299, "LearnCodeOnline.in", "abc123", []string{"web-dev", "js"}},
		{"MERN Bootcamp", 199, "LearnCodeOnline.in", "xyz123", []string{"full-stack", "js"}},
		{"Angular Bootcamp", 299, "LearnCodeOnline.in", "def123", nil},
	}

	// package this data as json data
	// finalJson, err := json.Marshal(lcoCourses)

	finalJson, err := json.MarshalIndent(lcoCourses, "", "\t")

	if err != nil {
		panic(err)
	}
	fmt.Printf("%s\n", finalJson)
}

/*
Welcome to JSON videos.
[{"Name":"Reactjs Bootcamp","Price":299,"Platform":"LearnCodeOnline.in","Password":"abc123","Tags":["web-dev","js"]},{"Name":"MERN Bootcamp","Price":199,"Platform":"LearnCodeOnline.in","Password":"xyz123","Tags":["full-stack","js"]},{"Name":"Angular Bootcamp","Price":299,"Platform":"LearnCodeOnline.in","Password":"def123","Tags":null}]

Welcome to JSON videos.
[
        {
                "Name": "Reactjs Bootcamp",
                "Price": 299,
                "Platform": "LearnCodeOnline.in",
                "Password": "abc123",
                "Tags": [
                        "web-dev",
                        "js"
                ]
        },
        {
                "Name": "MERN Bootcamp",
                "Price": 199,
                "Platform": "LearnCodeOnline.in",
                "Password": "xyz123",
                "Tags": [
                        "full-stack",
                        "js"
                ]
        },
        {
                "Name": "Angular Bootcamp",
                "Price": 299,
                "Platform": "LearnCodeOnline.in",
                "Password": "def123",
                "Tags": null
        }
]

Welcome to JSON videos.
[
        {
                "coursename": "Reactjs Bootcamp",
                "Price": 299,
                "website": "LearnCodeOnline.in",
                "tags": [
                        "web-dev",
                        "js"
                ]
        },
        {
                "coursename": "MERN Bootcamp",
                "Price": 199,
                "website": "LearnCodeOnline.in",
                "tags": [
                        "full-stack",
                        "js"
                ]
        },
        {
                "coursename": "Angular Bootcamp",
                "Price": 299,
                "website": "LearnCodeOnline.in"
        }
]
*/
