package render

import "fmt"

// ANSI color codes
const (
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorReset  = "\033[0m"
)

// DisplayGrid prints the grid to the screen
func DisplayGrid(grid [][]byte, height, width int, colored, footprints bool) {
	for i := 0; i < height; i++ {
		for j := 0; j < width; j++ {
			switch grid[i][j] {
			case '#': // Live cell
				if colored {
					fmt.Printf("%s×%s ", colorGreen, colorReset)
				} else {
					fmt.Print("× ")
				}
			case 'o': // Footprint
				if colored {
					fmt.Printf("%s∘%s ", colorYellow, colorReset)
				} else {
					fmt.Print("∘ ")
				}
			default: // Dead cell
				fmt.Print("· ")
			}
		}
		fmt.Println()
	}
}
