package tictactoe

import (
	"crypto/rand"
	"fmt"
	"io"
	"math/big"
)

// Player represents any participant in the game — human or AI.
type Player interface {
	// Symbol returns this player's board marker (PlayerX or PlayerO).
	Symbol() Cell
	// ChooseMove returns a 0-based board position for the next move.
	// It must return ErrGameOver if no moves are available.
	ChooseMove(b Board) (int, error)
}

// HumanPlayer reads moves from an io.Reader (typically os.Stdin).
type HumanPlayer struct {
	symbol Cell
	in     io.Reader
	out    io.Writer
}

// NewHumanPlayer creates a human player reading from in and prompting to out.
func NewHumanPlayer(symbol Cell, in io.Reader, out io.Writer) *HumanPlayer {
	return &HumanPlayer{
		symbol: symbol,
		in:     in,
		out:    out,
	}
}

func (h *HumanPlayer) Symbol() Cell { return h.symbol }

// ChooseMove prompts the human and reads a 1-9 position, returning 0-based index.
// Returns ErrInvalidMove for non-numeric input, ErrOutOfBounds for out-of-range.
func (h *HumanPlayer) ChooseMove(b Board) (int, error) {
	var move int
	fmt.Fprintf(h.out, "Enter your move (1-9), player %s: ", h.Symbol())

	_, err := fmt.Fscan(h.in, &move)
	if err != nil {
		if err == io.EOF {
			return -1, ErrGameOver
		}
		return -1, ErrInvalidMove
	}

	// Check if move on the board
	if move < 1 || move > CellCount {
		return -1, ErrOutOfBounds
	}

	// Check if move is empty
	if b.Get(move-1) != Empty {
		return -1, ErrCellOccupied
	}

	// Returns move while zero indexing it
	return move - 1, nil
}

// AIPlayer picks a random empty cell.
type AIPlayer struct {
	symbol Cell
}

// NewAIPlayer creates an AI player with the given symbol.
func NewAIPlayer(symbol Cell) *AIPlayer {
	return &AIPlayer{
		symbol: symbol,
	}
}

func (a *AIPlayer) Symbol() Cell { return a.symbol }

// Relatively smart AI heuristic:
// Pick the middle if you can. Otherwise, check if there is a winning move -
// if so, take it. Otherwise, check if the opponent has a winning move - if so, block it.
// Otherwise, pick a random empty cell.
//
// a super dummy AI that is easy to win with:
// ChooseMove picks a uniformly random empty cell from the board.
// Returns ErrGameOver if the board is full.
func (a *AIPlayer) ChooseMove(b Board) (int, error) {
	const CenterCell = CellCount / 2

	// Try the center if empty
	if b.Get(CenterCell) == Empty {
		return CenterCell, nil
	}

	// Check for winning move
	for i := 0; i < CellCount; i++ {
		if b.Get(i) != Empty {
			continue
		}

		test := b
		if err := test.Set(i, a.symbol); err != nil {
			continue
		}

		if CheckWin(test) == a.symbol {
			return i, nil
		}
	}

	// Check for blocking opponent's winning move
	var opponent Cell
	if a.symbol == PlayerX {
		opponent = PlayerO
	} else {
		opponent = PlayerX
	}

	for i := 0; i < CellCount; i++ {
		if b.Get(i) != Empty {
			continue
		}

		test := b
		if err := test.Set(i, opponent); err != nil {
			continue
		}

		if CheckWin(test) == opponent {
			return i, nil
		}
	}

	// Collect all empty cells
	var emptyCells []int
	for i := 0; i < CellCount; i++ {
		if b.Get(i) == Empty {
			emptyCells = append(emptyCells, i)
		}
	}

	// Board full?
	if len(emptyCells) == 0 {
		return -1, ErrGameOver
	}

	// Choose a random empty cell using math/rand/v2
	// Use a v2-compliant source
	nBig, err := rand.Int(rand.Reader, big.NewInt(int64(len(emptyCells))))
	if err != nil {
		return -1, err
	}

	idx := int(nBig.Int64())
	return emptyCells[idx], nil
}
