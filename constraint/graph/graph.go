package graph

import (
	"errors"

	"github.com/joshjms/gotcfw/seed"
	"github.com/joshjms/gotcfw/template"
)

// Tree fills U and V with N-1 edges that form a random labeled tree on nodes [1, N].
// Each node i (i >= 2) is connected to a random node in [1, i-1] (Prüfer-like).
// The u/v assignment per edge is randomised so neither column is always the parent.
func Tree(U, V *template.Array[*template.Integer], n int64) error {
	if n < 2 {
		return errors.New("constraint/graph: tree requires n >= 2")
	}
	r := seed.Rand()
	type edge struct{ u, v int64 }
	edges := make([]edge, n-1)
	for i := range edges {
		parent := r.Int63n(int64(i)+1) + 1
		child := int64(i) + 2
		if r.Intn(2) == 0 {
			edges[i] = edge{parent, child}
		} else {
			edges[i] = edge{child, parent}
		}
	}
	U.Populate(n-1, func(i int64) *template.Integer {
		return (&template.Integer{}).SetValue(edges[i].u)
	})
	V.Populate(n-1, func(i int64) *template.Integer {
		return (&template.Integer{}).SetValue(edges[i].v)
	})
	return nil
}

// Graph fills U and V with m random edges on nodes [1, n].
// Edges may repeat unless Simple is true, in which case all edges are distinct.
// Self-loops are never generated.
func Graph(U, V *template.Array[*template.Integer], n, m int64, simple bool) error {
	if n < 2 {
		return errors.New("constraint/graph: graph requires n >= 2")
	}
	maxEdges := n * (n - 1) / 2
	if simple && m > maxEdges {
		return errors.New("constraint/graph: m exceeds maximum edges for a simple graph")
	}
	r := seed.Rand()
	type edge struct{ u, v int64 }
	edges := make([]edge, 0, m)
	if simple {
		seen := make(map[edge]struct{}, m)
		for int64(len(edges)) < m {
			u := r.Int63n(n) + 1
			v := r.Int63n(n) + 1
			if u == v {
				continue
			}
			// Normalise so u < v to treat (u,v) and (v,u) as the same edge.
			if u > v {
				u, v = v, u
			}
			e := edge{u, v}
			if _, exists := seen[e]; exists {
				continue
			}
			seen[e] = struct{}{}
			// Randomly assign which end is U vs V.
			if r.Intn(2) == 0 {
				edges = append(edges, edge{u, v})
			} else {
				edges = append(edges, edge{v, u})
			}
		}
	} else {
		for range m {
			u := r.Int63n(n) + 1
			v := r.Int63n(n) + 1
			for u == v {
				v = r.Int63n(n) + 1
			}
			edges = append(edges, edge{u, v})
		}
	}
	U.Populate(m, func(i int64) *template.Integer {
		return (&template.Integer{}).SetValue(edges[i].u)
	})
	V.Populate(m, func(i int64) *template.Integer {
		return (&template.Integer{}).SetValue(edges[i].v)
	})
	return nil
}

// DAG fills U and V with m random edges forming a DAG on nodes [1, n].
// All edges go from lower to higher node index, guaranteeing acyclicity.
func DAG(U, V *template.Array[*template.Integer], n, m int64, simple bool) error {
	if n < 2 {
		return errors.New("constraint/graph: DAG requires n >= 2")
	}
	maxEdges := n * (n - 1) / 2
	if m > maxEdges {
		return errors.New("constraint/graph: m exceeds maximum edges for a DAG")
	}
	r := seed.Rand()
	type edge struct{ u, v int64 }
	edges := make([]edge, 0, m)
	seen := make(map[edge]struct{}, m)
	for int64(len(edges)) < m {
		u := r.Int63n(n) + 1
		v := r.Int63n(n) + 1
		if u == v {
			continue
		}
		if u > v {
			u, v = v, u
		}
		e := edge{u, v}
		if simple {
			if _, exists := seen[e]; exists {
				continue
			}
			seen[e] = struct{}{}
		}
		edges = append(edges, e)
	}
	U.Populate(m, func(i int64) *template.Integer {
		return (&template.Integer{}).SetValue(edges[i].u)
	})
	V.Populate(m, func(i int64) *template.Integer {
		return (&template.Integer{}).SetValue(edges[i].v)
	})
	return nil
}
