package main

import (
	"fmt"
	"gameoflife/internal/file"
	"gameoflife/pkg/game"
	"math"
	"os"
	"strconv"
)

func main() {
	inputFile := os.Args[1]
	iterations := math.MaxInt
	if len(os.Args) == 2 {
		outputFilePath := "../output.txt"
		os.Remove(outputFilePath)
		fmt.Println("Infinite Loop.")
	} else {
		iterations, _ = strconv.Atoi(os.Args[2])
	}

	inputCells, err := file.ParseInputFile(inputFile)
	if err != nil {
		fmt.Println("Error reading input file:", err)
		return
	}

	game := game.NewGame(inputCells, iterations)

	game.RunGame()

	file.WriteOutputFile(game)
}
