package main

import (
	"fmt"
	"os"
	"lem-in/utils"
)

func main() {
	if len(os.Args) != 2 {
		utils.ExitError("ERROR: invalid data format")
	}

	farm, err := utils.ParseFile(os.Args[1])
	if err != nil {
		utils.ExitError(err.Error())
	}
	result, err := utils.BFS(farm)
	if err != nil {
		utils.ExitError("ERROR: invalid data format")
		return
	}
	fmt.Println(result)
	fmt.Println("Parsing successful!")
	fmt.Println("Ants:", farm.Ants)
	fmt.Println("Start:", farm.Start.Name)
	fmt.Println("End:", farm.End.Name)
}
