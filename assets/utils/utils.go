package utils

import (
	"flag"
	"fmt"
	"os"
)

// Printstr prints the string
func Printstr(s string) {
	for _, r := range s {
		fmt.Print(string(r))
	}
}

// PrintHelp shows the help message
func PrintHelp() {
	Printstr("Usage: go run main.go [options]\n")
	Printstr("Options:\n")
	Printstr("--help : Show help message\n")
	Printstr("--verbose : Show detailed info during simulation\n")
	Printstr("--delay-ms=X : Set delay in milliseconds (default 2500)\n")
	Printstr("--edges-portal : Enable portal edges (wrapping)\n")
	Printstr("--random=WxH : Generate random grid of width W and height H\n")
	Printstr("--colored : Enable colored output\n")
	Printstr("--footprints : Show visited cells as ∘\n")
}

// SetupFlags sets up the flags and parses them
func SetupFlags(helpFlag, verboseFlag *bool, delayFlag *int, portalFlag *bool, randomFlag *string, coloredFlag *bool, footprintsFlag *bool) {
	flag.BoolVar(helpFlag, "help", false, "Show help message")
	flag.BoolVar(verboseFlag, "verbose", false, "Show detailed info during simulation")
	flag.IntVar(delayFlag, "delay-ms", 2500, "Set delay in milliseconds (default 2500)")
	flag.BoolVar(portalFlag, "edges-portal", false, "Enable portal edges (wrapping)")
	flag.StringVar(randomFlag, "random", "", "Generate random grid (format WxH)")
	flag.BoolVar(coloredFlag, "colored", false, "Enable colored output")
	flag.BoolVar(footprintsFlag, "footprints", false, "Show visited cells as ∘")
	flag.Parse()

	if len(flag.Args()) > 0 {
		Printstr("Error: invalid arguments. Use --help for usage.\n")
		os.Exit(1)
	}
}

// AreGridsEqual checks if two grids are identical
func AreGridsEqual(grid1, grid2 [][]byte) bool {
	for i := 0; i < len(grid1); i++ {
		for j := 0; j < len(grid1[i]); j++ {
			if grid1[i][j] != grid2[i][j] {
				return false
			}
		}
	}
	return true
}
