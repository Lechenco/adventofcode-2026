package main

import (
	"flag"
	"fmt"
	"math/bits"
	"os"
	"slices"
	"strings"
	"time"
)

const (
	BLOCK       = shape('#')
	DAMAGED     = shape('.')
	VERTICAL    = shape('|')
	HORIZONTAL  = shape('-')
	BELOW_RIGHT = shape('F')
	BELOW_LEFT  = shape('7')
	ABOVE_RIGHT = shape('L')
	ABOVE_LEFT  = shape('J')
	UP          = 0b1000
	RIGHT       = 0b0100
	DOWN        = 0b0010
	LEFT        = 0b0001
)

func main() {
	inputFile := flag.String("i", "./example.txt", "Path to input file")
	closeCircuit := flag.Bool("cc", false, "Should connect all board in a single circuit")
	flag.Parse()

	data := readFile(*inputFile)
	board := readBoard(data)

	start := time.Now()

	fix(&board)

	if *closeCircuit {
		board = completeBoard(board)
	}

	cost := calcCost(board)

	elapsed := time.Since(start)
	fmt.Println(board)
	fmt.Println("Cost in ms:", cost)
	fmt.Println("Execution time:", elapsed)
}

type shape rune

type availableDirections uint

func (d availableDirections) String() string {
	s := strings.Builder{}
	if d&UP > 0 {
		s.WriteString("^ ")
	}
	if d&DOWN > 0 {
		s.WriteString("v ")
	}
	if d&LEFT > 0 {
		s.WriteString("< ")
	}
	if d&RIGHT > 0 {
		s.WriteString("> ")
	}

	return s.String()
}

type boardCell struct {
	x, y int
	shape
	directions availableDirections
}

func (bc boardCell) String() string {
	return fmt.Sprintf("{[%d %d] '%c'}", bc.x, bc.y, bc.shape)
}

type boardGrid [][]boardCell

func (board boardGrid) String() string {
	s := strings.Builder{}

	for _, row := range board {
		for _, cell := range row {
			s.WriteRune(rune(cell.shape))
		}
		s.WriteString("\n")
	}

	return s.String()
}

func completeBoard(board boardGrid) boardGrid {
	current := getStartingPoint(board)
	fmt.Println("Starting at", current)

	visited := make([][]bool, len(board))
	for i, v := range board {
		visited[i] = make([]bool, len(v))
	}
	visited[current.x][current.y] = true

	path := []boardCell{current}

	newPath := completePath(board, path)

	for _, c := range newPath {
		board[c.y][c.x] = c
	}

	return board
}

func completePath(board boardGrid, path []boardCell) []boardCell {
	fmt.Println("Current at", len(path), path[len(path)-1])
	if len(path) >= 60 {
		return path
	}
	current := path[len(path)-1]
	possibleCells := availableCells(board, current)

	possibleNext := findNexts(possibleCells, path, board, current)
	fmt.Println("Nexts:", current.directions, possibleCells, possibleNext)

	for _, next := range possibleNext {
		aux := board[next.y][next.x]
		board[next.y][next.x] = next

		if np := completePath(board, append(path, next)); np != nil {
			return np
		} else {
			board[next.y][next.x] = aux
		}
	}

	pLast := path[len(path)-1]

	if pLast.x == path[0].x && pLast.y == path[0].y {
		fmt.Println("Loop Founded!")

		numberOfBlocks := 0
		numberOfCells := 0
		for i := range board {
			for j := range board[i] {
				if board[i][j].shape == BLOCK {
					numberOfBlocks++
				}
				numberOfCells++
			}
		}

		if len(path) < numberOfCells-numberOfBlocks {
			fmt.Println("Path to short, try again")
			return nil
		}

		return path
	}

	fmt.Println("Returning to", path[len(path)-1])
	return nil
}

