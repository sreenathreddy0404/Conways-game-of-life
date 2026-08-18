package board

import (
	"math"
	"strings"
)

type Cell struct {
	Row int
	Col int
}

type Set struct {
	Cells map[Cell]struct{}
}

type neighborCount struct {
	Counts map[Cell]int
}

func NewSet() Set {
	return Set{Cells: make(map[Cell]struct{})}
}

func (s *Set) AddPoint(point Cell) {
	s.Cells[point] = struct{}{}
}

func (s *Set) IsExist(point Cell) bool {
	_, exists := s.Cells[point]
	return exists
}

func NewNeighborCount() neighborCount {
	return neighborCount{Counts: make(map[Cell]int)}
}

func (n *neighborCount) IncrementCount(point Cell) {
	n.Counts[point]++
}

func (n *neighborCount) GetCount(point Cell) int {
	return n.Counts[point]
}

func GetNeighbors(c Cell) []Cell {
	return []Cell{
		{Row: c.Row - 1, Col: c.Col - 1},
		{Row: c.Row - 1, Col: c.Col},
		{Row: c.Row - 1, Col: c.Col + 1},
		{Row: c.Row, Col: c.Col - 1},
		{Row: c.Row, Col: c.Col + 1},
		{Row: c.Row + 1, Col: c.Col - 1},
		{Row: c.Row + 1, Col: c.Col},
		{Row: c.Row + 1, Col: c.Col + 1},
	}
}

func GetBoardOutput(s Set) []string {
	if len(s.Cells) == 0 {
		return []string{
			"....",
			"....",
			"....",
			"....",
		}
	}

	minRow := math.MaxInt
	maxRow := math.MinInt
	minCol := math.MaxInt
	maxCol := math.MinInt

	for cell := range s.Cells {
		if cell.Row < minRow {
			minRow = cell.Row
		}
		if cell.Row > maxRow {
			maxRow = cell.Row
		}
		if cell.Col < minCol {
			minCol = cell.Col
		}
		if cell.Col > maxCol {
			maxCol = cell.Col
		}
	}

	totalRows := maxRow - minRow + 1
	totalCols := maxCol - minCol + 1

	horizontalPadding := 2
	verticalPadding := 2

	paddingLine := strings.Repeat(".", totalCols+horizontalPadding*2)

	var output []string

	for i := 0; i < verticalPadding; i++ {
		output = append(output, paddingLine)
	}

	for row := 0; row < totalRows; row++ {
		line := strings.Repeat(".", horizontalPadding)

		for col := 0; col < totalCols; col++ {
			cell := Cell{
				Row: row + minRow,
				Col: col + minCol,
			}

			if s.IsExist(cell) {
				line += "O"
			} else {
				line += "."
			}
		}

		line += strings.Repeat(".", horizontalPadding)
		output = append(output, line)
	}

	for i := 0; i < verticalPadding; i++ {
		output = append(output, paddingLine)
	}

	return output
}
