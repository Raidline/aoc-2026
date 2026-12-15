package day6

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type graph struct {
	vertices map[string]*vertice
}

type vertice struct {
	id    string
	v     int
	p     point
	edges []*edge
}

type edge struct {
	from *vertice
	to   *vertice
}

type point struct{ x, y int }

func ExA(lines []string) (int, error) {
	g := buildGraph(lines)

	var origin *vertice
	for _, v := range g.vertices {
		if len(v.edges) == 2 {
			origin = v
			break
		}
	}

	grid, size, err := mapGrid(origin, point{x: 0, y: 0})
	if err != nil {
		return 0, err
	}

	center := point{size.x / 2, size.y / 2}
	for id, p := range grid {
		if p == center {
			return g.vertices[id].v, nil
		}
	}

	return 0, errors.New("no center vertice")
}

func ExB(lines []string) (int, error) {
	g := buildGraph(lines)

	var origin *vertice
	for _, v := range g.vertices {
		if len(v.edges) == 2 {
			origin = v
			break
		}
	}

	p1 := point{x: 47, y: 30}
	p2 := point{x: 29, y: 59}
	p3 := point{x: 56, y: 35}

	grid, _, err := mapGrid(origin, point{x: 0, y: 0})
	if err != nil {
		return 0, err
	}

	t := grid["2026"]
	gp1 := grid["1"]
	gp2 := grid["2"]
	gp3 := grid["3"]

	det := float64((gp2.x-gp1.x)*(gp3.y-gp1.y) - (gp3.x-gp1.x)*(gp2.y-gp1.y))

	b := float64((t.x-gp1.x)*(gp3.y-gp1.y)-(gp3.x-gp1.x)*(t.y-gp1.y)) / det
	c := float64((gp2.x-gp1.x)*(t.y-gp1.y)-(t.x-gp1.x)*(gp2.y-gp1.y)) / det
	a := 1 - b - c

	x := a*float64(p1.x) + b*float64(p2.x) + c*float64(p3.x)
	y := a*float64(p1.y) + b*float64(p2.y) + c*float64(p3.y)

	fmt.Printf("%.2f,%.2f\n", x, y)
	return 0, nil
}

func buildGraph(lines []string) *graph {
	g := &graph{
		vertices: map[string]*vertice{},
	}

	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}

		left, right, _ := strings.Cut(l, "-")
		main := g.getVertice(left)

		for c := range strings.SplitSeq(right, ",") {
			target := g.getVertice(c)
			main.connect(target)
			target.connect(main)
		}
	}

	return g
}

func (v *vertice) connect(t *vertice) {
	for _, e := range v.edges {
		if e.to == t {
			return
		}
	}
	v.edges = append(v.edges, &edge{from: v, to: t})
}

func (g *graph) getVertice(v string) *vertice {
	if vert, ok := g.vertices[v]; ok {
		return vert
	}

	value, _ := strconv.Atoi(v)
	vert := &vertice{
		id:    v,
		v:     value,
		edges: make([]*edge, 0),
	}
	g.vertices[v] = vert

	return vert
}

func mapGrid(origin *vertice, originPoint point) (map[string]point, point, error) {
	if origin == nil {
		return nil, point{}, errors.New("no corner found")
	}

	grid := map[string]point{}
	size := point{}

	place := func(v *vertice, p point) {
		v.p = p
		grid[v.id] = p
		size.x = max(size.x, p.x)
		size.y = max(size.y, p.y)
	}

	place(origin, point{0, 0})

	// the first neighbour fixes the x axis, the second the y axis
	place(origin.edges[0].to, point{1, 0})
	place(origin.edges[1].to, point{0, 1})
	layer := []*vertice{origin.edges[0].to, origin.edges[1].to}

	for len(layer) > 0 {
		var next []*vertice
		seen := map[string]bool{}

		for _, v := range layer {
			for _, e := range v.edges {
				if _, ok := grid[e.to.id]; ok || seen[e.to.id] {
					continue
				}
				seen[e.to.id] = true
				next = append(next, e.to)
			}
		}

		resolved := make([]point, len(next))
		for i, n := range next {
			var parents []point
			for _, e := range n.edges {
				if p, ok := grid[e.to.id]; ok {
					parents = append(parents, p)
				}
			}

			switch len(parents) {
			case 2:
				resolved[i] = point{max(parents[0].x, parents[1].x), max(parents[0].y, parents[1].y)}
			case 1:
				p := parents[0]
				if p.y == 0 {
					resolved[i] = point{p.x + 1, 0}
				} else {
					resolved[i] = point{0, p.y + 1}
				}
			}
		}

		for i, n := range next {
			place(n, resolved[i])
		}
		layer = next
	}

	// the grid is built relative to the origin, shift it to originPoint at the end
	for id, p := range grid {
		p = point{p.x + originPoint.x, p.y + originPoint.y}
		grid[id] = p
	}

	return grid, size, nil
}
