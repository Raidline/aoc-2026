package day9

import "errors"

func ExA(lines []string) (int, error) {
	// # - obstraction -> nothing can pass here
	// . - damaged trace -> something here but we do not know which shape it needs to be
	// | - vertical trace -> connects the tiles above and below it
	// - horizontal trace -> connects the titles left and right

	// F - connects the tile below and tile to the right
	// 7 - connects the tile below and tile to the left
	// L - connects the tile above and tile to the right
	// J - connects the tile above the tile to the left

	//Every tile on this side of the mainboard is supposed to be either an obstruction or a trace
	// traces always seem to connect in exactly two directions. (There are no T-shaped junctions, for example.)

	//| takes 2 microseconds to print.
	// - takes 3 microseconds to print.
	// F takes 5 microseconds to print.
	// 7 takes 7 microseconds to print.
	// L takes 11 microseconds to print.
	// J takes 13 microseconds to print.

	// find the actual print time of a tile, you need to multiply the base print time by the tile's position factor.
	//The position factor starts at 1; it goes up by 1 for each tile between this tile and the top edge of the board, and it goes up by 1000 for each tile between this tile and the left edge of the board.

	// print time of a tile in the top-left corner would be multiplied by a position factor of 1 (1 + 0 + 0)
	//the print time of a tile in the bottom-right corner of a board which is 26 tiles tall and 3 tiles wide would be multiplied by a position factor of 2026 (1 + 25 + 2000).
	// (If that bottom-right tile were a J shape, it would take a total of 26338 microseconds (13 * 2026) to print that one trace.

	// result = adding up the print time of all of the traces you know about so far. (Don't add any time for obstructions or for damaged traces that you can't deduce the shape of.)

	/**
	...#..
	......
	F...F.
	L..7..
	......
	...#..

	<-------->
	top left corner must be an F shape, since there is no trace above it or to its left:

	F..#..
	......
	F...F.
	L..7..
	......
	...#..

	<---------->

	damaged trace just left of the topmost obstruction must be a 7 shape

	F.7#..
	......
	F...F.
	L..7..
	......
	...#..

	<----------->

	enough information to deduce the shape of the trace between those two: it must be a - shape, since there are already two adjacent traces connecting to it:

	F-7#..
	......
	F...F.
	L..7..
	......
	...#..

	<-------------->

	In this example, you would end up with this:

	F-7#F7
	L.....
	F..JF.
	L..7..
	F.....
	L-J#LJ


		**/

	grid := make([][]byte, len(lines))
	for i, l := range lines {
		grid[i] = []byte(l)
	}

	for changed := true; changed; {
		changed = false
		for r := range grid {
			for c := range grid[r] {
				if grid[r][c] != '.' {
					continue
				}
				if shape, ok := uniqueShape(grid, r, c); ok {
					grid[r][c] = shape
					changed = true
				}
			}
		}
	}

	total := 0
	for r := range grid {
		for c := range grid[r] {
			if t, ok := printTime[grid[r][c]]; ok {
				total += t * (1 + r + 1000*c)
			}
		}
	}
	return total, nil
}

func ExB(lines []string) (int, error) {
	s, ok := newSolver(lines)
	if !ok || !s.search() {
		return 0, errors.New("no single closed loop possible")
	}
	return cost(s.grid(lines)), nil
}

func cost(grid [][]byte) int {
	total := 0
	for r := range grid {
		for c := range grid[r] {
			if t, ok := printTime[grid[r][c]]; ok {
				total += t * (1 + r + 1000*c)
			}
		}
	}
	return total
}

const (
	unknown   = 0
	connected = 1
	blocked   = 2
	wall      = 3
)

const (
	changeEdge = iota
	changeOther
	changeCount
)

type change struct {
	kind, idx, old int
}

type solver struct {
	rows, cols int
	cells      int
	edges      int
	edge       []int
	other      []int
	trail      []change
	queue      []int
}

func newSolver(lines []string) (*solver, bool) {
	rows, cols := len(lines), len(lines[0])
	s := &solver{
		rows:  rows,
		cols:  cols,
		edge:  make([]int, rows*cols*4),
		other: make([]int, rows*cols),
	}
	isWall := func(r, c int) bool {
		return r < 0 || r >= rows || c < 0 || c >= cols || lines[r][c] == '#'
	}
	for r := range rows {
		for c := range cols {
			cell := r*cols + c
			s.other[cell] = cell
			if lines[r][c] == '#' {
				for d := range 4 {
					s.edge[cell*4+d] = wall
				}
				continue
			}
			s.cells++
			for d := range 4 {
				if isWall(r+dr[d], c+dc[d]) {
					s.edge[cell*4+d] = blocked
				}
			}
		}
	}
	for r := range rows {
		for c := range cols {
			shape, known := shapes[lines[r][c]]
			if !known {
				continue
			}
			for d := range 4 {
				state := blocked
				if shape[d] {
					state = connected
				}
				if !s.set(r*cols+c, d, state) {
					return nil, false
				}
			}
		}
	}
	for cell := range rows * cols {
		s.queue = append(s.queue, cell)
	}
	return s, s.propagate()
}

func (s *solver) neighbor(cell, d int) int {
	return (cell/s.cols+dr[d])*s.cols + cell%s.cols + dc[d]
}

