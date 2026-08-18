package file

import (
	"bufio"
	"gameoflife/pkg/board"
	"gameoflife/pkg/game"
	"os"
	"testing"
)

func TestParseInputFile(t *testing.T) {
	expectedCells := []board.Cell{
		{Row: 2, Col: 3},
		{Row: 3, Col: 4},
		{Row: 4, Col: 2},
		{Row: 4, Col: 3},
		{Row: 4, Col: 4},
	}

	resultCells, _ := ParseInputFile("../../examples/glider.txt")

	if len(resultCells) != len(expectedCells) {
		t.Errorf(
			"expected %d cells, got %d",
			len(expectedCells),
			len(resultCells),
		)
	}

	for _, expectedCell := range expectedCells {
		found := false

		for _, resultCell := range resultCells {
			if resultCell == expectedCell {
				found = true
				break
			}
		}

		if !found {
			t.Errorf("expected cell: %v but not found", expectedCell)
		}
	}
}

func TestParseInputFile_WhenFileDoesNotExist(t *testing.T) {
	_, err := ParseInputFile("../../examples/non-exist.txt")

	if err == nil {
		t.Error("expected error, got nil")
	}
}

func TestWriteOutputFile(t *testing.T) {
	inputCells, _ := ParseInputFile("../../examples/glider.txt")

	game := game.NewGame(inputCells, 7)
	game.RunGame()
	WriteOutputFile(game)

	file, _ := os.Open("../output.txt")
	scanner := bufio.NewScanner(file)

	expectedLines := []string{
		".......",
		".......",
		"..O....",
		"...OO..",
		"..OO...",
		".......",
		".......",
	}

	index := 0
	for scanner.Scan() {
		if index >= len(expectedLines) {
			t.Errorf("unexpected extra line: %s", scanner.Text())
			break
		}

		if scanner.Text() != expectedLines[index] {
			t.Errorf(
				"expected %q, got %q",
				expectedLines[index],
				scanner.Text(),
			)
		}

		index++
	}

	if index != len(expectedLines) {
		t.Errorf(
			"expected %d lines, got %d",
			len(expectedLines),
			index,
		)
	}
}

func TestWriteOutputFileWithExpectedFiles(t *testing.T) {
	tests := map[string]struct {
		inputFile    string
		expectedFile string
		iterations   int
	}{
		"givenZeroAliveCells_WhenRun_ThenOutputOnlyPaddingPoints": {
			inputFile:    "../../examples/dead-cells.txt",
			expectedFile: "../../examples/expected-dead-cells.txt",
			iterations:   100,
		},
		"givenJumpingToad_WhenRun_ThenOutputExpectedJumpingToad": {
			inputFile:    "../../examples/jumping-toad.txt",
			expectedFile: "../../examples/expected-jumping-toad.txt",
			iterations:   777,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			inputCells, _ := ParseInputFile(tt.inputFile)

			game := game.NewGame(inputCells, tt.iterations)
			game.RunGame()

			WriteOutputFile(game)

			outputFile, _ := os.Open("../output.txt")
			expectedFile, _ := os.Open(tt.expectedFile)

			outputScanner := bufio.NewScanner(outputFile)
			expectedScanner := bufio.NewScanner(expectedFile)

			for outputScanner.Scan() && expectedScanner.Scan() {
				if outputScanner.Text() != expectedScanner.Text() {
					t.Errorf(
						"expected %q, got %q",
						expectedScanner.Text(),
						outputScanner.Text(),
					)
				}
			}

			if outputScanner.Scan() {
				t.Errorf("output.txt has extra lines")
			}
			if expectedScanner.Scan() {
				t.Errorf("%s has extra lines", tt.expectedFile)
			}
		})
	}
}
