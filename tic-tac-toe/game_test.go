package tictactoe_test

import (
	"bytes"
	"fmt"
	"testing"
	ttt "tic-tac-toe"
)

func TestGameRun(t *testing.T) {
	tests := []struct {
		name       string
		p1Moves    []int // pre-scripted moves for player 1
		p2Moves    []int // pre-scripted moves for player 2
		wantWinner ttt.Cell
		wantDraw   bool
	}{
		{
			name:       "X wins on first row",
			p1Moves:    []int{1, 2, 3}, // first row
			p2Moves:    []int{4, 5},    // any moves that don't block
			wantWinner: ttt.PlayerX,
			wantDraw:   false,
		},
		{
			name:       "O wins on diagonal",
			p1Moves:    []int{2, 3, 4}, // safe moves
			p2Moves:    []int{1, 5, 9}, // main diagonal
			wantWinner: ttt.PlayerO,
			wantDraw:   false,
		},
		{
			name:       "full board draw",
			p1Moves:    []int{1, 3, 4, 5, 8},
			p2Moves:    []int{2, 6, 7, 9},
			wantWinner: ttt.Empty,
			wantDraw:   true,
		},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {

			in := &bytes.Buffer{}
			out := &bytes.Buffer{}

			for i := 0; i < len(tc.p1Moves); i++ {
				fmt.Fprintf(in, "%d\n", tc.p1Moves[i])
				if len(tc.p2Moves) > i {
					fmt.Fprintf(in, "%d\n", tc.p2Moves[i])
				}
			}

			renderer := ttt.NewTerminalRenderer(out)
			p1 := ttt.NewHumanPlayer(ttt.PlayerX, in, out)
			p2 := ttt.NewHumanPlayer(ttt.PlayerO, in, out)

			game := ttt.NewGame(p1, p2, renderer, out)

			result, err := game.Run()
			if err != nil {
				t.Fatalf("game error: %v", err)
			}

			if result.Draw != tc.wantDraw || result.Winner != tc.wantWinner {
				t.Errorf("got winner=%v draw=%v, want winner=%v draw=%v",
					result.Winner, result.Draw,
					tc.wantWinner, tc.wantDraw)
			}
		})
	}
}
