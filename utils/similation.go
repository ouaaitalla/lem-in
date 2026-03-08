package utils

import (
    "fmt"
)

func Simulate(paths []Path, assign []int) {
    // For each path create positions for rooms excluding start but including end
    m := len(paths)
    positions := make([][]int, m)
    entered := make([]int, m)
    assigned := assign
    // next ant number
    antNum := 1
    finished := 0
    totalAnts := 0
    for _, v := range assigned { totalAnts += v }
    // build positions
    for i, p := range paths {
        // rooms excluding start, include end
        positions[i] = make([]int, len(p.Rooms)-1)
    }

    for finished < totalAnts {
        moves := []string{}
        for i := 0; i < m; i++ {
            p := paths[i]
            pos := positions[i]
            L := len(pos)
            // move from end backwards
            for j := L-1; j >= 1; j-- {
                if pos[j-1] != 0 {
                    // can move into j if empty or it's end (index L-1)
                    if j == L-1 || pos[j] == 0 {
                        ant := pos[j-1]
                        pos[j-1] = 0
                        if j == L-1 {
                            // moved into end
                            finished++
                            moves = append(moves, fmt.Sprintf("L%d-%s", ant, p.Rooms[len(p.Rooms)-1]))
                        } else {
                            pos[j] = ant
                            moves = append(moves, fmt.Sprintf("L%d-%s", ant, p.Rooms[j]))
                        }
                    }
                }
            }
            // try to enter from start into pos[0]
            if L > 0 && pos[0] == 0 && entered[i] < assigned[i] {
                ant := antNum
                antNum++
                entered[i]++
                // if path length 1 (direct to end)
                if L == 1 {
                    finished++
                    moves = append(moves, fmt.Sprintf("L%d-%s", ant, p.Rooms[len(p.Rooms)-1]))
                } else {
                    pos[0] = ant
                    moves = append(moves, fmt.Sprintf("L%d-%s", ant, p.Rooms[1]))
                }
            }
        }
        if len(moves) > 0 {
            // print moves space separated
            for i, mv := range moves {
                if i > 0 { fmt.Print(" ") }
                fmt.Print(mv)
            }
            fmt.Println()
        } else {
            // deadlock; break to avoid infinite loop
            break
        }
    }
}
