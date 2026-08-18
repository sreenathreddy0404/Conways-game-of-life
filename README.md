# Conway's Game of Life in Go

The Game of Life is played on an infinite square grid, with each cell being in one of two states: live or dead. At each generation, cell states die/become alive based on the 4 rules described in wikipedia: [Game Of Life Wiki](https://en.wikipedia.org/wiki/Conway%27s_Game_of_Life)
For more details about the game, please refer wiki: [Game Of Life Wiki](https://en.wikipedia.org/wiki/Conway%27s_Game_of_Life)

* Current project accept input file (format for input file is given here: [Input File Format](https://conwaylife.com/wiki/Plaintext)) and result is generated in `output.txt` file.

### Pre-requisities
Go 1.26.5 or later

### How to test
> Note: Run the below commands from the root of this repo only. Running from sub-directories won't produce any test results.
* Run:
```go
go test ./...
```
* To see the test coverage, run
```go
go test ./... -coverprofile=cover.out
```
* The above command generate `cover.out` file. Then run
```go
go tool cover -html=cover.out
```

### How to Run
1. Go to `scripts/` folder.
```bash
cd scripts
```
2. Then run
```bash
./build_and_run.sh <Input-file-path> <number-of-iterations>
```
* For example: 
```bash 
./build_and_run.sh ../examples/glider.txt 7
```
* Please note that `output.txt` is generated in the root directory.

### Project Structure
```bash
├── README.md
├── cmd
│   └── main
│       ├── main.go
│       └── main_test.go
├── examples
│   └── glider.txt
├── go.mod
├── internal
│   └── file
│       ├── file.go
│       └── file_test.go
├── pkg
│   ├── board
│   │   ├── board.go
│   │   └── board_test.go
│   └── game
│       ├── game.go
│       └── game_test.go
└── scripts
    └── build_and_run.sh
```

### Implementation Details
0. Start file of the project is: `cmd/main/main.go` file.
1. The `main.go` file Read the Input File
    - `cmd/main/main.go` file accepts two command-line arguments:
    ```text
    <input-file-path> <iterations>
    ```
2. Parses the input file to convert into a two-dimensional `Cell` struct, definition is available in `pkg/board/board.go` using `ParseFile()` method in `internal/file/file.go` file.

3. Create the Game:
    - A `Game` object is created using the `[]Cell` array obtained from above step and number of iterations.
    - Store only live cells in `AliveCells` set, which definition is avaiable in `pkg/board/board.go` that stores `Cell` struct data.
    - `Set` struct is created to store only keys to save memory using `map` structure.

4. Run the game:
    - It runs for iterations defined above and calls `RunGame()` function.

5. Run the Simulation:
   - Each iteration represents one generation of Conway's Game of Life.
   - A `NeighborCount` map is created to store number of neighbor aliveCells.
   - for each `AliveCell`, game gets its eight neighbouring cells using the `GetNeighbors()` method.
   - Neighbour count for each neighbor in map is incremented.
   - A new `nextGeneration` set is defined to store temporary next generation result.
   - For each cell with a neighbour count:
        - An alive cell survives if it has exactly 2 or 3 alive neighbours.
        - A dead cell becomes alive if it has exactly 3 alive neighbours.
   - Assign `nextGeneration` set to the current `AliveCells` set.

6. Generate the Output:
    - After simulation, `WriteOutputFile()` is called with the `game` object.
    - The output method:
        1. Iterates all live cells in `game.AliveCells.Cells` and finds *Minimum, Maximum rows and cols* containing live cell.
        2. Then total number of rows and columns present to form a square.
        3. Creates `output.txt` in the root folder and initalized a file writer.
        4. Now create two rows of `.` padding with row length is `totalCols + 4`.
        5. For each row of the live-cells, it adds two `.` characters on the start and two `.` characters on end.
        6. Checks each cell position with `game.AliveCells` set. If cell is alive, it writes `O`, otherwise, it writes `.`.
        7. Writes the two bottom padding rows.
        8. Flushes the buffered writer to ensure all output is written to `output.txt`.
