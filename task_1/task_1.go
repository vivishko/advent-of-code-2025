package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Command struct {
	Dir   rune // 'L' или 'R'
	Value int  // число, например 68
}

func isPointingToZero(value int) string {
	if value == 0 {
		return "<----- pointingZero here"
	}

	return ""
}

func main() {
	// open file
	file, err := os.Open("task_1_puzzle.txt")
	if err != nil {
		fmt.Println("Failed to open file:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var commands []Command

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue // skip empty lines
		}

		// first character is direction
		dir := rune(line[0])

		// the rest is number
		numStr := line[1:]
		value, err := strconv.Atoi(numStr)
		if err != nil {
			fmt.Println("Failed to parse number:", numStr, "error:", err)
			return
		}

		cmd := Command{
			Dir:   dir,
			Value: value,
		}
		commands = append(commands, cmd)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error while reading file:", err)
		return
	}

	// output of parsed commands
	// for i, cmd := range commands {
	// 	fmt.Printf("Command %d: dir=%c, value=%d\n", i, cmd.Dir, cmd.Value)
	// }

	// loading commands
	currentPoint := 50
	fullCircleNumber := 100
	pointingToZeroCount := 0

	for _, cmd := range commands {
		var zeroValues, newPoint int
		var additionalLog string

		crossingTimes := cmd.Value / fullCircleNumber
		actionValue := cmd.Value % fullCircleNumber

		oldPoint := currentPoint

		switch cmd.Dir {
		case 'L':
			// check if command value is big enough
			if actionValue <= currentPoint {
				newPoint = currentPoint - actionValue
				if newPoint == 0 {
					crossingTimes++
				}
			} else {
				// set afterZero diff
				beforeZeroDiff := actionValue - currentPoint
				newPoint = fullCircleNumber - beforeZeroDiff

				if currentPoint != 0 {
					crossingTimes++
				}
			}
		case 'R':
			// set beforeZero diff
			beforeZeroDiff := fullCircleNumber - currentPoint

			// check if command value is small enough
			if actionValue < beforeZeroDiff {
				newPoint = currentPoint + actionValue
			} else {
				// set afterZero diff
				newPoint = actionValue - beforeZeroDiff

				crossingTimes++
			}
		default:
			fmt.Println("Error while checking the command:", cmd.Dir)
			return
		}

		zeroValues = crossingTimes

		// if actionValue != cmd.Value {
		// 	zeroValues = crossingTimes
		// }
		if newPoint == 0 && zeroValues < 1 {
			zeroValues++
		}

		currentPoint = newPoint

		additionalLog = isPointingToZero(currentPoint)
		if additionalLog == "" && zeroValues > 0 {
			additionalLog += "<----- crossingZero here"
		}

		fmt.Printf(
			"currentPoint - %d, command - %c%d, actionValue - %d, newPoint - %d %s \ncrossingTimes = %d, zeroValues - %d\n",
			oldPoint,
			cmd.Dir,
			cmd.Value,
			actionValue,
			currentPoint,
			additionalLog,
			crossingTimes,
			zeroValues,
		)

		if zeroValues > 0 {
			pointingToZeroCount = pointingToZeroCount + zeroValues
		}
	}

	fmt.Printf("\n\nFinal result - crossing zero count - is %d\n\n", pointingToZeroCount)
}
