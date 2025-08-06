package main

import (
	_ "embed"
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

//go:embed words.txt
var wordList string

var answers []string

func init() {
	answers = strings.Split(strings.TrimSpace(wordList), "\n")
}

// LetterState represents the state of a letter in a guess.
type LetterState int

const (
	NotGuessed  LetterState = iota // Letter has not been guessed yet
	Correct                      // Letter is in the correct position
	Present                      // Letter is in the word but in the wrong position
	Absent                       // Letter is not in the word
)

const (
	MaxGuesses = 6
	WordLength = 5
)

// Game represents the state of a Wordle game.
type Game struct {
	SecretWord string
	Guesses    [][]GuessLetter
	CurrentTry int
	Guessed    map[rune]LetterState
	Won        bool
	Lost       bool
	IsNYT      bool // Flag to indicate if it's the NYT word
}

// GuessLetter represents a single letter in a guess.
type GuessLetter struct {
	Letter rune
	State  LetterState
}

// NYTWordleResponse represents the structure of the JSON response from the NYT API.
type NYTWordleResponse struct {
	Solution string `json:"solution"`
}

// getNYTWordle fetches the Wordle of the day from the New York Times API.
func getNYTWordle() (string, bool) {
	today := time.Now().Format("2006-01-02")
	url := "https://www.nytimes.com/svc/wordle/v2/" + today + ".json"

	resp, err := http.Get(url)
	if err != nil {
		log.Printf("Failed to fetch NYT Wordle: %v", err)
		return "", false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Failed to fetch NYT Wordle: status code %d", resp.StatusCode)
		return "", false
	}

	var wordleResponse NYTWordleResponse
	if err := json.NewDecoder(resp.Body).Decode(&wordleResponse); err != nil {
		log.Printf("Failed to parse NYT Wordle response: %v", err)
		return "", false
	}

	return wordleResponse.Solution, true
}

// NewGame initializes a new game.
// It takes a boolean to decide whether to fetch the NYT word.
func NewGame(fetchNYT bool) *Game {
	var secret string
	var isNYT bool

	if fetchNYT {
		secret, isNYT = getNYTWordle()
	}

	if !isNYT {
		// Fallback to a random word from the list
		rand.Seed(time.Now().UnixNano())
		secret = answers[rand.Intn(len(answers))]
	}

	return &Game{
		SecretWord: secret,
		Guesses:    make([][]GuessLetter, MaxGuesses),
		CurrentTry: 0,
		Guessed:    make(map[rune]LetterState),
		Won:        false,
		Lost:       false,
		IsNYT:      isNYT,
	}
}

// MakeGuess processes a guess and updates the game state.
func (g *Game) MakeGuess(guess string) {
	if len(guess) != WordLength || g.CurrentTry >= MaxGuesses {
		return
	}

	guess = strings.ToLower(guess)

	result := make([]GuessLetter, WordLength)
	secretRunes := []rune(g.SecretWord)
	secretCounts := make(map[rune]int)
	for _, r := range secretRunes {
		secretCounts[r]++
	}

	// First pass for correct letters
	for i, r := range guess {
		result[i] = GuessLetter{Letter: r, State: Absent}
		if r == secretRunes[i] {
			result[i].State = Correct
			secretCounts[r]--
		}
	}

	// Second pass for present letters
	for i, r := range guess {
		if result[i].State != Correct {
			if count, ok := secretCounts[r]; ok && count > 0 {
				result[i].State = Present
				secretCounts[r]--
			}
		}
	}

	g.Guesses[g.CurrentTry] = result

	// Update overall guessed letter states for the keyboard
	for _, gl := range result {
		if g.Guessed[gl.Letter] < gl.State {
			g.Guessed[gl.Letter] = gl.State
		}
	}

	if guess == g.SecretWord {
		g.Won = true
	}

	g.CurrentTry++

	if !g.Won && g.CurrentTry >= MaxGuesses {
		g.Lost = true
	}
}
