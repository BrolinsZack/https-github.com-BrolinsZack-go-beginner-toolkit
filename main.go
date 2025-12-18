package main

import (
    "bufio"
    "fmt"
    "os"
    "strings"
)

func main() {
    reader := bufio.NewReader(os.Stdin)

    fmt.Print("Enter your name: ")
    input, _ := reader.ReadString('\n')
    name := strings.TrimSpace(input)

    if name == "" {
        fmt.Println("Hello, mysterious stranger!")
    } else {
        fmt.Printf("Hello, %s! Welcome to Go.\n", name)
    }
}
