package domain

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"os"
	"time"
	"golang.org/x/crypto/bcrypt"
)

// User represents a system user
type User struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Password  string    `json:"password"` // Now stores bcrypt hash
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
	LastLogin time.Time `json:"lastLogin"`
	Stats     UserStats `json:"stats"`
}

// UserPublic represents user data safe to expose publicly (no password)
type UserPublic struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
	LastLogin time.Time `json:"lastLogin"`
	Stats     UserStats `json:"stats"`
}

// ToPublic converts User to UserPublic (removes password)
func (u *User) ToPublic() UserPublic {
	return UserPublic{
		ID:        u.ID,
		Username:  u.Username,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		LastLogin: u.LastLogin,
		Stats:     u.Stats,
	}
}

// UserStats contains player statistics
type UserStats struct {
	TotalGames int     `json:"totalGames"`
	Wins       int     `json:"wins"`
	Losses     int     `json:"losses"`
	Draws      int     `json:"draws"`
	WinRate    float64 `json:"winRate"`
}

// HashPassword hashes a plain text password using bcrypt
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPasswordHash compares a password with a hash
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// UserRepository manages user persistence
type UserRepository struct {
	filepath string
}

// NewUserRepository creates a new repository
func NewUserRepository(filepath string) *UserRepository {
	repo := &UserRepository{filepath: filepath}
	if err := os.MkdirAll("data", 0755); err != nil {
		panic(err)
	}
	repo.initFile()
	return repo
}

// initFile initializes the file if it doesn't exist
func (r *UserRepository) initFile() {
	if _, err := os.Stat(r.filepath); os.IsNotExist(err) {
		data, _ := json.MarshalIndent([]User{}, "", "  ")
		ioutil.WriteFile(r.filepath, data, 0644)
	}
}

// GetAll retrieves all users
func (r *UserRepository) GetAll() ([]User, error) {
	data, err := ioutil.ReadFile(r.filepath)
	if err != nil || len(data) == 0 {
		return []User{}, nil
	}

	var users []User
	if err := json.Unmarshal(data, &users); err != nil {
		r.Save([]User{})
		return []User{}, nil
	}
	return users, nil
}

// Save saves all users
func (r *UserRepository) Save(users []User) error {
	data, err := json.MarshalIndent(users, "", "  ")
	if err != nil {
		return err
	}
	return ioutil.WriteFile(r.filepath, data, 0644)
}

// FindByUsername finds a user by username
func (r *UserRepository) FindByUsername(username string) (*User, error) {
	users, err := r.GetAll()
	if err != nil {
		return nil, err
	}
	for _, user := range users {
		if user.Username == username {
			return &user, nil
		}
	}
	return nil, errors.New("user not found")
}

// Create creates a new user with hashed password
func (r *UserRepository) Create(username, password, email string) (*User, error) {
	users, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	for _, user := range users {
		if user.Username == username {
			return nil, errors.New("this username already exists")
		}
		if user.Email == email {
			return nil, errors.New("this email is already in use")
		}
	}

	// Hash the password
	hashedPassword, err := HashPassword(password)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	newUser := User{
		ID:        time.Now().UnixNano(),
		Username:  username,
		Password:  hashedPassword, // Store hashed password
		Email:     email,
		CreatedAt: time.Now(),
		LastLogin: time.Now(),
		Stats:     UserStats{},
	}

	users = append(users, newUser)
	if err := r.Save(users); err != nil {
		return nil, err
	}
	return &newUser, nil
}

// Update updates a user
func (r *UserRepository) Update(user *User) error {
	users, err := r.GetAll()
	if err != nil {
		return err
	}

	for i, u := range users {
		if u.ID == user.ID {
			users[i] = *user
			return r.Save(users)
		}
	}
	return errors.New("user not found")
}

// Authenticate verifies credentials using bcrypt
func (r *UserRepository) Authenticate(username, password string) (*User, error) {
	user, err := r.FindByUsername(username)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	// Compare password with hash
	if !CheckPasswordHash(password, user.Password) {
		return nil, errors.New("invalid credentials")
	}

	user.LastLogin = time.Now()
	r.Update(user)
	return user, nil
}

// RecordGame records a game result
func (r *UserRepository) RecordGame(userID int64, playerColor, result string, totalMoves int) error {
	users, err := r.GetAll()
	if err != nil {
		return err
	}

	for i, user := range users {
		if user.ID == userID {
			users[i].Stats.TotalGames++

			if result == "win" {
				users[i].Stats.Wins++
			} else if result == "loss" {
				users[i].Stats.Losses++
			} else {
				users[i].Stats.Draws++
			}

			// Calculate win rate
			if users[i].Stats.TotalGames > 0 {
				users[i].Stats.WinRate = float64(users[i].Stats.Wins) / float64(users[i].Stats.TotalGames) * 100
			}

			return r.Save(users)
		}
	}
	return errors.New("user not found")
}