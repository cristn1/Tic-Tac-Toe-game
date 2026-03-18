package tictactoe

import (
	"fmt"
	"io"
)

// Result represents the outcome of a completed game.
type Result struct {
	Winner Cell // Empty if draw
	Draw   bool
}

// Game orchestrates a full game between two players.
type Game struct {
	board   Board
	players [2]Player
	out     io.Writer
	render  Renderer
}

// NewGame creates a new game with the given players, renderer, and output writer.
func NewGame(p1, p2 Player, r Renderer, out io.Writer) *Game {
	return &Game{
		board:   Board{},
		players: [2]Player{p1, p2},
		out:     out,
		render:  r,
	}
}

// Run executes the game loop until a player wins or the board is full.
// Returns the game Result.
func (g *Game) Run() (Result, error) {
	currentPlayer := 0

	for {
		// Render board
		if err := g.render.Render(g.board); err != nil {
			fmt.Printf("Render error: %v\n", err)
		}

		player := g.players[currentPlayer]

		// Player chooses move with retry loop
		var move int
		var err error

		for {
			move, err = player.ChooseMove(g.board)
			if err == nil {
				break // valid move chosen
			}

			// Retry only for HumanPlayer
			if human, ok := player.(*HumanPlayer); ok {
				switch err {
				case ErrInvalidMove, ErrOutOfBounds, ErrCellOccupied:
					fmt.Fprintln(human.out, "Invalid move, please try again.")
					continue
				case ErrGameOver:
					return Result{}, err
				}
			}

			// For AI or unexpected errors, propagate
			return Result{}, err
		}

		// Apply move
		if err := g.board.Set(move, player.Symbol()); err != nil {
			fmt.Printf("failed to set board at %d: %v\n", move, err)
			return Result{}, err
		}

		// Check for win
		if CheckWin(g.board) == player.Symbol() {
			if err := g.render.Render(g.board); err != nil {
				fmt.Printf("Render error: %v\n", err)
			}
			return Result{Winner: player.Symbol()}, nil
		}

		// Check for draw
		if g.board.IsFull() {
			if err := g.render.Render(g.board); err != nil {
				fmt.Printf("Render error: %v\n", err)
			}
			return Result{Draw: true}, nil
		}

		// Switch player
		currentPlayer = 1 - currentPlayer
	}
}
