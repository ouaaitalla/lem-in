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
        fmt.Fprintln(os.Stderr, "ERROR: invalid data format ",err)
        os.Exit(1)
    }

    // build graph
    g, src, sink := utils.BuildGraph(farm)

    // max flow
    flow := utils.EdmondsKarp(g, src, sink)
    if flow == 0 {
        fmt.Fprintln(os.Stderr, "ERROR: invalid data format")
        os.Exit(1)
    }

    // extract paths
    paths := utils.ExtractPaths(g, src, sink, farm)
    if len(paths) == 0 {
        fmt.Fprintln(os.Stderr, "ERROR: invalid data format")
        os.Exit(1)
    }

    // distribute ants
    assign := utils.DistributeAnts(farm.Ants, paths)

    // print original input
    for _, line := range raw {
        fmt.Println(line)
    }

    // simulate
    utils.Simulate(paths, assign)

    fmt.Println("$")
}
