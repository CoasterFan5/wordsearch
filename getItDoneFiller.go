package main

import (
	"math/rand"
	"strings"
)

/*
 * Ill have this done in 5 minutes I said
 * This is so fun I said
 * What a cool idea I said
 * now I welcome you to 12am christmas day fueled code
 */

func fillGridScuffed(rows [][]rune, puzzleDetails PuzzleDetails) {
	maxIndex := len(rows) * len(rows[0])

	fillGridScuffedRecusrive(rows, 0, maxIndex, puzzleDetails)

}

func fillGridScuffedRecusrive(rows [][]rune, index int, maxIndex int, puzzleDetails PuzzleDetails) bool {
	// for each cell
	//
	if index >= maxIndex {
		return true
	}
	rowIndex := index / len(rows[0])
	colIndex := index % len(rows[0])

	// check if cell is filled
	if rows[rowIndex][colIndex] != 0 {
		return fillGridScuffedRecusrive(rows, index+1, maxIndex, puzzleDetails)
	}

	// place
	startIndex := rand.Intn(26)

	for i := range 26 {
		var trueLetterIndex = (startIndex+i)%26 + 65
		rows[rowIndex][colIndex] = rune(trueLetterIndex)
		println(rows)
		if !isGridValid(rows, rowIndex, colIndex, puzzleDetails) {
			continue
		} else if fillGridScuffedRecusrive(rows, index+1, maxIndex, puzzleDetails) {
			return true
		}
	}
	return false
}

func isGridValid(rows [][]rune, lastPlacedRowIndex int, lastPlacedColIndex int, puzzleDetails PuzzleDetails) bool {
	// optimization? who?

	var rowArray []rune
	for _, v := range rows[lastPlacedRowIndex] {
		rowArray = append(rowArray, v)
	}

	var colArray []rune
	for index, _ := range rows {
		colArray = append(colArray, rows[index][lastPlacedColIndex])
	}

	var diagonalArray []rune
	var distToZero = min(lastPlacedRowIndex, lastPlacedColIndex)
	var minRow = lastPlacedRowIndex - distToZero
	var minCol = lastPlacedRowIndex - distToZero
	i := 0
	for true {
		diagonalArray = append(diagonalArray, rows[minRow+i][minCol+i])
		i += 1
		if len(rows) <= i+minRow || len(rows[0]) <= i+minCol {
			break
		}
	}

	for _, blacklisted := range puzzleDetails.BlackListedWords {

		w := strings.ToUpper(blacklisted)

		if strings.Contains(string(rowArray), w) {
			return false
		}
		if strings.Contains(string(colArray), w) {
			return false
		}
		if strings.Contains(string(diagonalArray), w) {
			return false
		}

	}
	return true
}
