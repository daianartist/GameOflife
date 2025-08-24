package main

import (
	"main/assets/game"
	"main/assets/utils"
)

var (
	helpFlag       bool
	verboseFlag    bool
	delayFlag      int
	portalFlag     bool
	randomFlag     string
	coloredFlag    bool
	footprintsFlag bool
)

func main() {
	utils.SetupFlags(&helpFlag, &verboseFlag, &delayFlag, &portalFlag, &randomFlag, &coloredFlag, &footprintsFlag)

	if helpFlag {
		utils.PrintHelp()
		return
	}

	var height, width int
	var grid [][]byte
	var ok bool

	if randomFlag != "" {
		height, width, grid, ok = game.GenerateRandomGrid(randomFlag)
		if !ok {
			return
		}
	} else {
		height, width, grid, ok = game.ReadField()
		if !ok {
			return
		}
	}

	game.GameLoop(height, width, grid, verboseFlag, delayFlag, portalFlag, coloredFlag, footprintsFlag)
}
