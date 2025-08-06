# Wordle CLI

A command-line interface version of the popular word game Wordle, built with Go and Bubble Tea.

## How to Play

1.  **Build the application:**
    ```bash
    go build
    ```

2.  **Run the game:**
    ```bash
    ./wordle-cli
    ```

3.  **Gameplay:**
    - You have six attempts to guess a five-letter word.
    - Type your guess and press `enter`.
    - The letters will be colored to give you clues:
        - **Green:** The letter is in the word and in the correct position.
        - **Yellow:** The letter is in the word but in the wrong position.
        - **Gray:** The letter is not in the word.
    - After winning or losing, press `enter` to play again or `q` to quit.

## Development

This project was built following the Gemini CLI agent protocol. The design documents can be found in the `docs` directory.

-   `docs/feature-wordle-cli-sdd.md`: The Software Design Document.
-   `docs/feature-wordle-cli-tasks.md`: The task list used for development.
