package tictactoe_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	ttt "tic-tac-toe"
)

func TestHumanPlayerChooseMove(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantPos int
		wantErr error
	}{
		{
			name:    "valid input",
			input:   "5\n",
			wantPos: 4,
			wantErr: nil,
		},
		{
			name:    "out of range",
			input:   "-1\n",
			wantPos: -1,
			wantErr: ttt.ErrOutOfBounds,
		},
		{
			name:    "non numeric",
			input:   "NAN\n",
			wantPos: -1,
			wantErr: ttt.ErrInvalidMove,
		},
	}
	for _, tc := range tests {
		tc := tc // capture range variable
		t.Run(tc.name, func(t *testing.T) {
			in := strings.NewReader(tc.input)
			out := &bytes.Buffer{}
			p := ttt.NewHumanPlayer(ttt.PlayerX, in, out)
			b := ttt.NewBoard()

			pos, err := p.ChooseMove(b)

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("ChooseMove: err = %v, want %v", err, tc.wantErr)
			}

			if err == nil && pos != tc.wantPos {
				t.Errorf("ChooseMove: pos = %d, want %d", pos, tc.wantPos)
			}
		})
	}
}

func TestAIPlayerChooseMove(t *testing.T) {
	b := ttt.NewBoard()

	ai := ttt.NewAIPlayer(ttt.PlayerO)

	pos, err := ai.ChooseMove(b)

	if err != nil {
		t.Fatalf("ChooseMove returned error: %v", err)
	}

	if pos < 0 || pos >= ttt.CellCount {
		t.Fatalf("AI returned invalid position %d", pos)
	}

	if b.Get(pos) != ttt.Empty {
		t.Fatalf("AI chose non-empty cell %d", pos)
	}
}
