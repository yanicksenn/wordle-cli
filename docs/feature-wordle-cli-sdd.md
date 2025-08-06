# Software Design Document: Wordle CLI

**Date:** 2025-08-06

**Goal:** To create a command-line interface (CLI) version of the popular word game Wordle. The game will be built using Go and the Bubble Tea library for the user interface. The user should be able to play a full game of Wordle, including guessing words, receiving feedback on their guesses, and seeing the final result.

**Technical Considerations:**

*   **Language:** Go
*   **UI Library:** Bubble Tea
*   **Architecture:** The application will follow the Model-View-Update (MVU) architecture provided by Bubble Tea.
    *   **Model:** The state of the application, including the current guess, previous guesses, the secret word, and the game status (in progress, won, lost).
    *   **View:** The UI of the application, which will display the Wordle grid, the keyboard, and any messages to the user.
    *   **Update:** The logic that handles user input and updates the model accordingly.
*   **Word List:** The game will need a list of valid five-letter words. This list will be embedded in the binary to avoid external file dependencies. A separate, smaller list of possible answers will also be included.
*   **Game Logic:**
    *   A new secret word will be chosen from the answer list each day.
    *   The user will have six attempts to guess the word.
    *   Each guess must be a valid five-letter word from the word list.
    *   After each guess, the letters will be colored to indicate how close the guess was to the secret word:
        *   **Green:** The letter is in the correct position.
        *   **Yellow:** The letter is in the secret word but in the wrong position.
        *   **Gray:** The letter is not in the secret word.
*   **Dependencies:**
    *   `github.com/charmbracelet/bubbletea`
    *   `github.com/charmbracelet/lipgloss` (for styling)

**Testing Plan:**

*   **Unit Tests:**
    *   Test the game logic, including:
        *   Correctly identifying a win.
        *   Correctly identifying a loss.
        *   Correctly coloring the letters of a guess.
        *   Validating user input (e.g., word length, valid word).
    *   Test the model's state changes in response to different events.
*   **Integration Tests:**
    *   Simulate a full game playthrough to ensure all components work together correctly.
*   **New Test Files:**
    *   `game_test.go`: For testing the core game logic.
    *   `model_test.go`: For testing the Bubble Tea model.

