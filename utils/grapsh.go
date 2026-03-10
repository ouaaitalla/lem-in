package utils

import (
    "fmt"
    "sort"
)

func NewGraph(n int) *Graph {
    g := &Graph{Adj: make([][]*Edge, n)}
    for i := range g.Adj { 
        g.Adj[i] = []*Edge{} 
    }
    return g
}

func (g *Graph) AddEdge(u, v, cap int) {
    a := &Edge{To: v, Cap: cap, Orig: cap}
    b := &Edge{To: u, Cap: 0, Orig: 0}
    a.Rev = len(g.Adj[v])
    b.Rev = len(g.Adj[u])
    g.Adj[u] = append(g.Adj[u], a)
    g.Adj[v] = append(g.Adj[v], b)
}

// BuildGraph applies node splitting and returns graph and source/sink ids
func BuildGraph(f *Farm) (*Graph, int, int) {
    // compute number of nodes
    // For each non start/end room we create two nodes
    idIn := map[string]int{}
    idOut := map[string]int{}
    idSingle := map[string]int{}
    idx := 0
    // allocate start and end first
    idSingle[f.Start] = idx
    idx++
    idSingle[f.End] = idx
    idx++
    // assign others
    // deterministic order: sort room names
    names := []string{}
    for name := range f.Rooms {
         if name != f.Start && name != f.End {
             names = append(names, name) 
            } 
    }
    sortStrings(names)
    for _, name := range names {
        idIn[name] = idx; idx++
        idOut[name] = idx; idx++
    }
    // create graph
    g := NewGraph(idx)
    // connect in->out with capacity 1
    for name := range idIn {
        g.AddEdge(idIn[name], idOut[name], 1)
    }
    // helper getters
    getIn := func(name string) int {
        if name == f.Start { return idSingle[f.Start] }
        if name == f.End { return idSingle[f.End] }
        return idIn[name]
    }
    getOut := func(name string) int {
        if name == f.Start { return idSingle[f.Start] }
        if name == f.End { return idSingle[f.End] }
        return idOut[name]
    }
    // add links
    for _, l := range f.Links {
        a, b := l[0], l[1]
        u := getOut(a)
        v := getIn(b)
        // capacity 1 (edge/node disjoint)
        g.AddEdge(u, v, 1)
        // other direction
        u2 := getOut(b)
        v2 := getIn(a)
        g.AddEdge(u2, v2, 1)
    }
    src := idSingle[f.Start]
    sink := idSingle[f.End]
    // record mapping into Graph (we'll attach to farm by returning)
    // store mapping in farm via temporary fields? Instead pass farm alongside graph when extracting paths
    return g, src, sink
}

// Helper to debug
func (g *Graph) String() string {
    s := ""
    for i, edges := range g.Adj {
        for _, e := range edges {
            s += fmt.Sprintf("%d -> %d cap=%d orig=%d\n", i, e.To, e.Cap, e.Orig)
        }
    }
    return s
}

func sortStrings(s []string) {
    sort.Strings(s) 
}
