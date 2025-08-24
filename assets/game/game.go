package game

import (
	"fmt"
	"main/assets/render"
	"main/assets/utils"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

const (
	MaxWidth  = 1000
	MaxHeight = 1000
)

// ReadField reads the grid size and layout from user input
func ReadField() (int, int, [][]byte, bool) {
	var height, width int

	for {
		utils.Printstr("Enter height and width (h, w >= 3): ")
		_, err := fmt.Scanf("%d %d", &height, &width)
		if err != nil || height < 3 || width < 3 || height > MaxHeight || width > MaxWidth {
			fmt.Println("Error: Wrong dimensions input.")
			ClearInputBuffer()
			continue
		}
		break
	}

	grid := make([][]byte, height)
	for i := 0; i < height; i++ {
		var row string
		for {
			utils.Printstr(fmt.Sprintf("Enter row %d: ", i+1))
			n, err := fmt.Scanf("%s", &row)
			if err != nil || n != 1 {
				utils.Printstr("Error: invalid input.\n")
				fmt.Scanln()
				continue
			}
			if len(row) != width {
				utils.Printstr(fmt.Sprintf("Error: row must be exactly %d characters long.\n\n", width))
				continue
			}

			valid := true
			for _, char := range row {
				if char != '.' && char != '#' {
					valid = false
					break
				}
			}
			if !valid {
				utils.Printstr("Error: row can only contain '.' or '#' characters.\n\n")
				continue
			}
			break
		}

		grid[i] = make([]byte, width)
		for j, char := range row {
			grid[i][j] = byte(char)
		}
	}
	return height, width, grid, true
}

// GenerateRandomGrid creates a random grid
func GenerateRandomGrid(dimensions string) (int, int, [][]byte, bool) {
	parts := strings.Split(dimensions, "x")
	if len(parts) != 2 {
		fmt.Println("Error: Invalid random grid dimensions. Use format WxH")
		return 0, 0, nil, false
	}

	width, err1 := strconv.Atoi(parts[0])
	height, err2 := strconv.Atoi(parts[1])

	if err1 != nil || err2 != nil || width < 3 || height < 3 || width > MaxWidth || height > MaxHeight {
		fmt.Println("Error: Invalid random grid dimensions. Width and height must be between 3 and 1000")
		return 0, 0, nil, false
	}

	rand.Seed(time.Now().UnixNano())
	grid := make([][]byte, height)
	for i := 0; i < height; i++ {
		grid[i] = make([]byte, width)
		for j := 0; j < width; j++ {
			if rand.Intn(2) == 1 {
				grid[i][j] = '#'
			} else {
				grid[i][j] = '.'
			}
		}
	}
	return height, width, grid, true
}

// GameLoop runs the simulation
func GameLoop(gridHeight, gridWidth int, grid [][]byte, verboseFlag bool, delayFlag int, portalFlag, coloredFlag, footprintsFlag bool) {
	tick := 1
	visited := make([][]bool, gridHeight)
	for i := range visited {
		visited[i] = make([]bool, gridWidth)
	}

	for {
		if verboseFlag {
			utils.Printstr(fmt.Sprintf("\nTick: %d\n", tick))
			utils.Printstr(fmt.Sprintf("Grid Size: %dx%d\n", gridHeight, gridWidth))
			utils.Printstr(fmt.Sprintf("Live Cells: %d\n", CountLiveCells(grid, gridHeight, gridWidth)))
			utils.Printstr(fmt.Sprintf("Delay: %dms\n\n", delayFlag))
		}

		// Create display grid that includes footprints if enabled
		displayGrid := make([][]byte, gridHeight)
		for i := range displayGrid {
			displayGrid[i] = make([]byte, gridWidth)
			copy(displayGrid[i], grid[i])
			if footprintsFlag {
				for j := range displayGrid[i] {
					if visited[i][j] && grid[i][j] != '#' {
						displayGrid[i][j] = 'o'
					}
				}
			}
		}

		render.DisplayGrid(displayGrid, gridHeight, gridWidth, coloredFlag, footprintsFlag)
		utils.Printstr("\n")

		// Mark current live cells as visited
		if footprintsFlag {
			for i := 0; i < gridHeight; i++ {
				for j := 0; j < gridWidth; j++ {
					if grid[i][j] == '#' {
						visited[i][j] = true
					}
				}
			}
		}

		newGrid := EvolveGrid(grid, gridHeight, gridWidth, portalFlag)

		if utils.AreGridsEqual(grid, newGrid) {
			utils.Printstr("\nGame Over! No change in grid (stable state).\n\n")
			break
		}

		grid = newGrid
		time.Sleep(time.Duration(delayFlag) * time.Millisecond)

		if CountLiveCells(grid, gridHeight, gridWidth) == 0 {
			utils.Printstr("Game Over! All cells are dead.\n")
			break
		}
		tick++
	}
}

// CountNeighbors counts the live neighbors of a cell
func CountNeighbors(grid [][]byte, row, col, height, width int, portal bool) int {
	liveCount := 0
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			if dr == 0 && dc == 0 {
				continue
			}
			r := row + dr
			c := col + dc

			if portal {
				if r < 0 {
					r = height - 1
				} else if r >= height {
					r = 0
				}
				if c < 0 {
					c = width - 1
				} else if c >= width {
					c = 0
				}
			}

			if r >= 0 && r < height && c >= 0 && c < width && grid[r][c] == '#' {
				liveCount++
			}
		}
	}
	return liveCount
}

// EvolveGrid evolves the grid based on Game of Life rules
func EvolveGrid(grid [][]byte, height, width int, portal bool) [][]byte {
	newGrid := make([][]byte, height)
	for i := range newGrid {
		newGrid[i] = make([]byte, width)
	}

	for row := 0; row < height; row++ {
		for col := 0; col < width; col++ {
			liveNeighbors := CountNeighbors(grid, row, col, height, width, portal)
			if grid[row][col] == '#' {
				if liveNeighbors < 2 || liveNeighbors > 3 {
					newGrid[row][col] = '.'
				} else {
					newGrid[row][col] = '#'
				}
			} else {
				if liveNeighbors == 3 {
					newGrid[row][col] = '#'
				} else {
					newGrid[row][col] = '.'
				}
			}
		}
	}
	return newGrid
}

// CountLiveCells counts the live cells
func CountLiveCells(grid [][]byte, height, width int) int {
	count := 0
	for row := 0; row < height; row++ {
		for col := 0; col < width; col++ {
			if grid[row][col] == '#' {
				count++
			}
		}
	}
	return count
}

func ClearInputBuffer() {
	var discard string
	fmt.Scanf("%s\n", &discard)
}
