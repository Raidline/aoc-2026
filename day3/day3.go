package day3

const ground = '.'
const tree = '#'

func ExA(lines []string) (int, error) {

	maxCols := len(lines[0])
	maxLines := len(lines)

	count := 0
	for l := range maxLines - 1 {
		for c := range maxCols - 1 {
			item := rune(lines[l][c])

			if item == tree {
				i := 1
				for i <= maxCols {
					if search(lines, i, l, c, maxLines, maxCols) {
						count = count + 1
					}
					i = i + 1
				}
			}
		}
	}

	return count, nil
}

type treePt struct {
	x int
	y int
}

func ExB(lines []string) (int, error) {
	maxCols := len(lines[0])
	maxLines := len(lines)

	var pts []treePt

	for l := range maxLines {
		for c := range maxCols {
			if lines[l][c] == tree {
				pts = append(pts, treePt{x: c, y: l})
			}
		}
	}

	isTree := func(x, y int) bool {
		return x >= 0 && x < maxCols && y >= 0 && y < maxLines && lines[y][x] == tree
	}

	count := 0
	for _, p := range pts {
		for _, q := range pts {
			a, b := q.x-p.x, q.y-p.y
			if a <= 0 || b < 0 {
				continue
			}
			if isTree(q.x-b, q.y+a) && isTree(p.x-b, p.y+a) {
				count++
			}
		}
	}

	return count, nil
}

func search(grid []string, spacing, line, col, maxLines, maxCols int) bool {

	var r, rr, rl rune
	if col+spacing < maxCols {
		r = rune(grid[line][col+spacing])
	}
	if line+spacing < maxLines && col+spacing < maxCols {
		rr = rune(grid[line+spacing][col+spacing])
	}
	if line+spacing < maxLines {
		rl = rune(grid[line+spacing][col])
	}

	return r == tree && rr == tree && rl == tree
}
