package web

import (
	"log"
	"net/http"
)

func StartServer(c *Controller) {
	fs := http.FileServer(http.Dir("./web/static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// HTML routes
	http.HandleFunc("/", c.Home)
	http.HandleFunc("/login", c.Login)
	http.HandleFunc("/board", c.ShowBoard)
	http.HandleFunc("/profile", c.Profile)
	http.HandleFunc("/logout", c.Logout)
	http.HandleFunc("/signup", c.Signup)
	http.HandleFunc("/contact", c.Contact)

	// Game routes
	http.HandleFunc("/move", c.PlayMove)
	http.HandleFunc("/restart", c.Restart)

	// API routes (JSON)
	http.HandleFunc("/api/login", c.HandleLogin)
	http.HandleFunc("/api/profile", c.HandleGetProfile)
	http.HandleFunc("/api/signup", c.HandleSignup)
	http.HandleFunc("/api/game/record", c.HandleRecordGame)

	log.Println("🚀 Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
