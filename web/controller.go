package web

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"path"
	"powerfour/domain"
	"strconv"
)

type Controller struct {
	Game     *domain.Game
	UserRepo *domain.UserRepository
}

func NewController() *Controller {
	return &Controller{
		Game:     domain.NewGame(),
		UserRepo: domain.NewUserRepository("data/users.json"),
	}
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type SignupRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
}

type RecordGameRequest struct {
	Username    string `json:"username"`
	PlayerColor string `json:"playerColor"`
	Result      string `json:"result"`
	TotalMoves  int    `json:"totalMoves"`
}

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Helper: Get current user from session
func (c *Controller) getCurrentUser(r *http.Request) (*domain.User, error) {
	cookie, err := r.Cookie("session")
	if err != nil {
		return nil, err
	}
	return c.UserRepo.FindByUsername(cookie.Value)
}

// Helper: Send JSON response
func sendJSON(w http.ResponseWriter, statusCode int, resp Response) {
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(resp)
}

// Helper: Set session cookie
func setSessionCookie(w http.ResponseWriter, username string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    username,
		Path:     "/",
		MaxAge:   86400,
		HttpOnly: true,
	})
}

// HandleLogin handles user login (API)
func (c *Controller) HandleLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		sendJSON(w, http.StatusMethodNotAllowed, Response{Success: false, Message: "Method not allowed"})
		return
	}
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, Response{Success: false, Message: "Invalid data"})
		return
	}
	user, err := c.UserRepo.Authenticate(req.Username, req.Password)
	if err != nil {
		sendJSON(w, http.StatusUnauthorized, Response{Success: false, Message: err.Error()})
		return
	}
	setSessionCookie(w, user.Username)
	// Return user WITHOUT password
	json.NewEncoder(w).Encode(Response{Success: true, Message: "Login successful", Data: user.ToPublic()})
}

// HandleSignup handles user registration (API)
func (c *Controller) HandleSignup(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		sendJSON(w, http.StatusMethodNotAllowed, Response{Success: false, Message: "Method not allowed"})
		return
	}
	var req SignupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, Response{Success: false, Message: "Invalid data"})
		return
	}
	if len(req.Username) < 3 {
		sendJSON(w, http.StatusBadRequest, Response{Success: false, Message: "Username must be at least 3 characters"})
		return
	}
	if len(req.Password) < 4 {
		sendJSON(w, http.StatusBadRequest, Response{Success: false, Message: "Password must be at least 4 characters"})
		return
	}
	user, err := c.UserRepo.Create(req.Username, req.Password, req.Email)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, Response{Success: false, Message: err.Error()})
		return
	}
	setSessionCookie(w, user.Username)
	// Return user WITHOUT password
	json.NewEncoder(w).Encode(Response{Success: true, Message: "Account created", Data: user.ToPublic()})
}

// HandleGetProfile retrieves user profile (API) - SECURED
func (c *Controller) HandleGetProfile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	// Verify user is authenticated
	currentUser, err := c.getCurrentUser(r)
	if err != nil {
		sendJSON(w, http.StatusUnauthorized, Response{Success: false, Message: "Unauthorized"})
		return
	}
	// Users can ONLY access their own profile
	requestedUsername := r.URL.Query().Get("username")
	if requestedUsername != currentUser.Username {
		sendJSON(w, http.StatusForbidden, Response{Success: false, Message: "Access denied"})
		return
	}
	user, err := c.UserRepo.FindByUsername(requestedUsername)
	if err != nil {
		sendJSON(w, http.StatusNotFound, Response{Success: false, Message: "User not found"})
		return
	}
	// Return user WITHOUT password
	json.NewEncoder(w).Encode(Response{Success: true, Message: "Profile retrieved", Data: user.ToPublic()})
}

// HandleRecordGame records game result (API) - SECURED
func (c *Controller) HandleRecordGame(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		sendJSON(w, http.StatusMethodNotAllowed, Response{Success: false, Message: "Method not allowed"})
		return
	}
	// Verify user is authenticated
	currentUser, err := c.getCurrentUser(r)
	if err != nil {
		sendJSON(w, http.StatusUnauthorized, Response{Success: false, Message: "Unauthorized"})
		return
	}
	var req RecordGameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, Response{Success: false, Message: "Invalid data"})
		return
	}
	// Users can ONLY record games for themselves
	if req.Username != currentUser.Username {
		sendJSON(w, http.StatusForbidden, Response{Success: false, Message: "Access denied"})
		return
	}
	user, err := c.UserRepo.FindByUsername(req.Username)
	if err != nil {
		sendJSON(w, http.StatusNotFound, Response{Success: false, Message: "User not found"})
		return
	}
	err = c.UserRepo.RecordGame(user.ID, req.PlayerColor, req.Result, req.TotalMoves)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, Response{Success: false, Message: err.Error()})
		return
	}
	json.NewEncoder(w).Encode(Response{Success: true, Message: "Game recorded"})
}

