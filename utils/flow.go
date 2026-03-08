package utils

import "container/list"

func EdmondsKarp(g *Graph, s, t int) int {
    flow := 0
    n := len(g.Adj)
    for {
        parent := make([]*Edge, n)
        parentIdx := make([]int, n)
        q := list.New()
        q.PushBack(s)
        visited := make([]bool, n)
        visited[s] = true
        found := false
        for q.Len() > 0 && !found {
            u := q.Remove(q.Front()).(int)
            for i, e := range g.Adj[u] {
                if e.Cap > 0 && !visited[e.To] {
                    visited[e.To] = true
                    parent[e.To] = e
                    parentIdx[e.To] = i
                    q.PushBack(e.To)
                    if e.To == t { found = true; break }
                }
            }
        }
        if !visited[t] { break }
        // find bottleneck
        bottleneck := int(1e9)
        cur := t
        for cur != s {
            e := parent[cur]
            if e == nil { break }
            if e.Cap < bottleneck { bottleneck = e.Cap }
            // find reverse edge's from node
            // we need to find u such that g.Adj[u][parentIdx[cur]] == e
            // simpler: walk edges to find u: scan preimage
            // But we stored parent as pointer to edge; we need the u index. We'll find it by scanning adjacency lists (small cost).
            cur = findEdgeFrom(g, e)
        }
        // augment
        cur = t
        for cur != s {
            e := parent[cur]
            u := findEdgeFrom(g, e)
            e.Cap -= bottleneck
            // reverse edge
            rev := g.Adj[e.To][e.Rev]
            rev.Cap += bottleneck
            cur = u
        }
        flow += bottleneck
    }
    return flow
}

// findEdgeFrom returns the index of node u such that one of its adjacency edges points to the given edge pointer's To and Rev matches.
func findEdgeFrom(g *Graph, e *Edge) int {
    for u, edges := range g.Adj {
        for _, ee := range edges {
            if ee == e { return u }
        }
    }
    return -1
}
