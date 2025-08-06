package main

import (
	"testing"
)

func TestMakeGuess(t *testing.T) {
	// Test case 1: Correct guess (win)
	t.Run("CorrectGuess", func(t *testing.T) {
		game := NewGame()
		game.SecretWord = "apple"
		game.MakeGuess("apple")

		if !game.Won {
			t.Errorf("Expected game to be won, but it wasn't")
		}
		if game.CurrentTry != 1 {
			t.Errorf("Expected CurrentTry to be 1, got %d", game.CurrentTry)
		}
	})

	// Test case 2: Incorrect guess with present and absent letters
	t.Run("IncorrectGuess", func(t *testing.T) {
		game := NewGame()
		game.SecretWord = "grape"
		game.MakeGuess("paper")

		expectedStates := []LetterState{Present, Present, Absent, Present, Present}
		guessResult := game.Guesses[0]

		for i, letter := range guessResult {
			if letter.State != expectedStates[i] {
				t.Errorf("Letter %c at index %d: expected state %v, got %v", letter.Letter, i, expectedStates[i], letter.State)
			}
		}

		if game.Won {
			t.Errorf("Expected game to not be won, but it was")
		}
		if game.CurrentTry != 1 {
			t.Errorf("Expected CurrentTry to be 1, got %d", game.CurrentTry)
		}
	})

	// Test case 3: Losing the game
	t.Run("LosingTheGame", func(t *testing.T) {
		game := NewGame()
		game.SecretWord = "dream"
		for i := 0; i < MaxGuesses; i++ {
			game.MakeGuess("wrong")
		}

		if !game.Lost {
			t.Errorf("Expected game to be lost, but it wasn't")
		}
		if game.Won {
			t.Errorf("Expected game to not be won, but it was")
		}
	})
}