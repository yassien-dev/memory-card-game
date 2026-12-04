package main

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func getValidCardChoice(boardStates [][]string, rows int, cols int, label string, scanner *bufio.Scanner) (int, int) {
	for {
		fmt.Printf("\nSelect %s Card:\n", label)

		fmt.Printf("Enter Row (1-%d): ", rows)
		if !scanner.Scan() {
			return -1, -1
		}
		rowStr := strings.TrimSpace(scanner.Text())
		r, err := strconv.Atoi(rowStr)
		if err != nil || r < 1 || r > rows {
			fmt.Println("Invalid row! Please enter a valid number within range.")
			continue
		}

		fmt.Printf("Enter Column (1-%d): ", cols)
		if !scanner.Scan() {
			return -1, -1
		}
		colStr := strings.TrimSpace(scanner.Text())
		c, err := strconv.Atoi(colStr)
		if err != nil || c < 1 || c > cols {
			fmt.Println("Invalid column! Please enter a valid number within range.")
			continue
		}

		rIdx := r - 1
		cIdx := c - 1

		if boardStates[rIdx][cIdx] == StateRevealed || boardStates[rIdx][cIdx] == StateMatched {
			fmt.Println("That card is already revealed or matched! Pick another card.")
			continue
		}

		return rIdx, cIdx
	}
}

func checkWin(pairsFound int, totalPairs int) bool {
	return pairsFound == totalPairs
}

func playTurn(boardSymbols [][]string, boardStates [][]string, rows int, cols int, attempts *int, pairsFound *int, score *int, scanner *bufio.Scanner) bool {
	r1, c1 := getValidCardChoice(boardStates, rows, cols, "First", scanner)
	if r1 < 0 {
		return false
	}
	boardStates[r1][c1] = StateRevealed
	displayBoard(boardSymbols, boardStates)

	r2, c2 := getValidCardChoice(boardStates, rows, cols, "Second", scanner)
	if r2 < 0 {
		boardStates[r1][c1] = StateHidden
		return false
	}
	boardStates[r2][c2] = StateRevealed
	displayBoard(boardSymbols, boardStates)

	*attempts++

	if boardSymbols[r1][c1] == boardSymbols[r2][c2] {
		boardStates[r1][c1] = StateMatched
		boardStates[r2][c2] = StateMatched
		*pairsFound++
		displayBoard(boardSymbols, boardStates)
		fmt.Println("\nIt's a match!")
	} else {
		fmt.Println("\nNo match! Remember the symbols before they flip back...")
		time.Sleep(2 * time.Second)
		boardStates[r1][c1] = StateHidden
		boardStates[r2][c2] = StateHidden
		displayBoard(boardSymbols, boardStates)
		fmt.Println("\nCards flipped back. Pick two hidden cards.")
	}

	*score = calculateScore(*attempts, *pairsFound)
	return true
}
