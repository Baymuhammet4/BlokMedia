package main

import (
	"blok/internal/app"
	"log"
)

// @title My Blok Project
// @version 1.0
// @description API for my blok project
// @schemas http, https
// @securityDefinitions.apikey BearerAuth
// @in header
// @name authorization
func main() {
	log.Println("Starting Blok")
	err := app.Run()
	if err != nil {
		log.Printf("failed to start application: %v", err)
	}
}
