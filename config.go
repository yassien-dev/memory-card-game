package main

func getBoardDimensions(difficulty string) (int, int, int) {
	switch difficulty {
	case "Easy", "1":
		return 4, 4, 8

	case "Medium", "2":
		return 6, 6, 18

	case "Hard", "3":
		return 8, 8, 32

	default:
		return 4, 4, 8
	}
}

func calculateScore(attempts int, pairsFound int) int {
	score := (pairsFound * 20) - (attempts * 2)

	if score < 0 {
		score = 0
	}

	return score
}
