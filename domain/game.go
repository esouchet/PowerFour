package domain

const (
	PlayerYellow = "Yellow"
	PlayerRed    = "Red"
)

// Game represents a Connect Four game session with its current state.
type Game struct {
	Board         Board
	CurrentPlayer string
	Message       string
	Over          bool
	Winner        string
	MoveCount     int
	JustEnded     bool // NEW: flag to know if game just ended
}

// NewGame creates a new game with Yellow starting.
func NewGame() *Game {
	return &Game{
		Board:         NewBoard(),
		CurrentPlayer: PlayerYellow,
		Message:       "",
		Over:          false,
		Winner:        "",
		MoveCount:     0,
		JustEnded:     false,
	}
}

// Play attempts to drop the current player's piece in the specified column.
func (g *Game) Play(col int) {
	if g.Over {
		g.Message = "Game finished. Please restart to play again."
		return
	}

	row := g.Board.DropPiece(col, g.CurrentPlayer)
	if row == -1 {
		g.Message = "Invalid move: column is full or out of range."
		return
	}

	g.MoveCount++

	// Check win condition
	if g.Board.CheckWin(row, col, g.CurrentPlayer) {
		g.Over = true
		g.Winner = g.CurrentPlayer
		g.Message = "Player " + g.CurrentPlayer + " has won!"
		g.JustEnded = true // Mark that game just ended
		return
	}

	// Check draw condition
	if g.Board.IsFull() {
		g.Over = true
		g.Winner = "Draw"
		g.Message = "Draw: the grid is full."
		g.JustEnded = true // Mark that game just ended
		return
	}

	// Switch player
	g.switchPlayer()
	g.Message = ""
}

// switchPlayer changes to the next player's turn.
func (g *Game) switchPlayer() {
	if g.CurrentPlayer == PlayerYellow {
		g.CurrentPlayer = PlayerRed
	} else {
		g.CurrentPlayer = PlayerYellow
	}
}

// Reset reinitializes the game to starting state.
func (g *Game) Reset() {
	g.Board = NewBoard()
	g.CurrentPlayer = PlayerYellow
	g.Message = ""
	g.Over = false
	g.Winner = ""
	g.MoveCount = 0
	g.JustEnded = false
}