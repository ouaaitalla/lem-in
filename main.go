package main

import (
    "fmt"
    "os"
	"lem-in/utils"
)

func main() {
    if len(os.Args) != 2 {
        fmt.Fprintln(os.Stderr, "ERROR: invalid data format")
        os.Exit(1)
    }
    filename := os.Args[1]
    raw, farm, err := utils.ParseFarmFile(filename)
    if err != nil {
        fmt.Fprintln(os.Stderr, "ERROR: invalid data format")
        os.Exit(1)
    }
	   // print original input
    for _, line := range raw {
        fmt.Println(line)
    }
}
