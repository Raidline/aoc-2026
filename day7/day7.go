package day7

import (
	"fmt"
	"math/big"
	"raidline/aoc2026/utils"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// how many unknowns a relation may have before we throw it away
const maxTerms = 3

type point struct {
	x int
	y int
}

type node struct {
	id string
	p  point
}

type refPoint struct {
	id   string
	refs *utils.LinkedList[linkRef]
}

// a relation is:  cx,cy + sum(terms[id] * id) == 0
// "A is at c", "T is d from F" and "M is between L and R" are all just relations
type linkRef struct {
	terms  map[string]*big.Rat
	cx, cy *big.Rat
}

type value struct {
	x, y *big.Rat
}

var pointRegx = regexp.MustCompile(`(\w+) is at (-?\d+),(-?\d+)`)
var relativeRegx = regexp.MustCompile(`(\w+) is ([+-]\d+),([+-]\d+) from (\w+)`)
var betweenRegx = regexp.MustCompile(`(\w+) is between (\w+) and (\w+)`)

func ExA(lines []string) (int, error) {
	points, _, err := buildGrid(lines, "SHOVEL")

	if err != nil {
		return -1, err
	}
	shovel, ok := points["SHOVEL"]

	if !ok {
		return 0, fmt.Errorf("SHOVEL could not be found in the points map.. oops")
	}

	fmt.Printf("coords for shovel is : %d,%d\n", shovel.p.x, shovel.p.y)

	return 0, nil
}

func ExB(lines []string) (int, error) {
	points, _, err := buildGrid(lines, "X")

	if err != nil {
		return -1, err
	}

	x, ok := points["X"]
	if !ok {
		return 0, fmt.Errorf("X does not mark the stop.. oops")
	}

	fmt.Printf("coords for X is : %d,%d\n", x.p.x, x.p.y)

	return 0, nil
}

func buildGrid(lines []string, target string) (map[string]*node, map[string]*refPoint, error) {
	holdings := make(map[string]*refPoint)
	known := make(map[string]value)

	queue := parseRelations(lines)
	seen := make(map[string]bool)

	for len(queue) > 0 {
		if _, ok := known[target]; ok {
			break
		}

		// always take the relation with the fewest unknowns
		best := 0
		for i, q := range queue {
			if len(q.terms) < len(queue[best].terms) {
				best = i
			}
		}
		r := reduce(queue[best], known)
		queue = append(queue[:best], queue[best+1:]...)

		if len(r.terms) == 0 {
			continue
		}

		// one unknown left, we know that point now. put every stored relation back in the queue and start over with the new fact
		if len(r.terms) == 1 {
			id := ids(r.terms)[0]
			known[id] = value{x: new(big.Rat).Neg(r.cx), y: new(big.Rat).Neg(r.cy)}

			again := make(map[string]bool)
			for _, h := range holdings {
				h.refs.Each(func(lr linkRef) {
					if !again[lr.key()] {
						again[lr.key()] = true
						queue = append(queue, lr)
					}
				})
			}
			holdings = make(map[string]*refPoint)
			seen = make(map[string]bool)
			continue
		}

		if len(r.terms) > maxTerms || seen[r.key()] {
			continue
		}
		seen[r.key()] = true

		// expand: for every stored relation that shares an unknown with this one, make a new relation without that unknown
		for u := range r.terms {
			h, ok := holdings[u]
			if !ok {
				continue
			}
			h.refs.Each(func(s linkRef) {
				n := eliminate(u, r, s)
				if len(n.terms) <= maxTerms && !seen[n.key()] {
					queue = append(queue, n)
				}
			})
		}

		for u := range r.terms {
			addHolding(holdings, u, r)
		}
	}

	points := make(map[string]*node)
	for id, v := range known {
		if v.x.IsInt() && v.y.IsInt() {
			points[id] = &node{id: id, p: point{x: int(v.x.Num().Int64()), y: int(v.y.Num().Int64())}}
		}
	}

	return points, holdings, nil
}

func addHolding(holdings map[string]*refPoint, id string, lr linkRef) {
	if r, ok := holdings[id]; ok {
		r.refs.Push(lr)
	} else {
		holdings[id] = &refPoint{
			id:   id,
			refs: utils.NewLinkedList(lr),
		}
	}
}

func parseRelations(lines []string) []linkRef {
	var out []linkRef

	for _, l := range lines {
		direct := pointRegx.FindStringSubmatch(l)
		relative := relativeRegx.FindStringSubmatch(l)
		between := betweenRegx.FindStringSubmatch(l)

		r := newRef()

		if len(direct) != 0 {
			// A - c = 0
			r.add(direct[1], 1)
			r.cx.Neg(rat(direct[2]))
			r.cy.Neg(rat(direct[3]))
		} else if len(relative) != 0 {
			// T - F - d = 0
			r.add(relative[1], 1)
			r.add(relative[4], -1)
			r.cx.Neg(rat(relative[2]))
			r.cy.Neg(rat(relative[3]))
		} else if len(between) != 0 {
			// L + R - 2M = 0
			r.add(between[2], 1)
			r.add(between[3], 1)
			r.add(between[1], -2)
		} else {
			continue
		}

		out = append(out, r)
	}

	return out
}

func rat(s string) *big.Rat {
	n, _ := strconv.Atoi(s)
	return big.NewRat(int64(n), 1)
}

func newRef() linkRef {
	return linkRef{terms: make(map[string]*big.Rat), cx: new(big.Rat), cy: new(big.Rat)}
}

func (r linkRef) add(id string, k int64) {
	r.addRat(id, big.NewRat(k, 1))
}

func (r linkRef) addRat(id string, k *big.Rat) {
	cur, ok := r.terms[id]
	if !ok {
		cur = new(big.Rat)
	}
	cur = new(big.Rat).Add(cur, k)

	if cur.Sign() == 0 {
		delete(r.terms, id)
		return
	}
	r.terms[id] = cur
}

func (r linkRef) clone() linkRef {
	c := newRef()
	c.cx.Set(r.cx)
	c.cy.Set(r.cy)
	for id, t := range r.terms {
		c.terms[id] = new(big.Rat).Set(t)
	}
	return c
}

func ids(terms map[string]*big.Rat) []string {
	out := make([]string, 0, len(terms))
	for id := range terms {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// scale so the first unknown has weight 1, so the same relation always looks the same
func (r linkRef) normalize() {
	if len(r.terms) == 0 {
		return
	}
	k := new(big.Rat).Inv(r.terms[ids(r.terms)[0]])
	r.cx.Mul(r.cx, k)
	r.cy.Mul(r.cy, k)
	for id, t := range r.terms {
		r.terms[id] = new(big.Rat).Mul(t, k)
	}
}

func (r linkRef) key() string {
	var sb strings.Builder
	for _, id := range ids(r.terms) {
		sb.WriteString(id);sb.WriteString("*");sb.WriteString(r.terms[id].RatString());sb.WriteString(";")
	}
	sb.WriteString(r.cx.RatString());sb.WriteString(",");sb.WriteString(r.cy.RatString())
	return sb.String()
}

// replace every point we already know
func reduce(r linkRef, known map[string]value) linkRef {
	g := r.clone()
	for id, t := range r.terms {
		if v, ok := known[id]; ok {
			delete(g.terms, id)
			g.cx.Add(g.cx, new(big.Rat).Mul(v.x, t))
			g.cy.Add(g.cy, new(big.Rat).Mul(v.y, t))
		}
	}
	g.normalize()
	return g
}

// r and s both mention u. combine them so u is gone
func eliminate(u string, r, s linkRef) linkRef {
	k := new(big.Rat).Quo(s.terms[u], r.terms[u])
	neg := new(big.Rat).Neg(k)

	g := s.clone()
	g.cx.Add(g.cx, new(big.Rat).Mul(r.cx, neg))
	g.cy.Add(g.cy, new(big.Rat).Mul(r.cy, neg))
	for id, t := range r.terms {
		g.addRat(id, new(big.Rat).Mul(t, neg))
	}
	delete(g.terms, u)
	g.normalize()
	return g
}
