package main

import "fmt"

func displayWelcome() {
	fmt.Println("==============================================================")
	fmt.Println("            *  M E M O R Y   C A R D   G A M E  *")
	fmt.Println("==============================================================")
	fmt.Println("  Welcome to Memory Card Game! Find all matching pairs to win.")
	fmt.Println("--------------------------------------------------------------")
	fmt.Println("  How to play:")
	fmt.Println("   1. All cards start face down [?]")
	fmt.Println("   2. Pick two cards by entering their row and column")
	fmt.Println("   3. If they match, they stay face up")
	fmt.Println("   4. Non-matches flip back after 2 seconds.")
	fmt.Println("   5. Find all pairs with the fewest attempts to win")
	fmt.Println("==============================================================")
	fmt.Println()
}

func displayStats(playerName string, difficulty string, attempts int, pairsFound int, totalPairs int, score int) {
	fmt.Printf("Player: %s | Difficulty: %s\n", playerName, difficulty)
	fmt.Printf("Attempts: %d | Pairs Found: %d/%d | Score: %d\n", attempts, pairsFound, totalPairs, score)
	fmt.Printf("Pairs Remaining: %d\n", totalPairs-pairsFound)
}

func displayWinScreen(playerName string, attempts int, score int) {
	fmt.Println()
	fmt.Println("==============================================================")
	fmt.Println("                    *  Y O U   W I N !  *")
	fmt.Println("==============================================================")
	fmt.Printf("Congratulations, %s! You completed the game!\n", playerName)
	fmt.Println("--------------------------------------------------------------")
	fmt.Printf("  Total Attempts: %d\n", attempts)
	fmt.Printf("  Final Score:    %d\n", score)
	fmt.Println("--------------------------------------------------------------")
	fmt.Println("  1. Play Again")
	fmt.Println("  2. Exit")
	fmt.Println("==============================================================")
}

func displayBoard(boardSymbols [][]string, boardStates [][]string) {
	fmt.Println()
	fmt.Print("   ")
	for i := 1; i <= len(boardSymbols[0]); i++ {
		fmt.Printf(" %d  ", i)
	}
	fmt.Println()
	for r := 0; r < len(boardSymbols); r++ {
		fmt.Printf("%d  ", r+1)
		for c := 0; c < len(boardSymbols[0]); c++ {
			if boardStates[r][c] == StateHidden {
				fmt.Print("[?] ")
			} else {
				fmt.Printf("[%s] ", boardSymbols[r][c])
			}
		}
		fmt.Println()
	}
}
