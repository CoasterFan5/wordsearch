package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type PuzzleDetails struct {
	Height           int      `json:"height"`
	Width            int      `json:"width"`
	RequiredWords    []string `json:"required_words"`
	BlackListedWords []string `json:"blacklisted_words"`
}

func getStringInput(message string, def string) string {
	var s string
	print(message)
	n, _ := fmt.Scanln(&s)
	if n == 0 {
		return def
	}
	return s
}

var placementDirections = [][]int{
	{-1, -1},
	{0, -1},
	{1, -1},
	{1, 0},
	{1, 1},
	{0, 1},
	{-1, 1},
	{-1, 0},
}

func main() {
	var puzzleName = getStringInput("Enter json file name (example.json):", "example.json")

	bytes, err := os.ReadFile("./searches/" + puzzleName)
	if err != nil {
		fmt.Println("Error reading file")
		os.Exit(1)
	}

	var puzzleDetails = PuzzleDetails{}
	err = json.Unmarshal(bytes, &puzzleDetails)

	var rows [][]rune
	for i := 0; i < puzzleDetails.Height; i++ {
		var cols []rune
		for j := 0; j < puzzleDetails.Width; j++ {
			cols = append(cols, 0)
		}
		rows = append(rows, cols)
	}

	// make keys for each blacklisted word to save time later
	// I promise its important
	m := make(map[string]bool)
	for _, blacklistedWord := range puzzleDetails.BlackListedWords {
		upper := strings.ToUpper(blacklistedWord)
		m[upper] = true
	}

	// Using the length of the word, we need to find a place where it can fit
	for _, val := range puzzleDetails.RequiredWords {
		word := strings.ToUpper(val)
		_, ok := m[word]
		if ok {
			println("Cant have a blacklisted word be required: " + val)
			os.Exit(1)
		}
		runeArray := []rune(word)
		PlaceWord(runeArray, rows, puzzleDetails)

	}

	fillGridScuffed(rows, puzzleDetails)

	// print everything
	for r := 0; r < puzzleDetails.Height; r++ {
		for c := 0; c < puzzleDetails.Width; c++ {
			fmt.Print(string(rows[r][c]) + " ")
		}
		fmt.Println()
	}
}