func findNexts(possibleCells []boardCell, path []boardCell, board boardGrid, current boardCell) []boardCell {
	possibleNext := []boardCell{}
	for _, cell := range possibleCells {
		if slices.ContainsFunc(path,
			func(pc boardCell) bool {
				return cell.x == pc.x && cell.y == pc.y
			}) || cell.shape == BLOCK {
			continue
		}

		if cell.shape != DAMAGED {
			possibleNext = append(possibleNext, cell)
			continue
		}

		neighboors := neighboorhood(board, cell.y, cell.x)
		cellDirections := getDirections(cell, neighboors)
		if bits.OnesCount(uint(cellDirections)) == 2 {
			cell_ := boardCell{
				shape:      chooseShape(cellDirections),
				directions: cellDirections,
				x:          cell.x,
				y:          cell.y,
			}

			possibleNext = append(possibleNext, cell_)
		}
		cellDirections |= getDamagedDirections(cell, neighboors)
		switch bits.OnesCount(uint(cellDirections)) {
		case 0, 1:
			continue
		case 2:
			cell_ := boardCell{
				shape:      chooseShape(cellDirections),
				directions: cellDirections,
				x:          cell.x,
				y:          cell.y,
			}
			possibleNext = append(possibleNext, cell_)
		case 3, 4:
			possibleShapeDirections := getPossibleShapeDirections(current, cell, cellDirections)

			for _, s := range possibleShapeDirections {
				cell_ := boardCell{
					shape:      chooseShape(s),
					directions: s,
					x:          cell.x,
					y:          cell.y,
				}
				possibleNext = append(possibleNext, cell_)
			}
		}
	}
	return possibleNext
}

func getPossibleShapeDirections(pivot, cell boardCell, cellDirections availableDirections) []availableDirections {
	possibleShapes := []availableDirections{}
	pivotDirection := availableDirections(0)

	if pivot.x > cell.x {
		pivotDirection = RIGHT
	}
	if pivot.x < cell.x {
		pivotDirection = LEFT
	}
	if pivot.y > cell.y {
		pivotDirection = DOWN
	}
	if pivot.y < cell.y {
		pivotDirection = UP
	}

	cellDirections &= ^pivotDirection
	if (cellDirections & UP) > 0 {
		possibleShapes = append(possibleShapes, (pivotDirection | UP))
	}
	if (cellDirections & DOWN) > 0 {
		possibleShapes = append(possibleShapes, (pivotDirection | DOWN))
	}
	if (cellDirections & LEFT) > 0 {
		possibleShapes = append(possibleShapes, (pivotDirection | LEFT))
	}
	if (cellDirections & RIGHT) > 0 {
		possibleShapes = append(possibleShapes, (pivotDirection | RIGHT))
	}
	return possibleShapes
}

func availableCells(board boardGrid, current boardCell) []boardCell {
	i, j := current.y, current.x
	neighboors := []boardCell{}
	if i > 0 && (UP&current.directions) > 0 {
		neighboors = append(neighboors, board[i-1][j])
	}
	if i < len(board)-1 && (DOWN&current.directions) > 0 {
		neighboors = append(neighboors, board[i+1][j])
	}
	if j > 0 && (LEFT&current.directions) > 0 {
		neighboors = append(neighboors, board[i][j-1])
	}
	if j < len(board[0])-1 && (RIGHT&current.directions) > 0 {
		neighboors = append(neighboors, board[i][j+1])
	}
	return neighboors
}

func getStartingPoint(board boardGrid) boardCell {
	for _, v := range board {
		for _, cell := range v {
			if cell.shape != DAMAGED && cell.shape != BLOCK {
				return cell
			}
		}
	}
	return boardCell{}
}

func calcCost(board boardGrid) int {
	costBase := map[shape]int{
		VERTICAL:    2,
		HORIZONTAL:  3,
		BELOW_RIGHT: 5,
		BELOW_LEFT:  7,
		ABOVE_RIGHT: 11,
		ABOVE_LEFT:  13,
		DAMAGED:     0,
		BLOCK:       0,
	}
	cost := 0

	for _, row := range board {
		for _, c := range row {
			factor := 1 + c.x*1000 + c.y
			cost += costBase[c.shape] * factor
		}
	}

	return cost
}

