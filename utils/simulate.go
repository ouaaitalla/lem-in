package utils

import (
	"fmt"
	"strings"
)

// Simulate moves ants through the given paths according to the assignment.
// Each path is an ordered list of rooms from start to end.
// assign[i] is the number of ants that should traverse paths[i].
//
// Ants are numbered globally starting from 1. Within each path they
// move in a pipeline fashion: one new ant enters per turn, each ant
// advances one room per turn. Because paths are node-disjoint (from
// the max-flow on a node-split graph), no cross-path conflicts arise.
func Simulate(paths []Path, assign []int) {
	// Compute the global ant-ID offset for each path.
	// Path 0 gets ant IDs 1 .. assign[0]
	// Path 1 gets ant IDs assign[0]+1 .. assign[0]+assign[1]
	// etc.
	offset := make([]int, len(paths))
	for i := 1; i < len(paths); i++ {
		offset[i] = offset[i-1] + assign[i-1]
	}

	// Determine the total number of turns needed.
	// For path i with L edges and K ants the last ant finishes at turn L+K-1.
	maxTurns := 0
	for i, p := range paths {
		if assign[i] == 0 {
			continue
		}
		edges := len(p.Rooms) - 1 // number of edges in this path
		turns := edges + assign[i] - 1
		if turns > maxTurns {
			maxTurns = turns
		}
	}

	fmt.Println() // blank line separating input from moves

	for t := 1; t <= maxTurns; t++ {
		var moves []string

		for pi, p := range paths {
			K := assign[pi]
			if K == 0 {
				continue
			}
			L := len(p.Rooms) - 1 // edge count

			// Ant number a (1-indexed, local to this path):
			//   enters at turn a  →  at turn t it is at Rooms[t-a+1]
			//   valid when a <= t  and  t-a+1 <= L  (hasn't gone past end)
			//   i.e.  a >= t-L+1  and  a <= t, clamped to [1, K]
			aMin := t - L + 1
			if aMin < 1 {
				aMin = 1
			}
			aMax := t
			if aMax > K {
				aMax = K
			}

			for a := aMin; a <= aMax; a++ {
				pos := t - a + 1           // index in Rooms
				globalID := offset[pi] + a // unique ant ID
				moves = append(moves, fmt.Sprintf("L%d-%s", globalID, p.Rooms[pos]))
			}
		}

		if len(moves) == 0 {
			break
		}
		fmt.Println(strings.Join(moves, " "))
	}
}
