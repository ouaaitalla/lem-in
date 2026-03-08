package utils

// ExtractPaths pulls disjoint paths from graph flows (edges where orig>cap)
func ExtractPaths(g *Graph, src, sink int, farm *Farm) []Path {
    // Build mapping from node id to room names for out nodes and start/end
    idToOutRoom := map[int]string{}
    idStart := src
    idEnd := sink
    // Build maps similarly as BuildGraph did
    // Recreate node assignment to identify which nodes correspond to rooms
    // First, compute expected ids
    idIn := map[string]int{}
    idOut := map[string]int{}
    idSingle := map[string]int{}
    idx := 0
    idSingle[farm.Start] = idx; idx++
    idSingle[farm.End] = idx; idx++
    // deterministic ordering
    names := []string{}
    for name := range farm.Rooms { if name != farm.Start && name != farm.End { names = append(names, name) } }
    sortStrings(names)
    for _, name := range names {
        idIn[name] = idx; idx++
        idOut[name] = idx; idx++
    }
    for name, id := range idOut {
        idToOutRoom[id] = name
    }
    // map start and end
    idToOutRoom[idStart] = farm.Start
    idToOutRoom[idEnd] = farm.End

    paths := []Path{}
    // compute flowUsed on edges: flow = orig - cap
    flowUsed := make([][]int, len(g.Adj))
    for u := range g.Adj {
        flowUsed[u] = make([]int, len(g.Adj[u]))
        for i, e := range g.Adj[u] {
            flowUsed[u][i] = e.Orig - e.Cap
        }
    }

    // extract paths up to total flow
    for {
        // find path using edges with flowUsed>0
        prev := make([]int, len(g.Adj))
        prevEdge := make([]int, len(g.Adj))
        for i := range prev { prev[i] = -1; prevEdge[i] = -1 }
        q := []int{src}
        prev[src] = -2
        found := false
        for len(q) > 0 && !found {
            u := q[0]; q = q[1:]
            for i, e := range g.Adj[u] {
                if flowUsed[u][i] > 0 && prev[e.To] == -1 {
                    prev[e.To] = u
                    prevEdge[e.To] = i
                    q = append(q, e.To)
                    if e.To == sink { found = true; break }
                }
            }
        }
        if !found { break }
        // reconstruct
        cur := sink
        nodeSeq := []int{}
        for cur != src {
            nodeSeq = append([]int{cur}, nodeSeq...)
            u := prev[cur]
            ei := prevEdge[cur]
            flowUsed[u][ei]--
            cur = u
        }
        nodeSeq = append([]int{src}, nodeSeq...)
        // compress to room names: include start, then for each out-node include room name, finally end
        rooms := []string{}
        // include start
        rooms = append(rooms, farm.Start)
        for _, node := range nodeSeq[1:] {
            if name, ok := idToOutRoom[node]; ok {
                if name == farm.End { rooms = append(rooms, name); continue }
                // it's an out node -> append room
                rooms = append(rooms, name)
            }
        }
        // ensure last is end
        if rooms[len(rooms)-1] != farm.End {
            rooms = append(rooms, farm.End)
        }
        paths = append(paths, Path{Rooms: rooms})
    }
    return paths
}
