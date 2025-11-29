# 🎮 PowerFour - Connect Four Game

A full-stack web-based Connect Four game built with Go and vanilla JavaScript, featuring user authentication, game statistics tracking, and a modern UI.

## 📋 Table of Contents

- [Features](#features)
- [Tech Stack](#tech-stack)
- [Project Structure](#project-structure)
- [Installation](#installation)
- [Usage](#usage)
- [Game Rules](#game-rules)
- [API Endpoints](#api-endpoints)
- [Contributing](#contributing)
- [License](#license)

## ✨ Features

- 🎯 **Classic Connect Four Gameplay** - Play against an AI opponent
- 👤 **User Authentication** - Secure login and registration system
- 📊 **Statistics Tracking** - Track wins, losses, draws, and win rate
- 💾 **Persistent Data** - JSON-based storage for user data
- 🎨 **Modern UI** - Responsive design with smooth animations
- 🔒 **Session Management** - Cookie-based authentication
- 📱 **Mobile Friendly** - Works on all device sizes

## 🛠 Tech Stack

### Backend
- **Go 1.25** - Server-side logic and game engine
- **net/http** - Built-in HTTP server
- **JSON** - Data storage and API responses

### Frontend
- **HTML5** - Page structure
- **CSS3** - Styling and animations
- **Vanilla JavaScript** - Client-side logic and API calls

### Storage
- **JSON Files** - User data persistence

## 📁 Project Structure
```
power4-web/
├── data/
│   └── users.json              # User data storage
├── domain/
│   ├── board.go                # Game board logic
│   ├── game.go                 # Game state management
│   └── user.go                 # User repository
├── utils/
│   └── input.go                # Input utilities
├── web/
│   ├── static/
│   │   ├── css/                # Stylesheets
│   │   └── js/
│   │       ├── board.js        # Game board UI logic
│   │       ├── login.js        # Login page logic
│   │       ├── profile.js      # Profile page logic
│   │       └── signup.js       # Signup page logic
│   ├── templates/
│   │   ├── board.html          # Game board page
│   │   ├── login.html          # Login page
│   │   ├── profile.html        # User profile page
│   │   └── signup.html         # Registration page
│   ├── controller.go           # HTTP handlers
│   └── server.go               # Server initialization
├── go.mod                      # Go module definition
├── main.go                     # Application entry point
└── README.md                   # This file
```

## 🚀 Installation

### Prerequisites

- Go 1.16 or higher
- A modern web browser

### Steps

1. **Clone the repository**
```bash
git clone https://github.com/yourusername/power4-web.git
cd power4-web
```

2. **Run the application**
```bash
go run main.go
```

3. **Access the application**

Open your browser and navigate to: http://localhost:8080


## 📖 Usage

### Getting Started

1. **Create an account**
   - Navigate to the signup page
   - Enter username (min 3 characters), email, and password (min 4 characters)
   - Click "Create Account"

2. **Login**
   - Use your credentials to login
   - You'll be redirected to the game board

3. **Play the game**
   - Click on a column to drop your piece (Yellow)
   - Click on an other column to drop a Red piece
   - Try to connect 4 pieces in a row (horizontal, vertical, or diagonal)

4. **View your stats**
   - Click on "Profile" to see your game statistics
   - Track your wins, losses, draws, and win rate

5. **Play again**
   - Click "Restart" to start a new game
   - Your stats will automatically update after each game

## 🎲 Game Rules

- Players alternate turns dropping colored pieces into a 7-column, 6-row grid
- Pieces fall to the lowest available space in the selected column
- **You play as Yellow (first player)**
- **An other player plays as Red (second player)**
- Win by connecting 4 pieces horizontally, vertically, or diagonally
- Game ends in a draw if the board is full with no winner


## 📊 Data Structure

### User Object
```json
{
  "id": 1762283545959318900,
  "username": "player1",
  "password": "hashedpassword",
  "email": "player1@example.com",
  "createdAt": "2025-01-01T00:00:00Z",
  "lastLogin": "2025-01-15T12:30:00Z",
  "stats": {
    "totalGames": 10,
    "wins": 6,
    "losses": 3,
    "draws": 1,
    "winRate": 60.0
  }
}
```