func fix(board *boardGrid) []boardCell {
	fixed := []boardCell{}

	for {
		aux := []boardCell{}
		for i, row := range *board {
			for j, cell := range row {
				if cell.shape != DAMAGED {
					continue
				}

				neighboors := neighboorhood(*board, i, j)
				directions := getDirections(cell, neighboors)

				if bits.OnesCount(uint(directions)) == 2 {
					cell.shape = chooseShape(directions)

					aux = append(aux, cell)
					cell.directions = directions
					(*board)[i][j] = cell
					continue
				}

				directions |= getDamagedDirections(cell, neighboors)
				if bits.OnesCount(uint(directions)) == 2 {
					cell.shape = chooseShape(directions)
					aux = append(aux, cell)
					cell.directions = directions
					(*board)[i][j] = cell
					continue
				}
			}
		}
		if len(aux) == 0 {
			break
		}
		fixed = append(fixed, aux...)
	}
	return fixed
}

func chooseShape(directions availableDirections) shape {
	if directions == (UP | DOWN) {
		return VERTICAL
	}
	if directions == (UP | RIGHT) {
		return ABOVE_RIGHT
	}
	if directions == (UP | LEFT) {
		return ABOVE_LEFT
	}
	if directions == (DOWN | RIGHT) {
		return BELOW_RIGHT
	}
	if directions == (DOWN | LEFT) {
		return BELOW_LEFT
	}
	if directions == (RIGHT | LEFT) {
		return HORIZONTAL
	}
	return DAMAGED
}

func getDamagedDirections(cell boardCell, neighboors []boardCell) availableDirections {
	d := availableDirections(0)
	for _, n := range neighboors {
		if n.shape != DAMAGED {
			continue
		}

		if n.y < cell.y {
			d |= UP
		}
		if n.y > cell.y {
			d |= DOWN
		}
		if n.x > cell.x {
			d |= RIGHT
		}
		if n.x < cell.x {
			d |= LEFT
		}
	}
	return d
}

func getDirections(cell boardCell, neighboors []boardCell) availableDirections {
	d := availableDirections(0)
	for _, n := range neighboors {
		if n.shape == BLOCK {
			continue
		}

		if n.y < cell.y {
			switch n.shape {
			case VERTICAL, BELOW_LEFT, BELOW_RIGHT:
				d |= UP
			}
		}
		if n.y > cell.y {
			switch n.shape {
			case VERTICAL, ABOVE_LEFT, ABOVE_RIGHT:
				d |= DOWN
			}
		}
		if n.x > cell.x {
			switch n.shape {
			case HORIZONTAL, ABOVE_LEFT, BELOW_LEFT:
				d |= RIGHT
			}
		}
		if n.x < cell.x {
			switch n.shape {
			case HORIZONTAL, ABOVE_RIGHT, BELOW_RIGHT:
				d |= LEFT
			}
		}
	}
	return d
}

func getDirectionsFromShape(s shape) availableDirections {
	res := availableDirections(0)

	switch s {
	case DAMAGED:
		res = UP | DOWN | LEFT | RIGHT
	case HORIZONTAL:
		res = UP | DOWN
	case VERTICAL:
		res = LEFT | RIGHT
	case ABOVE_LEFT:
		res = UP | LEFT
	case ABOVE_RIGHT:
		res = UP | RIGHT
	case BELOW_LEFT:
		res = DOWN | LEFT
	case BELOW_RIGHT:
		res = DOWN | RIGHT
	}

	return res
}

func neighboorhood(board boardGrid, i, j int) []boardCell {
	neighboors := []boardCell{}

	if i > 0 {
		neighboors = append(neighboors, board[i-1][j])
	}
	if i < len(board)-1 {
		neighboors = append(neighboors, board[i+1][j])
	}
	if j > 0 {
		neighboors = append(neighboors, board[i][j-1])
	}
	if j < len(board[0])-1 {
		neighboors = append(neighboors, board[i][j+1])
	}

	return neighboors
}

func readBoard(data string) boardGrid {
	lines := strings.Split(data, "\n")

	board := make(boardGrid, len(lines))

	for i, v := range lines {
		row := make([]boardCell, len(v))
		for j, r := range v {
			c := boardCell{
				x:          j,
				y:          i,
				shape:      shape(r),
				directions: getDirectionsFromShape(shape(r)),
			}
			row[j] = c
		}
		board[i] = row
	}
	return board
}

func readFile(s string) string {
	file, err := os.ReadFile(s)
	if err != nil {
		panic(err)
	}
	return strings.Trim(string(file), "\n")
}
