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

    // Read or process file here
}

/*
In Go (Golang), defer is used to postpone the execution of a function until the surrounding function finishes executing.

It is commonly used for:
- Closing files.
- Closing database connections.
- Releasing resources.
- Unlocking mutexes.
- Closing HTTP response bodies.
*/
