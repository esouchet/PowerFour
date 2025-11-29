package main

import (
	"powerfour/domain"
	"powerfour/web"
)

func main() {
	// Create the game
	g := domain.NewGame()
	
	// Create a database with all user's infos
	userRepo := domain.NewUserRepository("data/users.json")
	
	// Create the controller with both Game and UserRepo
	h := &web.Controller{
		Game:     g,
		UserRepo: userRepo,
	}
	
	// Start the server
	web.StartServer(h)
}