// ShowBoard displays the game board page
func (c *Controller) ShowBoard(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session")
	if err != nil || cookie.Value == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	fp := path.Join("web/templates", "board.html")
	tmpl, err := template.ParseFiles(fp)
	if err != nil {
		http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	data := struct {
		Board         domain.Board
		CurrentPlayer string
		Message       string
		GameOver      bool
		Winner        string
		JustEnded     bool
	}{
		Board:         c.Game.Board,
		CurrentPlayer: c.Game.CurrentPlayer,
		Message:       c.Game.Message,
		GameOver:      c.Game.Over,
		Winner:        c.Game.Winner,
		JustEnded:     c.Game.JustEnded,
	}
	tmpl.Execute(w, data)
}

// Helper: Auto-save game when it ends
func (c *Controller) autoSaveGame(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session")
	if err == nil {
		user, err := c.UserRepo.FindByUsername(cookie.Value)
		if err == nil {
			var result string
			if c.Game.Winner == "Yellow" {
				result = "win"
			} else if c.Game.Winner == "Red" {
				result = "loss"
			} else {
				result = "draw"
			}
			c.UserRepo.RecordGame(user.ID, "yellow", result, c.Game.MoveCount)
			log.Println("✅ Auto-saved game for user:", user.Username)
			http.SetCookie(w, &http.Cookie{
				Name:     "gameJustSaved",
				Value:    "true",
				Path:     "/",
				MaxAge:   5,
				HttpOnly: false,
			})
		}
	}
	c.Game.JustEnded = false
}

// PlayMove handles a player move
func (c *Controller) PlayMove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || c.Game.Over {
		http.Redirect(w, r, "/board", http.StatusSeeOther)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/board", http.StatusSeeOther)
		return
	}
	col, err := strconv.Atoi(r.Form.Get("col"))
	if err != nil || col < 0 || col >= domain.Cols {
		http.Redirect(w, r, "/board", http.StatusSeeOther)
		return
	}
	c.Game.Play(col)
	// Auto-save if game just ended
	if c.Game.JustEnded {
		c.autoSaveGame(w, r)
	}
	http.Redirect(w, r, "/board", http.StatusSeeOther)
}

// Restart resets the game
func (c *Controller) Restart(w http.ResponseWriter, r *http.Request) {
	c.Game.Reset()
	http.Redirect(w, r, "/board", http.StatusSeeOther)
}

// Login displays login page
func (c *Controller) Login(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session")
	if err == nil && cookie.Value != "" {
		http.Redirect(w, r, "/board", http.StatusSeeOther)
		return
	}
	http.ServeFile(w, r, "./web/templates/login.html")
}

// Signup displays signup page
func (c *Controller) Signup(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session")
	if err == nil && cookie.Value != "" {
		http.Redirect(w, r, "/board", http.StatusSeeOther)
		return
	}
	http.ServeFile(w, r, "./web/templates/signup.html")
}

// Profile displays user profile page
func (c *Controller) Profile(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session")
	if err != nil || cookie.Value == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	user, err := c.UserRepo.FindByUsername(cookie.Value)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	fp := path.Join("web/templates", "profile.html")
	tmpl, err := template.ParseFiles(fp)
	if err != nil {
		http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	data := struct {
		Username  string
		Email     string
		Stats     domain.UserStats
		CreatedAt string
	}{
		Username:  user.Username,
		Email:     user.Email,
		Stats:     user.Stats,
		CreatedAt: user.CreatedAt.Format("02/01/2006"),
	}
	tmpl.Execute(w, data)
}

// Logout logs out user
func (c *Controller) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// Home redirects to appropriate page
func (c *Controller) Home(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session")
	if err != nil || cookie.Value == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/board", http.StatusSeeOther)
}

// Redirect to Contact page
func (c *Controller) Contact(w http.ResponseWriter, r *http.Request) {
    if r.Method == http.MethodPost {
        http.ServeFile(w, r, "./web/templates/contact.html")
        return
    }
    http.ServeFile(w, r, "./web/templates/contact.html")
}
