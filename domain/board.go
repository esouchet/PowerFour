package domain

const (
	Rows = 6
	Cols = 7
)

// Board represents the Connect Four game grid.
// Empty cells are empty strings, filled cells contain "Yellow" or "Red".
type Board [][]string

// NewBoard creates a new empty game board.
func NewBoard() Board {
	b := make(Board, Rows)
	for i := 0; i < Rows; i++ {
		b[i] = make([]string, Cols)
	}
	return b
}

// IsValidMove checks if a piece can be dropped in the column.
func (b Board) IsValidMove(col int) bool {
	if col < 0 || col >= Cols {
		return false
	}
	return b[0][col] == ""
}

// DropPiece drops a piece in the column, returning the row where it landed (-1 if invalid).
func (b Board) DropPiece(col int, piece string) int {
	if !b.IsValidMove(col) {
		return -1
	}
	
	for r := Rows - 1; r >= 0; r-- {
		if b[r][col] == "" {
			b[r][col] = piece
			return r
		}
	}
	
	return -1
}

// CheckWin checks if the piece at (row, col) completes a winning sequence (4+ in a row).
// Checks horizontal, vertical, and both diagonals.
func (b Board) CheckWin(row, col int, piece string) bool {
	if row < 0 || col < 0 {
		return false
	}
	
	// Directions: horizontal, vertical, diagonal-down-right, diagonal-down-left
	dirs := [][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}}
	
	for _, d := range dirs {
		count := 1
		
		// Check positive direction
		r, c := row+d[0], col+d[1]
		for r >= 0 && r < Rows && c >= 0 && c < Cols && b[r][c] == piece {
			count++
			r += d[0]
			c += d[1]
		}
		
		// Check negative direction
		r, c = row-d[0], col-d[1]
		for r >= 0 && r < Rows && c >= 0 && c < Cols && b[r][c] == piece {
			count++
			r -= d[0]
			c -= d[1]
		}
		
		if count >= 4 {
			return true
		}
	}
	
	return false
}

// IsFull returns true if the board is completely filled.
func (b Board) IsFull() bool {
	for c := 0; c < Cols; c++ {
		if b[0][c] == "" {
			return false
		}
	}
	return true
}
