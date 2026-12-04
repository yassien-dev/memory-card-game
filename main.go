package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	defer fmt.Println("\nThanks for playing! Goodbye!")

	displayWelcome()
	playerName, ok := getPlayerName(scanner)
	if !ok {
		return
	}

	for {
		difficulty, ok := getDifficulty(scanner)
		if !ok {
			return
		}
		rows, cols, totalPairs := getBoardDimensions(difficulty)
		board := createBoard(rows, cols, totalPairs)
		boardSymbols := make([][]string, rows)
		boardStates := make([][]string, rows)
		for r := 0; r < rows; r++ {
			boardSymbols[r] = make([]string, cols)
			boardStates[r] = make([]string, cols)
			for c := 0; c < cols; c++ {
				boardSymbols[r][c] = board[r][c].Symbol
				boardStates[r][c] = board[r][c].State
			}
		}

		attempts, pairsFound, score := 0, 0, 0
		displayBoard(boardSymbols, boardStates)
		displayStats(playerName, difficulty, attempts, pairsFound, totalPairs, score)

		for !checkWin(pairsFound, totalPairs) {
			if !playTurn(boardSymbols, boardStates, rows, cols, &attempts, &pairsFound, &score, scanner) {
				return
			}
			displayStats(playerName, difficulty, attempts, pairsFound, totalPairs, score)
		}

		displayWinScreen(playerName, attempts, score)
		again, ok := getPlayAgain(scanner)
		if !ok || !again {
			return
		}
	}
}

func getPlayerName(scanner *bufio.Scanner) (string, bool) {
	for {
		fmt.Print("\nEnter your name: ")
		if !scanner.Scan() {
			return "", false
		}
		name := strings.TrimSpace(scanner.Text())
		if name != "" {
			return name, true
		}
		fmt.Println("Please enter a name before starting.")
	}
}

func getDifficulty(scanner *bufio.Scanner) (string, bool) {
	fmt.Println("\nChoose difficulty")
	fmt.Println("  1. Easy     4 x 4 board / 8 pairs")
	fmt.Println("  2. Medium   6 x 6 board / 18 pairs")
	fmt.Println("  3. Hard     8 x 8 board / 32 pairs")
	for {
		fmt.Print("Difficulty (1-3): ")
		if !scanner.Scan() {
			return "", false
		}
		switch strings.ToLower(strings.TrimSpace(scanner.Text())) {
		case "1", "easy":
			return "Easy", true
		case "2", "medium":
			return "Medium", true
		case "3", "hard":
			return "Hard", true
		default:
			fmt.Println("Invalid difficulty. Choose 1, 2, or 3.")
		}
	}
}

func getPlayAgain(scanner *bufio.Scanner) (bool, bool) {
	for {
		fmt.Print("Choose 1 or 2: ")
		if !scanner.Scan() {
			return false, false
		}
		switch strings.ToLower(strings.TrimSpace(scanner.Text())) {
		case "1", "y", "yes":
			return true, true
		case "2", "n", "no":
			return false, true
		default:
			fmt.Println("Invalid choice. Enter 1 to play again or 2 to exit.")
		}
	}
}
