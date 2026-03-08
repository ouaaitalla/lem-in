package utils

import "sort"

func DistributeAnts(ants int, paths []Path) []int {
	m := len(paths)
	assign := make([]int, m)
	if m == 0 {
		return assign
	}
	// compute lengths (edges count)
	lens := make([]int, m)
	idxs := make([]int, m)
	for i, p := range paths {
		lens[i] = len(p.Rooms) - 1
		idxs[i] = i
	}
	sort.Slice(idxs, func(i, j int) bool { return lens[idxs[i]] < lens[idxs[j]] })
	// greedy allocate to minimize turns
	antsLeft := ants
	for antsLeft > 0 {
		// choose a starting path so we always have a valid index
		best := idxs[0]
		bestVal := lens[best] + assign[best]
		// inspect the rest
		for _, i := range idxs[1:] {
			if val := lens[i] + assign[i]; val < bestVal {
				bestVal = val
				best = i
			}
		}
		assign[best]++
		antsLeft--
	}
	return assign
}