func (s *solver) write(idx, value int) {
	s.trail = append(s.trail, change{changeEdge, idx, s.edge[idx]})
	s.edge[idx] = value
}

func (s *solver) writeOther(idx, value int) {
	s.trail = append(s.trail, change{changeOther, idx, s.other[idx]})
	s.other[idx] = value
}

func (s *solver) undo(mark int) {
	for len(s.trail) > mark {
		last := s.trail[len(s.trail)-1]
		s.trail = s.trail[:len(s.trail)-1]
		switch last.kind {
		case changeEdge:
			s.edge[last.idx] = last.old
		case changeOther:
			s.other[last.idx] = last.old
		case changeCount:
			s.edges = last.old
		}
	}
	s.queue = s.queue[:0]
}

func (s *solver) counts(cell int) (conn, open int) {
	for d := range 4 {
		switch s.edge[cell*4+d] {
		case connected:
			conn++
		case unknown:
			open++
		}
	}
	return conn, open
}

func (s *solver) set(cell, d, state int) bool {
	cur := s.edge[cell*4+d]
	if cur == state {
		return true
	}
	if cur != unknown {
		return false
	}
	n := s.neighbor(cell, d)
	if state == connected && !s.join(cell, n) {
		return false
	}
	s.write(cell*4+d, state)
	s.write(n*4+(d^1), state)
	s.queue = append(s.queue, cell, n)
	return true
}

func (s *solver) join(u, v int) bool {
	if conn, _ := s.counts(u); conn >= 2 {
		return false
	}
	if conn, _ := s.counts(v); conn >= 2 {
		return false
	}
	s.trail = append(s.trail, change{changeCount, 0, s.edges})
	s.edges++
	a, b := s.other[u], s.other[v]
	if a == v {
		return s.edges == s.cells
	}
	s.writeOther(a, b)
	s.writeOther(b, a)
	return true
}

func (s *solver) propagate() bool {
	for len(s.queue) > 0 {
		cell := s.queue[len(s.queue)-1]
		s.queue = s.queue[:len(s.queue)-1]
		if s.edge[cell*4] == wall {
			continue
		}
		conn, open := s.counts(cell)
		if conn > 2 || conn+open < 2 {
			return false
		}
		if open == 0 {
			continue
		}
		var state int
		switch {
		case conn == 2:
			state = blocked
		case conn+open == 2:
			state = connected
		default:
			continue
		}
		for d := range 4 {
			if s.edge[cell*4+d] == unknown && !s.set(cell, d, state) {
				return false
			}
		}
	}
	return true
}

func (s *solver) pick() (cell, d int) {
	best, bestOpen := -1, 5
	for c := range s.rows * s.cols {
		conn, open := s.counts(c)
		if open == 0 || conn == 2 {
			continue
		}
		if conn == 1 {
			best = c
			break
		}
		if open < bestOpen {
			best, bestOpen = c, open
		}
	}
	for d := range 4 {
		if s.edge[best*4+d] == unknown {
			return best, d
		}
	}
	return best, 0
}

func (s *solver) search() bool {
	if s.edges == s.cells {
		return true
	}
	mark := len(s.trail)
	cell, d := s.pick()
	for _, state := range []int{connected, blocked} {
		if s.set(cell, d, state) && s.propagate() && s.search() {
			return true
		}
		s.undo(mark)
	}
	return false
}

func (s *solver) grid(lines []string) [][]byte {
	grid := make([][]byte, s.rows)
	for r := range grid {
		grid[r] = []byte(lines[r])
		for c := range grid[r] {
			if grid[r][c] == '#' {
				continue
			}
			var conn [4]bool
			for d := range 4 {
				conn[d] = s.edge[(r*s.cols+c)*4+d] == connected
			}
			for shape, dirs := range shapes {
				if dirs == conn {
					grid[r][c] = shape
				}
			}
		}
	}
	return grid
}

var (
	dr = [4]int{-1, 1, 0, 0}
	dc = [4]int{0, 0, -1, 1}
)

var shapes = map[byte][4]bool{
	'|': {true, true, false, false},
	'-': {false, false, true, true},
	'F': {false, true, false, true},
	'7': {false, true, true, false},
	'L': {true, false, false, true},
	'J': {true, false, true, false},
}

var printTime = map[byte]int{'|': 2, '-': 3, 'F': 5, '7': 7, 'L': 11, 'J': 13}

func uniqueShape(grid [][]byte, r, c int) (byte, bool) {
	options := candidates(grid, r, c)
	if len(options) != 1 {
		return 0, false
	}
	return options[0], true
}

func candidates(grid [][]byte, r, c int) []byte {
	var out []byte
	for _, s := range []byte("|-F7LJ") {
		if fits(grid, r, c, s) {
			out = append(out, s)
		}
	}
	return out
}

func fits(grid [][]byte, r, c int, s byte) bool {
	for d := range 4 {
		connects := shapes[s][d]
		nr, nc := r+dr[d], c+dc[d]
		if nr < 0 || nr >= len(grid) || nc < 0 || nc >= len(grid[nr]) || grid[nr][nc] == '#' {
			if connects {
				return false
			}
			continue
		}
		if n, known := shapes[grid[nr][nc]]; known && n[d^1] != connects {
			return false
		}
	}
	return true
}
