package main

import "math/rand"

const (
	StateHidden   = "hidden"
	StateRevealed = "revealed"
	StateMatched  = "matched"
)

type Card struct {
	Symbol string
	State  string
}

func createBoard(rows int, cols int, totalPairs int) [][]Card {
	symbols := []string{
		"A", "B", "C", "D", "E", "F", "G", "H",
		"I", "J", "K", "L", "M", "N", "O", "P",
		"Q", "R", "S", "T", "U", "V", "W", "X",
		"Y", "Z", "1", "2", "3", "4", "5", "6",
	}

	cards := make([]Card, 0, totalPairs*2)
	for i := 0; i < totalPairs; i++ {
		card := Card{Symbol: symbols[i], State: StateHidden}
		cards = append(cards, card, card)
	}

	shuffleCards(cards)

	board := make([][]Card, rows)
	for row := range board { //blank space not present?
		board[row] = make([]Card, cols)
		copy(board[row], cards[row*cols:(row+1)*cols])
	}

	return board
}

func shuffleCards(cards []Card) {
	rand.Shuffle(len(cards), func(i int, j int) {
		cards[i], cards[j] = cards[j], cards[i]
	})
}

func getCardAt(board [][]Card, row int, col int) *Card {
	return &board[row][col]
}
