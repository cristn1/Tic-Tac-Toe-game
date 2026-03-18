package tictactoe

import (
	"fmt"
	"io"
)

// Renderer renders the board state to the user.
type Renderer interface {
	// Render writes the current board state to the output.
	Render(b Board) error
}

// TerminalRenderer renders the board as a UTF-8 box-drawing grid.
type TerminalRenderer struct {
	out io.Writer
}

// NewTerminalRenderer creates a renderer writing to out.
func NewTerminalRenderer(out io.Writer) *TerminalRenderer {
	return &TerminalRenderer{out: out}
}

// Render prints the board using UTF-8 box-drawing characters.
// Example output:
//
//	╔═══╦═══╦═══╗
//	║ X ║   ║ O ║
//	╠═══╬═══╬═══╣
//	║   ║ X ║   ║
//	╠═══╬═══╬═══╣
//	║   ║   ║ O ║
//	╚═══╩═══╩═══╝
func (r *TerminalRenderer) Render(b Board) error {
	_, err := fmt.Fprintf(r.out, "╔═══╦═══╦═══╗\n")
	if err != nil {
		return err
	}

	// Looping through all rows
	for row := 0; row < BoardSize; row++ {
		i := row * BoardSize

		// Looping through all cells in rows
		for j := 0; j < BoardSize; j++ {

			// If first cell in row
			if j == 0 {
				if b.Get(i+j) == Empty {
					fmt.Fprint(r.out, "║   ║")
				} else {
					fmt.Fprintf(r.out, "║ %s ║", b.Get(i+j))
				}
			} else {
				if b.Get(i+j) == Empty {
					fmt.Fprint(r.out, "   ║")
				} else {
					fmt.Fprintf(r.out, " %s ║", b.Get(i+j))
				}
			}

		}
		fmt.Fprintf(r.out, "\n")

		// Old Deprecated render method
		// fmt.Fprintf(r.out, "║ %s ║ %s ║ %s ║\n",
		//	b.Get(i),
		//	b.Get(i+1),
		//	b.Get(i+2),
		// )

		if row < BoardSize-1 {
			fmt.Fprintf(r.out, "╠═══╬═══╬═══╣\n")
		}
	}

	_, err = fmt.Fprintf(r.out, "╚═══╩═══╩═══╝\n")
	return err
}
