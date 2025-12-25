package main

import "math/rand"

func PlaceWord(runeArray []rune, rows [][]rune, puzzleDetails PuzzleDetails) {
	wordLength := len(runeArray)
	var isBackwards = rand.Intn(2) == 1

	if isBackwards {
		// thank you go snippets <3
		for i, j := 0, len(runeArray)-1; i < j; i, j = i+1, j-1 {
			runeArray[i], runeArray[j] = runeArray[j], runeArray[i]
		}

	}

	for {
		// get the starting index
		var rowIndex = rand.Intn(puzzleDetails.Height-(2*wordLength)) + wordLength
		var colIndex = rand.Intn(puzzleDetails.Width-(2*wordLength)) + wordLength

		// check if we can place here
		if rows[rowIndex][colIndex] != 0 {
			continue
		}

		// attempt to place in a direction
		if placeWordInDirection(runeArray, rows, rowIndex, colIndex) {
			break
		}

	}
}

func placeWordInDirection(runeArray []rune, rows [][]rune, rowIndex int, colIndex int) bool {
	directionStartIndex := rand.Intn(len(placementDirections))
	for i := 0; i < len(placementDirections); i++ {
		truePlacementIndex := (directionStartIndex + i) % len(placementDirections)
		rowPlacementDirection := placementDirections[truePlacementIndex][0]
		colPlacementDirection := placementDirections[truePlacementIndex][1]
		var rowsCopy = make([][]rune, len(rows))
		copy(rowsCopy, rows)
		if placeWordInSingleDirection(runeArray, rowsCopy, rowIndex, rowPlacementDirection, colIndex, colPlacementDirection) {
			return true
		}
	}
	return false
}

func placeWordInSingleDirection(runeArray []rune, rowsCopy [][]rune, rowIndex int, rowPlacementDirection int, colIndex int, colPlacementDirection int) bool {
	for index, r := range runeArray {
		trueRowIndex := rowIndex + (rowPlacementDirection * index)
		trueColIndex := colIndex + (colPlacementDirection * index)

		if rowsCopy[trueRowIndex][trueColIndex] == 0 {
			rowsCopy[trueRowIndex][trueColIndex] = r
		} else {
			return false
		}
	}
	return true
}
