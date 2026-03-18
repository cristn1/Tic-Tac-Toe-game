package tictactoe_test

import (
	"errors"
	"testing"
	ttt "tic-tac-toe"
)

func TestNewBoard(t *testing.T) {
	b := ttt.NewBoard()
	for i := 0; i < ttt.CellCount; i++ {
		if got := b.Get(i); got != ttt.Empty {
			t.Errorf("NewBoard: cell %d = %q, want %q", i, got, ttt.Empty)
		}
	}
}

func TestBoardSet(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(*ttt.Board) // nil means no pre‑configuration
		pos     int
		player  ttt.Cell
		wantErr error
	}{
		{
			name:    "valid move",
			pos:     0,
			player:  ttt.PlayerX,
			wantErr: nil,
		},
		{
			name:    "out of bounds (negative)",
			pos:     -1,
			player:  ttt.PlayerX,
			wantErr: ttt.ErrOutOfBounds,
		},
		{
			name:    "out of bounds (too high)",
			pos:     9,
			player:  ttt.PlayerX,
			wantErr: ttt.ErrOutOfBounds,
		},
		{
			name: "cell already occupied",
			setup: func(b *ttt.Board) {
				_ = b.Set(0, ttt.PlayerX) // ignore error for setup
			},
			pos:     0,
			player:  ttt.PlayerO,
			wantErr: ttt.ErrCellOccupied,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := ttt.NewBoard()
			if tc.setup != nil {
				tc.setup(&b)
			}
			err := b.Set(tc.pos, tc.player)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("Set(%d): err = %v, want %v", tc.pos, err, tc.wantErr)
			}
		})
	}
}

func TestCheckWin(t *testing.T) {
	tests := []struct {
		name  string
		setup func(b *ttt.Board)
		want  ttt.Cell
	}{
		{
			name: "row win",
			setup: func(b *ttt.Board) {
				_ = b.Set(0, ttt.PlayerX)
				_ = b.Set(1, ttt.PlayerX)
				_ = b.Set(2, ttt.PlayerX)
			},
			want: ttt.PlayerX,
		},
		{
			name: "column win",
			setup: func(b *ttt.Board) {
				_ = b.Set(0, ttt.PlayerO)
				_ = b.Set(3, ttt.PlayerO)
				_ = b.Set(6, ttt.PlayerO)
			},
			want: ttt.PlayerO,
		},
		{
			name: "diagonal win",
			setup: func(b *ttt.Board) {
				_ = b.Set(2, ttt.PlayerO)
				_ = b.Set(4, ttt.PlayerO)
				_ = b.Set(6, ttt.PlayerO)
			},
			want: ttt.PlayerO,
		},
		{
			name: "no winner",
			setup: func(b *ttt.Board) {
				_ = b.Set(0, ttt.PlayerX)
				_ = b.Set(1, ttt.PlayerO)
				_ = b.Set(2, ttt.PlayerX)
			},
			want: ttt.Empty,
		},
		{
			name: "full board draw",
			setup: func(b *ttt.Board) {
				_ = b.Set(0, ttt.PlayerX)
				_ = b.Set(1, ttt.PlayerO)
				_ = b.Set(2, ttt.PlayerX)
				_ = b.Set(3, ttt.PlayerX)
				_ = b.Set(4, ttt.PlayerO)
				_ = b.Set(5, ttt.PlayerO)
				_ = b.Set(6, ttt.PlayerO)
				_ = b.Set(7, ttt.PlayerX)
				_ = b.Set(8, ttt.PlayerX)
			},
			want: ttt.Empty,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := ttt.NewBoard()
			tc.setup(&b)
			if got := ttt.CheckWin(b); got != tc.want {
				t.Errorf("CheckWin: got %q, want %q", got, tc.want)
			}
		})
	}
}
