package file

import (
	"bufio"
	"fmt"
	"gameoflife/pkg/board"
	"gameoflife/pkg/game"
	"os"
)

func ParseInputFile(fileName string) ([]board.Cell, error) {
	c := []board.Cell{}
	file, err := os.Open(fileName)
	if err != nil {
		return nil, err
	}
	scanner := bufio.NewScanner(file)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	row := 0
	for _, line := range lines {
		if line[0] == '!' {
			continue
		}
		col := 0
		for _, char := range line {
			if char == 'O' {
				c = append(c, board.Cell{Row: row, Col: col})
			}
			col++
		}
		row++
	}

	return c, nil
}

func WriteOutputFile(game game.Game) {
	outputFilePath := "../output.txt"
	file, _ := os.Create(outputFilePath)
	writer := bufio.NewWriter(file)

	for _, line := range board.GetBoardOutput(game.AliveCells) {
		fmt.Fprintln(writer, line)
	}

	writer.Flush()
}
