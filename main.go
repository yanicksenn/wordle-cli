package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type model struct {
	game         *Game
	currentGuess string
	err          string
	width        int
	height       int
}

func initialModel() model {
	return model{
		game: NewGame(true), // Fetch NYT word on first run
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle game over state first
	if m.game.Won || m.game.Lost {
		if msg, ok := msg.(tea.KeyMsg); ok {
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case "enter":
				m.game = NewGame(false) // Subsequent games are random
				m.currentGuess = ""
				m.err = ""
				return m, nil
			}
		}
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		// Do not handle key presses if the game is over
		if m.game.Won || m.game.Lost {
			return m, nil
		}

		m.err = "" // Clear error on new key press
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "enter":
			if len(m.currentGuess) != WordLength {
				m.err = "Guess must be 5 letters"
				return m, nil
			}
			m.game.MakeGuess(m.currentGuess)
			m.currentGuess = ""
			return m, nil

		case "backspace":
			if len(m.currentGuess) > 0 {
				m.currentGuess = m.currentGuess[:len(m.currentGuess)-1]
			}
			return m, nil

		default:
			if len(m.currentGuess) < WordLength && len(msg.String()) == 1 {
				m.currentGuess += strings.ToLower(msg.String())
			}
			return m, nil
		}
	}

	return m, nil
}

func (m model) View() string {
	var b strings.Builder

	var title string
	if m.game.IsNYT {
		title = "NYTimes Wordle " + time.Now().Format("2006-01-02")
	} else {
		title = "Random Wordle"
	}
	b.WriteString(title + "\n\n")

	// Draw the grid
	for i := 0; i < MaxGuesses; i++ {
		if i < m.game.CurrentTry {
			b.WriteString(renderGuess(m.game.Guesses[i]))
		} else if i == m.game.CurrentTry {
			b.WriteString(renderCurrentGuess(m.currentGuess))
		} else {
			b.WriteString(renderEmptyRow())
		}
		b.WriteString("\n")
	}

	// Draw status message
	if m.game.Won {
		b.WriteString("\nCongratulations! You won!\n")
		b.WriteString("Press 'enter' to play again or 'q' to quit.\n")
	} else if m.game.Lost {
		b.WriteString(fmt.Sprintf("\nYou lost! The word was: %s\n", m.game.SecretWord))
		b.WriteString("Press 'enter' to play again or 'q' to quit.\n")
	} else if m.err != "" {
		b.WriteString("\n" + m.err + "\n")
	} else {
		b.WriteString("\nType your guess and press 'enter'.\n")
	}

	// If we haven't received the window size yet, just return the content.
	if m.width == 0 {
		return b.String()
	}

	// Use lipgloss.Place to center the content.
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, b.String())
}

// --- Helper functions for rendering ---

var (
	// Base style for the letter boxes
	boxStyle = lipgloss.NewStyle().
			Bold(true).
			Padding(0, 1).
			Border(lipgloss.NormalBorder(), true)

	// Style for a correct letter
	correctStyle = boxStyle.Copy().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#6AAA64"))

	// Style for a present letter
	presentStyle = boxStyle.Copy().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#C9B458"))

	// Style for an absent letter
	absentStyle = boxStyle.Copy().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#787C7E"))

	// Style for the current guess and empty rows (just the box)
	defaultStyle = boxStyle.Copy()
)

func renderGuess(guess []GuessLetter) string {
	var cells []string
	for _, letter := range guess {
		var style lipgloss.Style
		switch letter.State {
		case Correct:
			style = correctStyle
		case Present:
			style = presentStyle
		default:
			style = absentStyle
		}
		cells = append(cells, style.Render(strings.ToUpper(string(letter.Letter))))
	}
	return lipgloss.JoinHorizontal(lipgloss.Center, cells...)
}

func renderCurrentGuess(guess string) string {
	var cells []string
	for i := 0; i < WordLength; i++ {
		if i < len(guess) {
			cells = append(cells, defaultStyle.Render(strings.ToUpper(string(guess[i]))))
		} else {
			cells = append(cells, defaultStyle.Render(" "))
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Center, cells...)
}

func renderEmptyRow() string {
	var cells []string
	for i := 0; i < WordLength; i++ {
		cells = append(cells, defaultStyle.Render(" "))
	}
	return lipgloss.JoinHorizontal(lipgloss.Center, cells...)
}

func main() {
	// Use the full-screen model
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
